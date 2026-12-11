package stackapply

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/system"
)

// The limits of research R-08.
const (
	DefaultStepTimeout   = 10 * time.Minute
	DefaultMaxEntries    = 20000
	DefaultMaxTotalBytes = 256 << 20
	DefaultMaxFileBytes  = 64 << 20
)

// Options tune Apply. The zero value uses the limits of R-08, exec.LookPath
// and no output; the limits and BeforeRename exist for tests.
type Options struct {
	StepTimeout   time.Duration
	MaxEntries    int
	MaxTotalBytes int64
	MaxFileBytes  int64
	LookPath      func(string) (string, error)
	// Stdout and Stderr receive the generators' output, never parsed.
	Stdout, Stderr io.Writer
	// BeforeRename runs after the output is complete, just before the
	// rename onto the target.
	BeforeRename func()
}

func (o Options) withDefaults() Options {
	if o.StepTimeout <= 0 {
		o.StepTimeout = DefaultStepTimeout
	}
	if o.MaxEntries <= 0 {
		o.MaxEntries = DefaultMaxEntries
	}
	if o.MaxTotalBytes <= 0 {
		o.MaxTotalBytes = DefaultMaxTotalBytes
	}
	if o.MaxFileBytes <= 0 {
		o.MaxFileBytes = DefaultMaxFileBytes
	}
	if o.LookPath == nil {
		o.LookPath = exec.LookPath
	}
	if o.BeforeRename == nil {
		o.BeforeRename = func() {}
	}
	return o
}

// StepResult is the exit code of one step that ran; -1 when it was
// interrupted or could not start.
type StepResult struct {
	Program  string
	ExitCode int
}

// Result is the outcome of Apply (contracts/new.md). Reason and Subject
// are set for any outcome but created.
type Result struct {
	Outcome string
	Reason  string
	Subject string
	Steps   []StepResult
	// StagingLeft names a staging directory that could not be removed.
	StagingLeft string
}

func fail(outcome, reason, subject string, steps []StepResult) Result {
	return Result{Outcome: outcome, Reason: reason, Subject: subject, Steps: steps}
}

// Apply creates plan's project (F017-FR-016): it re-checks the target, runs
// the steps in a staging directory next to the target, verifies the output,
// and moves it onto the target with one rename. On any other outcome than
// created, nothing reaches the target and the staging directory is removed.
// The caller has checked the plan with stack.Reproduces.
func Apply(ctx context.Context, plan stack.Plan, launcher system.Launcher, opts Options) (result Result) {
	if !platformSupported {
		return fail("platform_unsupported", "platform", "", nil)
	}
	opts = opts.withDefaults()
	steps := []StepResult{}
	target := plan.Choices.Target
	resolved, refusal := CheckTarget(target)
	if refusal != nil {
		return fail(refusal.Outcome, refusal.Reason, refusal.Subject, steps)
	}
	if resolved != target {
		return fail("target_parent_missing", "target_moved", target, steps)
	}
	if program, _ := MissingProgram(plan, opts.LookPath); program != "" {
		return fail("generator_missing", "not_found", program, steps)
	}
	if !validProjectDir(plan.ProjectDir) {
		return fail("internal_failure", "project_dir", plan.ProjectDir, steps)
	}
	staging, err := os.MkdirTemp(filepath.Dir(target), ".ai-dev-new-*")
	if err != nil {
		return fail("internal_failure", "staging", "", steps)
	}
	defer func() {
		if removeStaging(staging) != nil {
			result.StagingLeft = staging
		}
	}()
	project := filepath.Join(staging, plan.ProjectDir)

	var specKitSteps []stack.Step
	for _, step := range plan.Steps {
		if step.Workdir == stack.WorkdirSpecKit {
			specKitSteps = append(specKitSteps, step)
			continue
		}
		dir := staging
		if step.Workdir == stack.WorkdirProject {
			if err := os.Mkdir(project, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
				return fail("internal_failure", "project_dir", plan.ProjectDir, steps)
			}
			// A generator may have made the project directory something
			// else, such as a link; no step runs through it (review L3).
			if info, err := os.Lstat(project); err != nil || !info.IsDir() {
				return fail("unsafe_output", "project_dir", plan.ProjectDir, steps)
			}
			dir = project
		}
		stepResult, outcome := runStep(ctx, launcher, step, dir, opts)
		steps = append(steps, stepResult)
		if outcome != "" {
			return fail(outcome, outcome, step.Program, steps)
		}
	}
	if outcome, reason, subject := verify(project, opts); outcome != "" {
		return fail(outcome, reason, subject, steps)
	}
	if len(specKitSteps) > 0 {
		specKit := filepath.Join(staging, specKitDir)
		if err := os.Mkdir(specKit, 0o755); err != nil {
			return fail("internal_failure", "speckit_dir", "", steps)
		}
		if outcome, subject := writeHarness(specKit, plan.Harness, true); outcome != "" {
			return fail(outcome, outcome, subject, steps)
		}
		for _, step := range specKitSteps {
			result, outcome := runStep(ctx, launcher, step, specKit, opts)
			steps = append(steps, result)
			if outcome != "" {
				return fail(outcome, outcome, step.Program, steps)
			}
		}
		if outcome, reason, subject := verify(specKit, opts); outcome != "" {
			return fail(outcome, reason, subject, steps)
		}
		if subject := changedBeforeFile(specKit, plan.Harness); subject != "" {
			return fail("harness_collision", "changed", subject, steps)
		}
		if outcome, subject := combine(specKit, project); outcome != "" {
			return fail(outcome, outcome, subject, steps)
		}
		if outcome, reason, subject := verify(project, opts); outcome != "" {
			return fail(outcome, reason, subject, steps)
		}
	}
	if outcome, subject := writeHarness(project, plan.Harness, false); outcome != "" {
		return fail(outcome, outcome, subject, steps)
	}
	opts.BeforeRename()
	if err := renameOnto(project, target); err != nil {
		if targetNotEmpty(err) {
			return fail("target_not_empty", "not_empty", target, steps)
		}
		return fail("internal_failure", "rename", target, steps)
	}
	return Result{Outcome: "created", Steps: steps}
}

// removeStaging removes the staging directory. A generator may leave a
// directory it cannot be removed from, so on failure every directory in
// staging is made writable and the removal tried again (review L2).
// On Windows a file of a just-ended process, or one a scanner opened, can
// hold a name for a moment, so the removal is retried for up to 2 s.
func removeStaging(staging string) error {
	if err := os.RemoveAll(staging); err == nil {
		return nil
	}
	filepath.WalkDir(staging, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			os.Chmod(p, 0o700)
		}
		return nil
	})
	err := os.RemoveAll(staging)
	for deadline := time.Now().Add(2 * time.Second); err != nil && time.Now().Before(deadline); {
		time.Sleep(50 * time.Millisecond)
		err = os.RemoveAll(staging)
	}
	return err
}

// specKitDir is Spec Kit's own folder in staging. A project directory is
// a validated name that never starts with a dot, so the two cannot meet.
const specKitDir = ".speckit"

// writeHarness creates the harness files whose BeforeGenerators equals
// before, inside an os.Root on dir, each with O_EXCL: an existing path is a
// collision (F017-FR-023). It returns the outcome and the path.
func writeHarness(dir string, files []stack.HarnessFile, before bool) (outcome, subject string) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "internal_failure", ""
	}
	defer root.Close()
	for _, f := range files {
		if f.BeforeGenerators != before {
			continue
		}
		if parent := filepath.Dir(filepath.FromSlash(f.Path)); parent != "." {
			if err := root.MkdirAll(parent, 0o755); err != nil {
				return "harness_collision", f.Path
			}
		}
		file, err := root.OpenFile(filepath.FromSlash(f.Path), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			return "harness_collision", f.Path
		}
		if err != nil {
			return "internal_failure", f.Path
		}
		_, werr := io.WriteString(file, f.Content)
		if cerr := file.Close(); werr != nil || cerr != nil {
			return "internal_failure", f.Path
		}
	}
	return "", ""
}

// changedBeforeFile returns the first file written before Spec Kit that is
// no longer byte for byte as planned (R-08 step 3).
func changedBeforeFile(dir string, files []stack.HarnessFile) string {
	for _, f := range files {
		if !f.BeforeGenerators {
			continue
		}
		info, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(f.Path)))
		if err != nil || !info.Mode().IsRegular() {
			return f.Path
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f.Path)))
		if err != nil || string(data) != f.Content {
			return f.Path
		}
	}
	return ""
}

// combine moves Spec Kit's verified output into the verified project. A
// path the project already has as a file, or as anything but a directory
// where Spec Kit has one, is a collision: nothing is merged (Phase 4
// decision, F017-FR-023).
func combine(from, into string) (outcome, subject string) {
	err := filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			outcome = "internal_failure"
			return err
		}
		rel, _ := filepath.Rel(from, p)
		if rel == "." {
			return nil
		}
		target := filepath.Join(into, rel)
		info, statErr := os.Lstat(target)
		if d.IsDir() {
			if statErr == nil && info.IsDir() {
				return nil
			}
			if statErr == nil {
				outcome, subject = "harness_collision", filepath.ToSlash(rel)
				return errStop
			}
			if err := os.Mkdir(target, 0o755); err != nil {
				outcome = "internal_failure"
				return err
			}
			return nil
		}
		if statErr == nil || !errors.Is(statErr, fs.ErrNotExist) {
			outcome, subject = "harness_collision", filepath.ToSlash(rel)
			return errStop
		}
		if err := os.Rename(p, target); err != nil {
			outcome = "internal_failure"
			return err
		}
		return nil
	})
	if err != nil && outcome == "" {
		outcome = "internal_failure"
	}
	return outcome, subject
}

// validProjectDir accepts one plain path segment that the platform stores
// as given (T097).
func validProjectDir(dir string) bool {
	return dir != "" && !strings.HasPrefix(dir, ".") && !strings.ContainsAny(dir, `/\`) && validName(dir)
}

// runStep runs one step with its time limit. It returns the step's result
// and, when it did not succeed, the outcome.
func runStep(ctx context.Context, launcher system.Launcher, step stack.Step, dir string, opts Options) (StepResult, string) {
	stepCtx, cancel := context.WithTimeout(ctx, opts.StepTimeout)
	defer cancel()
	result := StepResult{Program: step.Program, ExitCode: -1}
	handle, err := launcher.Launch(stepCtx, system.Spec{
		Name: step.Program, Args: step.Argv, Dir: dir, Env: step.Env, Stdout: opts.Stdout, Stderr: opts.Stderr,
		// No process the step leaves behind may write after it (review M1).
		ProcessGroup: true,
		// The arguments come from the catalog and validated metadata
		// (F020-FR-008): a batch generator (npm.cmd, gradle.bat) may run
		// only when every one is inert to cmd.exe.
		Batch: system.BatchCatalogArgs,
	})
	if err != nil {
		if ctx.Err() != nil {
			return result, "cancelled"
		}
		if errors.Is(err, exec.ErrNotFound) {
			return result, "generator_missing"
		}
		// A batch file ai-dev may not run with these arguments, refused
		// before it started (F020-FR-008, contracts/windows-cli.md).
		var unsafe *system.UnsafeLauncherError
		if errors.As(err, &unsafe) {
			return result, "unsafe_launcher"
		}
		return result, "generator_failed"
	}
	status, _ := handle.Wait()
	if status.Exited {
		result.ExitCode = status.ExitCode
	}
	switch {
	case ctx.Err() != nil:
		return result, "cancelled"
	case errors.Is(stepCtx.Err(), context.DeadlineExceeded):
		return result, "generator_timeout"
	case !status.Exited || status.ExitCode != 0:
		return result, "generator_failed"
	}
	return result, ""
}

// errStop ends the verification walk early.
var errStop = errors.New("stop")

// verify walks the generated output without following links (F017-FR-008,
// R-08 step 4). It returns the refusal's outcome, reason and subject.
func verify(project string, opts Options) (outcome, reason, subject string) {
	info, err := os.Lstat(project)
	if err != nil || !info.IsDir() {
		return "unsafe_output", "no_project_dir", filepath.Base(project)
	}
	root, err := os.OpenRoot(project)
	if err != nil {
		return "internal_failure", "verify", ""
	}
	defer root.Close()
	entries, total := 0, int64(0)
	walkErr := fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			outcome, reason, subject = "unsafe_output", "unreadable", p
			return errStop
		}
		if p == "." {
			return nil
		}
		entries++
		if entries > opts.MaxEntries {
			outcome, reason = "output_too_large", "entries"
			return errStop
		}
		if strings.EqualFold(d.Name(), ".git") {
			outcome, reason, subject = "unsafe_output", "git", p
			return errStop
		}
		switch t := d.Type(); {
		case t.IsDir():
			return nil
		case !t.IsRegular():
			outcome, reason, subject = "unsafe_output", "special_file", p
			return errStop
		}
		info, err := d.Info()
		if err != nil {
			outcome, reason, subject = "unsafe_output", "unreadable", p
			return errStop
		}
		if info.Size() > opts.MaxFileBytes {
			outcome, reason, subject = "output_too_large", "file_size", p
			return errStop
		}
		if total += info.Size(); total > opts.MaxTotalBytes {
			outcome, reason = "output_too_large", "total_size"
			return errStop
		}
		return nil
	})
	if walkErr != nil && outcome == "" {
		return "internal_failure", "verify", ""
	}
	return outcome, reason, subject
}
