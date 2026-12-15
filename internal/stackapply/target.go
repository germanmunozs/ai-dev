// Package stackapply creates the project of a stack plan. It is the only
// writer of `ai-dev new` and the only place that starts generators
// (Feature 017, research R-08, R-13).
package stackapply

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/system"
)

// CheckTarget resolves a target to its absolute physical path and checks
// it is absent or an empty directory whose parent exists (R-08 step 1). A
// directory holding only .git is not empty (spec Edge Cases).
func CheckTarget(target string) (string, *stack.Refusal) {
	// The name as typed: on Windows, Abs drops a trailing dot or space,
	// which would then name another directory (T097).
	if !validName(filepath.Base(target)) {
		return "", refuse(stack.OutcomeUsage, "invalid_target", target)
	}
	abs, err := filepath.Abs(target)
	if err != nil {
		return "", refuse("target_parent_missing", "unresolvable", target)
	}
	parent := filepath.Dir(abs)
	if parent == abs {
		return "", refuse("target_parent_missing", "root", abs)
	}
	if !validName(filepath.Base(abs)) {
		return "", refuse(stack.OutcomeUsage, "invalid_target", target)
	}
	physical, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return "", refuse("target_parent_missing", "missing", parent)
	}
	if info, err := os.Stat(physical); err != nil || !info.IsDir() {
		return "", refuse("target_parent_missing", "not_a_directory", parent)
	}
	resolved := filepath.Join(physical, filepath.Base(abs))
	info, err := os.Lstat(resolved)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return resolved, nil
	case err != nil:
		return "", refuse("target_not_empty", "unreadable", resolved)
	case !info.IsDir():
		return "", refuse("target_not_empty", "not_a_directory", resolved)
	}
	entries, err := os.ReadDir(resolved)
	if err != nil || len(entries) > 0 {
		return "", refuse("target_not_empty", "not_empty", resolved)
	}
	return resolved, nil
}

func refuse(outcome, reason, subject string) *stack.Refusal {
	return &stack.Refusal{Outcome: outcome, Reason: reason, Subject: subject}
}

// MissingProgram returns the first program of plan's steps that lookPath
// cannot find, with its official installation reference (F017-FR-006).
func MissingProgram(plan stack.Plan, lookPath func(string) (string, error)) (program, reference string) {
	for _, step := range plan.Steps {
		if _, err := lookPath(step.Program); err != nil {
			reference, _ = stack.Builtin().InstallReference(step.Program)
			return step.Program, reference
		}
	}
	return "", ""
}

// NoticeLanguageVersionMissing is the notice shown with a plan when the
// chosen language version does not seem installed (spec Edge Cases).
const NoticeLanguageVersionMissing = "language_version_missing"

const versionCommandTimeout = 10 * time.Second

// LanguageNotice runs the language's read-only version command for goos
// and returns the notice when the command is missing, fails or reports
// another version; otherwise "". It never blocks the plan.
func LanguageNotice(ctx context.Context, ch stack.Choice, goos string, launcher system.Launcher) string {
	lang, ok := stack.Builtin().Language(ch.Language)
	command := lang.VersionCommand[goos]
	if !ok || len(command) == 0 {
		return ""
	}
	argv := make([]string, len(command))
	for i, arg := range command {
		argv[i] = strings.ReplaceAll(arg, "{version}", ch.LanguageVersion)
	}
	ctx, cancel := context.WithTimeout(ctx, versionCommandTimeout)
	defer cancel()
	var out bytes.Buffer
	handle, err := launcher.Launch(ctx, system.Spec{Name: argv[0], Args: argv[1:], Stdout: &out, Stderr: &out, Batch: system.BatchCatalogArgs})
	if err != nil {
		return NoticeLanguageVersionMissing
	}
	if status, err := handle.Wait(); err != nil || !status.Exited || status.ExitCode != 0 {
		return NoticeLanguageVersionMissing
	}
	if !reportsVersion(argv[0], ch.LanguageVersion, out.String()) {
		return NoticeLanguageVersionMissing
	}
	return ""
}

// reportsVersion reads a version command's output. java_home and
// `uv python find` answer by their exit status alone.
func reportsVersion(program, version, out string) bool {
	switch program {
	case "java":
		return strings.Contains(out, `version "`+version+`"`) || strings.Contains(out, `version "`+version+".")
	case "go":
		return strings.Contains(out, "go"+version+".") || strings.Contains(out, "go"+version+" ")
	case "node":
		return strings.HasPrefix(strings.TrimSpace(out), "v"+version+".")
	}
	return true
}
