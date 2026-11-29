//go:build (darwin && !ios) || (linux && !android)

package adviseapply

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/advise"
)

func create(path, content string) advise.Target {
	return advise.Target{Path: path, IDs: []string{"r/claude-code"}, Operation: advise.OperationCreate, Observed: advise.ObservedAbsent,
		Content: content, ContentDigest: advise.Digest([]byte(content)), Executes: []string{}, EnvRefs: []string{}, Warnings: []string{}}
}

func add(path, before, after string) advise.Target {
	t := create(path, after)
	t.Operation, t.Observed = advise.OperationAdd, advise.Digest([]byte(before))
	return t
}

func planOf(targets ...advise.Target) advise.Plan {
	slices.SortFunc(targets, func(a, b advise.Target) int { return strings.Compare(a.Path, b.Path) })
	return advise.Plan{RulesVersion: advise.RulesVersion, Selected: []string{"r/claude-code"}, Targets: targets}
}

func write(t *testing.T, dir, path, content string) {
	t.Helper()
	full := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, path))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// treeHash hashes every entry of the tree: path, mode, size, link target
// and content (SC-007).
func treeHash(t *testing.T, dir string) string {
	t.Helper()
	h := sha256.New()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%s %v %d\n", path, info.Mode(), info.Size())
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			target, _ := os.Readlink(path)
			fmt.Fprintf(h, "-> %s\n", target)
		case info.Mode().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			h.Write(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func apply(t *testing.T, dir string, plan advise.Plan) advise.ApplyResult {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	return Apply(root, plan, always)
}

// always confirms every target; the app checks reproduction (review H1).
func always(advise.Target) bool { return true }

func reason(r advise.ApplyResult) string {
	if r.Reason == nil {
		return ""
	}
	return *r.Reason
}

// F016-FR-021, FR-022, R-09: a plan whose targets are all as planned is
// applied exactly; again, it is already applied.
func TestApplyWritesExactlyThePlan(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".claude/settings.json", "{}\n")
	write(t, dir, "keep.txt", "unchanged")
	plan := planOf(
		create(".claude/agents/ai-dev-reviewer.md", "reviewer\n"),
		create(".agents/skills/x/SKILL.md", "skill\n"),
		add(".claude/settings.json", "{}\n", "{\n  \"hooks\": {}\n}\n"),
	)
	res := Apply(mustRoot(t, dir), plan, always)
	if res.Outcome != "applied" || res.Interrupted || res.Reason != nil || res.SchemaVersion != advise.ApplySchema || *res.PlanDigest != advise.PlanDigest(plan) {
		t.Fatalf("%+v", res)
	}
	if !slices.Equal(res.Written, []string{".agents/skills/x/SKILL.md", ".claude/agents/ai-dev-reviewer.md", ".claude/settings.json"}) ||
		!slices.Equal(res.DirectoriesCreated, []string{".agents", ".agents/skills", ".agents/skills/x", ".claude/agents"}) || len(res.Already) != 0 {
		t.Fatalf("lists %+v", res)
	}
	for _, target := range plan.Targets {
		if got := read(t, dir, target.Path); got != target.Content {
			t.Errorf("%s: %q", target.Path, got)
		}
	}
	if read(t, dir, "keep.txt") != "unchanged" {
		t.Fatal("another file changed")
	}
	entries, _ := os.ReadDir(filepath.Join(dir, ".claude"))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".ai-dev-advise-") {
			t.Fatalf("temporary file left: %s", e.Name())
		}
	}

	before := treeHash(t, dir)
	again := Apply(mustRoot(t, dir), plan, always)
	if again.Outcome != "already_applied" || len(again.Written) != 0 || len(again.Already) != 3 || treeHash(t, dir) != before {
		t.Fatalf("second apply %+v", again)
	}
}

func mustRoot(t *testing.T, dir string) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return root
}

// R-09 step 2: a mix of planned and pre is completed; anything else is
// stale and writes nothing.
func TestApplyClassification(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.md", "planned a\n")
	plan := planOf(create("a.md", "planned a\n"), create("b.md", "planned b\n"))
	res := apply(t, dir, plan)
	if res.Outcome != "partially_applied" || res.Interrupted || !slices.Equal(res.Written, []string{"b.md"}) || !slices.Equal(res.Already, []string{"a.md"}) {
		t.Fatalf("completed %+v", res)
	}

	for name, setup := range map[string]func(dir string){
		"created since planning":    func(dir string) { write(t, dir, "b.md", "someone else\n") },
		"changed by someone else":   func(dir string) { write(t, dir, "s.json", "{\"x\":1}\n") },
		"removed since planning":    func(dir string) { os.Remove(filepath.Join(dir, "s.json")) },
		"planned then changed":      func(dir string) { write(t, dir, "a.md", "edited\n") },
		"stale after a planned one": func(dir string) { write(t, dir, "a.md", "planned a\n"); write(t, dir, "b.md", "other\n") },
	} {
		dir := t.TempDir()
		write(t, dir, "s.json", "{}\n")
		setup(dir)
		before := treeHash(t, dir)
		plan := planOf(create("a.md", "planned a\n"), create("b.md", "planned b\n"), add("s.json", "{}\n", "{\n  \"y\": 2\n}\n"))
		res := apply(t, dir, plan)
		if res.Outcome != "stale" || len(res.Written) != 0 || res.Subject == nil || treeHash(t, dir) != before {
			t.Errorf("%s: %+v", name, res)
		}
	}
}

// F016-FR-021, SC-007: every unsafe target refuses before anything is
// written, and the tree is byte-identical.
func TestApplyRefusesUnsafeTargets(t *testing.T) {
	cases := map[string]struct {
		setup  func(t *testing.T, dir string)
		target advise.Target
	}{
		"target is a link": {func(t *testing.T, dir string) { os.Symlink("elsewhere.md", filepath.Join(dir, "a.md")) }, create("a.md", "x")},
		"link to a file": {func(t *testing.T, dir string) {
			write(t, dir, "real.md", "x")
			os.Symlink("real.md", filepath.Join(dir, "a.md"))
		}, add("a.md", "x", "y")},
		"parent is a link": {func(t *testing.T, dir string) {
			os.Mkdir(filepath.Join(dir, "real"), 0o755)
			os.Symlink("real", filepath.Join(dir, "d"))
		}, create("d/a.md", "x")},
		"parent is a file":        {func(t *testing.T, dir string) { write(t, dir, "d", "file") }, create("d/a.md", "x")},
		"under .git":              {func(t *testing.T, dir string) { os.Mkdir(filepath.Join(dir, ".git"), 0o755) }, create(".git/hooks/pre-commit", "x")},
		"absolute":                {nil, create(filepath.Join(t.TempDir(), "a.md"), "x")},
		"dot dot":                 {nil, create("../a.md", "x")},
		"unclean":                 {nil, create("a/../b.md", "x")},
		"target is a directory":   {func(t *testing.T, dir string) { os.Mkdir(filepath.Join(dir, "a.md"), 0o755) }, create("a.md", "x")},
		"target is a FIFO":        {func(t *testing.T, dir string) { syscall.Mkfifo(filepath.Join(dir, "a.md"), 0o644) }, create("a.md", "x")},
		"link to outside":         {func(t *testing.T, dir string) { os.Symlink("/etc/hosts", filepath.Join(dir, "a.md")) }, add("a.md", "x", "y")},
		"link outside the parent": {func(t *testing.T, dir string) { os.Symlink(t.TempDir(), filepath.Join(dir, "d")) }, create("d/a.md", "x")},
	}
	for name, c := range cases {
		dir := t.TempDir()
		write(t, dir, "first.md", "keep")
		if c.setup != nil {
			c.setup(t, dir)
		}
		before := treeHash(t, dir)
		// A valid first target proves nothing is written before the refusal.
		res := apply(t, dir, planOf(create("0.md", "first"), c.target))
		if res.Outcome != "unsafe_target" || len(res.Written) != 0 || res.Subject == nil || treeHash(t, dir) != before {
			t.Errorf("%s: %+v", name, res)
		}
	}
}

// A target replaced by a link between validation and the write is not
// followed, and nothing is written through it.
func TestApplyRaceWithALink(t *testing.T) {
	for _, op := range []string{"create", "add"} {
		dir := t.TempDir()
		outside := t.TempDir()
		write(t, outside, "victim", "{}\n")
		target := create("a.json", "{\n  \"x\": 1\n}\n")
		if op == "add" {
			write(t, dir, "a.json", "{}\n")
			target = add("a.json", "{}\n", "{\n  \"x\": 1\n}\n")
		}
		afterValidation = func(path string) {
			os.Remove(filepath.Join(dir, path))
			os.Symlink(filepath.Join(outside, "victim"), filepath.Join(dir, path))
		}
		res := apply(t, dir, planOf(target))
		afterValidation = func(string) {}
		if res.Outcome != "stale" || len(res.Written) != 0 || read(t, outside, "victim") != "{}\n" {
			t.Errorf("%s: %+v", op, res)
		}
		if info, err := os.Lstat(filepath.Join(dir, "a.json")); err != nil || info.Mode()&fs.ModeSymlink == 0 {
			t.Errorf("%s: the link was replaced", op)
		}
		assertNoTemporary(t, dir)
	}
}

// A created file appearing between validation and link is stale, and no
// temporary file remains.
func TestApplyRaceWithACreatedFile(t *testing.T) {
	dir := t.TempDir()
	beforeCommit = func(path string) { write(t, dir, path, "theirs") }
	res := apply(t, dir, planOf(create("a.md", "ours")))
	beforeCommit = func(string) {}
	if res.Outcome != "stale" || read(t, dir, "a.md") != "theirs" {
		t.Fatalf("%+v", res)
	}
	assertNoTemporary(t, dir)

	// The same for an addition whose file changes before the rename.
	write(t, dir, "s.json", "{}\n")
	beforeCommit = func(path string) { write(t, dir, path, "{\"theirs\":1}\n") }
	res = apply(t, dir, planOf(add("s.json", "{}\n", "{\n  \"x\": 1\n}\n")))
	beforeCommit = func(string) {}
	if res.Outcome != "stale" || read(t, dir, "s.json") != "{\"theirs\":1}\n" {
		t.Fatalf("addition: %+v", res)
	}
	assertNoTemporary(t, dir)
}

func assertNoTemporary(t *testing.T, dir string) {
	t.Helper()
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasPrefix(d.Name(), ".ai-dev-advise-") {
			t.Errorf("temporary file left: %s", path)
		}
		return nil
	})
}

// Owner decision 6: a write failure part way is an interrupted
// partially_applied; the next apply completes it, or refuses as stale.
func TestApplyInterrupted(t *testing.T) {
	plan := planOf(create("a.md", "a"), create("b.md", "b"), create("c.md", "c"))
	failOn := func(name string) func(*os.File, []byte) error {
		return func(f *os.File, data []byte) error {
			if strings.HasSuffix(f.Name(), ".tmp") && string(data) == name {
				return errors.New("injected")
			}
			_, err := f.Write(data)
			return err
		}
	}
	dir := t.TempDir()
	writeData = failOn("b")
	res := apply(t, dir, plan)
	writeData = defaultWriteData
	if res.Outcome != "partially_applied" || !res.Interrupted || reason(res) != "write_failed" || !slices.Equal(res.Written, []string{"a.md"}) {
		t.Fatalf("interrupted %+v", res)
	}
	if _, err := os.Lstat(filepath.Join(dir, "b.md")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("b.md written")
	}
	if _, err := os.Lstat(filepath.Join(dir, "c.md")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("c.md written after the failure")
	}
	assertNoTemporary(t, dir)
	res = apply(t, dir, plan)
	if res.Outcome != "partially_applied" || res.Interrupted || !slices.Equal(res.Written, []string{"b.md", "c.md"}) || !slices.Equal(res.Already, []string{"a.md"}) {
		t.Fatalf("completion %+v", res)
	}

	dir = t.TempDir()
	writeData = failOn("b")
	apply(t, dir, plan)
	writeData = defaultWriteData
	write(t, dir, "c.md", "someone else")
	if res := apply(t, dir, plan); res.Outcome != "stale" || len(res.Written) != 0 {
		t.Fatalf("stale completion %+v", res)
	}
}

// F016-FR-024: created files are 0644 and directories 0755 before the
// umask, and nothing is staged.
func TestApplyModesAndNoStaging(t *testing.T) {
	old := syscall.Umask(0o022)
	defer syscall.Umask(old)
	dir := t.TempDir()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not available")
	}
	if out, err := exec.Command(git, "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	write(t, dir, "s.json", "{}\n")
	os.Chmod(filepath.Join(dir, "s.json"), 0o600)
	res := apply(t, dir, planOf(create("d/a.md", "a"), add("s.json", "{}\n", "{\n  \"x\": 1\n}\n")))
	if res.Outcome != "applied" {
		t.Fatalf("%+v", res)
	}
	for path, want := range map[string]fs.FileMode{"d": fs.ModeDir | 0o755, "d/a.md": 0o644, "s.json": 0o600} {
		if info, err := os.Lstat(filepath.Join(dir, path)); err != nil || info.Mode() != want {
			t.Errorf("%s: %v %v", path, info.Mode(), err)
		}
	}
	out, err := exec.Command(git, "-C", dir, "status", "--porcelain").Output()
	if err != nil || string(out) != "?? d/\n?? s.json\n" {
		t.Fatalf("status %q %v", out, err)
	}
}

func TestApplyResultEncoding(t *testing.T) {
	dir := t.TempDir()
	res := apply(t, dir, planOf(create("a.md", "a")))
	json := string(advise.EncodeApplyJSON(res))
	want := `{"schema_version":"ai-dev.advise-apply/v1","outcome":"applied","plan_digest":"` + *res.PlanDigest +
		`","output":null,"written":["a.md"],"already":[],"directories_created":[],"interrupted":false,"reason":null,"subject":null,"git":"not_a_repository"}` + "\n"
	if json != want {
		t.Fatalf("%s", json)
	}
}

// Review H1: a target to write that the rules do not reproduce is stale,
// with nothing written; a target already as planned is not asked about.
func TestApplyRefusesUnreproducedTargets(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "done.md", "done")
	plan := planOf(create("done.md", "done"), create("sub/new.md", "new"))
	before := treeHash(t, dir)
	var asked []string
	root := mustRoot(t, dir)
	res := Apply(root, plan, func(target advise.Target) bool {
		asked = append(asked, target.Path)
		return false
	})
	if res.Outcome != "stale" || reason(res) != "not_reproduced" || *res.Subject != "sub/new.md" || len(res.Written) != 0 {
		t.Fatalf("%+v", res)
	}
	if !slices.Equal(asked, []string{"sub/new.md"}) {
		t.Fatalf("asked about %v", asked)
	}
	if treeHash(t, dir) != before {
		t.Fatal("an unreproduced plan changed the project")
	}
}

// Review L3: when nothing was written, the directories this apply created
// are removed again if they are empty, for a refusal at write time and for
// a failure, which is write_failed rather than partially_applied.
func TestApplyLeavesNoDirectoriesWhenNothingIsWritten(t *testing.T) {
	dir := t.TempDir()
	beforeCommit = func(path string) { write(t, dir, path, "theirs") }
	res := apply(t, dir, planOf(create("a/b/c.md", "ours")))
	beforeCommit = func(string) {}
	// The directories hold the other file, so they stay, and are reported.
	if res.Outcome != "stale" || !slices.Equal(res.DirectoriesCreated, []string{"a", "a/b"}) || read(t, dir, "a/b/c.md") != "theirs" {
		t.Fatalf("stale: %+v", res)
	}
	assertNoTemporary(t, dir)

	dir = t.TempDir()
	before := treeHash(t, dir)
	writeData = func(*os.File, []byte) error { return errors.New("injected") }
	res = apply(t, dir, planOf(create("x/y/z.md", "z")))
	writeData = defaultWriteData
	if res.Outcome != "write_failed" || !res.Interrupted || reason(res) != "write_failed" || len(res.Written) != 0 || len(res.DirectoriesCreated) != 0 {
		t.Fatalf("failure: %+v", res)
	}
	if treeHash(t, dir) != before {
		t.Fatal("a failed apply left directories behind")
	}
}
