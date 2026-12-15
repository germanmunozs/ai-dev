// Package adviseapply is the only writer of Feature 016: it applies a parsed
// extension plan inside an os.Root of the project, one file at a time and
// atomically per file (F016-FR-021 to F016-FR-024, research R-09). It
// imports the advisor and the standard library only, stages nothing and
// starts nothing.
package adviseapply

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/advise"
)

// maxTarget bounds how much of an existing target is read to classify it;
// a larger file cannot be one the plan observed (advise.MaxJSONFile).
const maxTarget = 16 << 20

// The test hooks: afterValidation runs after the targets are classified and
// before each is written; beforeCommit after the temporary file is written
// and before it is linked or renamed into place; writeData writes the
// temporary file's bytes.
var (
	afterValidation = func(path string) {}
	beforeCommit    = func(path string) {}
	writeData       = defaultWriteData
)

func defaultWriteData(f *os.File, data []byte) error {
	_, err := f.Write(data)
	return err
}

// The states of research R-09 step 2.
const (
	statePre     = "pre"
	statePlanned = "planned"
	stateOther   = "other"
)

// errChanged is a target that changed between validation and its write.
var errChanged = errors.New("target_changed")

// Apply writes plan's targets under root. It validates and classifies every
// target before writing any: an unsafe target is unsafe_target, a target in
// neither its observed nor its planned state is stale, and so is a target
// to write that reproduces does not confirm the rules plan for the project
// now (review H1), all with nothing written. The plan must already have
// been parsed and its digest confirmed.
func Apply(root *os.Root, plan advise.Plan, reproduces func(advise.Target) bool) advise.ApplyResult {
	res := advise.NewApplyResult("")
	digest := advise.PlanDigest(plan)
	res.PlanDigest = &digest
	refuse := func(outcome, reason, subject string) advise.ApplyResult {
		r := advise.Refused(advise.Refusal{Outcome: outcome, Reason: reason, Subject: subject})
		r.PlanDigest = &digest
		return r
	}
	if !supported {
		return refuse("platform_unsupported", "", "")
	}
	states := make([]string, len(plan.Targets))
	modes := make([]fs.FileMode, len(plan.Targets))
	for i, t := range plan.Targets {
		info, ok := inspect(root, t.Path)
		if !ok {
			return refuse("unsafe_target", "path", t.Path)
		}
		states[i] = classify(root, t, info)
		if info != nil {
			modes[i] = info.Mode().Perm()
		}
	}
	planned := 0
	for i, state := range states {
		switch state {
		case stateOther:
			return refuse("stale", "target_changed", plan.Targets[i].Path)
		case statePlanned:
			planned++
		}
	}
	if planned == len(states) {
		for _, t := range plan.Targets {
			res.Already = append(res.Already, t.Path)
		}
		res.Outcome = "already_applied"
		return res
	}
	for i, t := range plan.Targets {
		if states[i] == statePre && !reproduces(t) {
			return refuse("stale", "not_reproduced", t.Path)
		}
	}
	for i, t := range plan.Targets {
		if states[i] == statePlanned {
			res.Already = append(res.Already, t.Path)
			continue
		}
		afterValidation(t.Path)
		created, err := makeParents(root, path.Dir(t.Path))
		res.DirectoriesCreated = append(res.DirectoriesCreated, created...)
		if err == nil {
			err = writeTarget(root, t, modes[i])
		}
		if err != nil {
			// With nothing written, the directories this call created are
			// removed, so a refusal or failure leaves the project as it
			// was (review L3); any that cannot be removed are reported.
			if len(res.Written) == 0 {
				outcome, reason := "write_failed", "write_failed"
				if errors.Is(err, errChanged) {
					outcome, reason = "stale", "target_changed"
				}
				r := refuse(outcome, reason, t.Path)
				r.DirectoriesCreated = removeCreated(root, res.DirectoriesCreated)
				r.Interrupted = outcome == "write_failed"
				return r
			}
			res.Outcome, res.Interrupted = "partially_applied", true
			reason := "write_failed"
			if errors.Is(err, errChanged) {
				reason = "target_changed"
			}
			res.Reason, res.Subject = &reason, &plan.Targets[i].Path
			return res
		}
		res.Written = append(res.Written, t.Path)
	}
	res.Outcome = "applied"
	if len(res.Already) > 0 {
		res.Outcome = "partially_applied"
	}
	return res
}

// inspect checks a target path: valid, every component a name the
// platform stores as given, no component a symbolic link or another
// reparse point such as a junction, every parent a directory, the existing
// part spelled as given, and the target absent or a regular file. It
// returns the target's information, nil when absent.
func inspect(root *os.Root, name string) (fs.FileInfo, bool) {
	if !advise.ValidTargetPath(name) || !validNames(name) {
		return nil, false
	}
	parts := strings.Split(name, "/")
	for i := range parts {
		info, err := root.Lstat(strings.Join(parts[:i+1], "/"))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, spelledAsGiven(root, strings.Join(parts[:i], "/"))
		}
		if err != nil || info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return nil, false
		}
		if i < len(parts)-1 && !info.IsDir() {
			return nil, false
		}
		if i == len(parts)-1 {
			return info, info.Mode().IsRegular() && spelledAsGiven(root, name)
		}
	}
	return nil, false
}

// classify gives the target's state: pre when it is absent for a create, or
// has the observed digest for an addition; planned when it has the planned
// content; other otherwise.
func classify(root *os.Root, t advise.Target, info fs.FileInfo) string {
	if info == nil {
		if t.Operation == advise.OperationCreate {
			return statePre
		}
		return stateOther
	}
	digest, ok := fileDigest(root, t.Path, info)
	switch {
	case !ok:
		return stateOther
	case digest == t.ContentDigest:
		return statePlanned
	case t.Operation == advise.OperationAdd && digest == t.Observed:
		return statePre
	}
	return stateOther
}

// fileDigest reads the regular file name, which must still be the file
// info describes, and returns its digest.
func fileDigest(root *os.Root, name string, info fs.FileInfo) (string, bool) {
	f, err := root.Open(name)
	if err != nil {
		return "", false
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) || !opened.Mode().IsRegular() {
		return "", false
	}
	data, err := io.ReadAll(io.LimitReader(f, maxTarget+1))
	if err != nil || len(data) > maxTarget {
		return "", false
	}
	return advise.Digest(data), true
}

// removeCreated removes the directories created, deepest first, and
// returns those that remain.
func removeCreated(root *os.Root, created []string) []string {
	remaining := []string{}
	for i := len(created) - 1; i >= 0; i-- {
		if err := root.Remove(created[i]); err != nil {
			remaining = append([]string{created[i]}, remaining...)
		}
	}
	return remaining
}

// makeParents creates the missing directories of dir, mode 0755 before the
// umask, and returns those it created. An existing component must be a
// directory and not a link.
func makeParents(root *os.Root, dir string) ([]string, error) {
	if dir == "." {
		return nil, nil
	}
	var created []string
	parts := strings.Split(dir, "/")
	for i := range parts {
		name := strings.Join(parts[:i+1], "/")
		err := root.Mkdir(name, 0o755)
		if err == nil {
			created = append(created, name)
			syncDir(root, path.Dir(name))
			continue
		}
		if !errors.Is(err, fs.ErrExist) {
			return created, err
		}
		info, err := root.Lstat(name)
		if err != nil || !info.IsDir() || info.Mode()&fs.ModeSymlink != 0 {
			return created, errChanged
		}
	}
	return created, nil
}

// writeTarget writes the content to an exclusive temporary file in the
// target's directory and syncs it. A created file is linked into place,
// which fails if the target appeared; an addition is renamed over the
// target after checking it still has the observed digest. The directory is
// synced, and the temporary file never remains.
func writeTarget(root *os.Root, t advise.Target, mode fs.FileMode) error {
	dir := path.Dir(t.Path)
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	tmp := path.Join(dir, ".ai-dev-advise-"+hex.EncodeToString(random[:])+".tmp")
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = root.Remove(tmp)
		}
	}()
	if t.Operation == advise.OperationAdd {
		if err := f.Chmod(mode); err != nil {
			f.Close()
			return err
		}
	}
	if err := writeData(f, []byte(t.Content)); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	beforeCommit(t.Path)
	// os.Root follows links that stay inside the root, so the path is
	// checked again just before the commit: no component may have become a
	// link since validation. A process that swaps one in after this check
	// is a residual risk (review L2, research R-09).
	if t.Operation == advise.OperationCreate {
		if info, ok := inspect(root, t.Path); !ok || info != nil {
			return errChanged
		}
		if err := root.Link(tmp, t.Path); err != nil {
			if errors.Is(err, fs.ErrExist) {
				return errChanged
			}
			return err
		}
	} else {
		info, ok := inspect(root, t.Path)
		if !ok || info == nil {
			return errChanged
		}
		if digest, ok := fileDigest(root, t.Path, info); !ok || digest != t.Observed {
			return errChanged
		}
		if err := root.Rename(tmp, t.Path); err != nil {
			return err
		}
		committed = true
	}
	syncDir(root, dir)
	return nil
}

// syncDir makes a directory's entries durable; a failure is not reported,
// as the file itself is already synced.
func syncDir(root *os.Root, dir string) {
	d, err := root.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync()
	d.Close()
}
