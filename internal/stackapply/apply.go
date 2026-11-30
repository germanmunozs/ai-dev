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
}

func fail(outcome, reason, subject string, steps []StepResult) Result {
	return Result{Outcome: outcome, Reason: reason, Subject: subject, Steps: steps}
}

// Apply creates plan's project (F017-FR-016): it re-checks the target, runs
// the steps in a staging directory next to the target, verifies the output,
// and moves it onto the target with one rename. On any other outcome than
// created, nothing reaches the target and the staging directory is removed.
// The caller has checked the plan with stack.Reproduces.
func Apply(ctx context.Context, plan stack.Plan, launcher system.Launcher, opts Options) Result {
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
	defer os.RemoveAll(staging)
	project := filepath.Join(staging, plan.ProjectDir)

	for _, step := range plan.Steps {
		dir := staging
		if step.Workdir == stack.WorkdirProject {
			if err := os.Mkdir(project, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
				return fail("internal_failure", "project_dir", plan.ProjectDir, steps)
			}
			dir = project
		}
		result, outcome := runStep(ctx, launcher, step, dir, opts)
		steps = append(steps, result)
		if outcome != "" {
			return fail(outcome, outcome, step.Program, steps)
		}
	}
	if outcome, reason, subject := verify(project, opts); outcome != "" {
		return fail(outcome, reason, subject, steps)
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

// validProjectDir accepts one plain path segment.
func validProjectDir(dir string) bool {
	return dir != "" && dir != "." && dir != ".." && !strings.ContainsAny(dir, `/\`) && !strings.HasPrefix(dir, ".ai-dev-new-")
}

// runStep runs one step with its time limit. It returns the step's result
// and, when it did not succeed, the outcome.
func runStep(ctx context.Context, launcher system.Launcher, step stack.Step, dir string, opts Options) (StepResult, string) {
	stepCtx, cancel := context.WithTimeout(ctx, opts.StepTimeout)
	defer cancel()
	result := StepResult{Program: step.Program, ExitCode: -1}
	handle, err := launcher.Launch(stepCtx, system.Spec{
		Name: step.Program, Args: step.Argv, Dir: dir, Env: step.Env, Stdout: opts.Stdout, Stderr: opts.Stderr,
	})
	if err != nil {
		if ctx.Err() != nil {
			return result, "cancelled"
		}
		if errors.Is(err, exec.ErrNotFound) {
			return result, "generator_missing"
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
