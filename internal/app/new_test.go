//go:build darwin || linux || windows

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/gitstore"
	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/stackapply"
	"github.com/germanmunozs/ai-dev/internal/system"
)

// productionDir is a physical temporary directory on the filesystem the
// plan output check accepts, or the test is skipped (as in advise_plan).
func productionDir(t *testing.T) string {
	t.Helper()
	dir := physicalDir(t)
	if obs, err := gitstore.ObserveFilesystem(dir); err != nil || !obs.Local ||
		obs.FilesystemType != map[string]string{"darwin": "apfs", "linux": "ext4"}[runtime.GOOS] {
		t.Skip("the temporary directory is not on a production filesystem")
	}
	return dir
}

type newRun struct {
	code           int
	stdout, stderr string
}

func (r newRun) result(t *testing.T) newResult {
	t.Helper()
	var res newResult
	if err := json.Unmarshal([]byte(r.stdout), &res); err != nil || strings.Count(r.stdout, "\n") != 1 {
		t.Fatalf("not one JSON line: %v\n%q\n%s", err, r.stdout, r.stderr)
	}
	return res
}

func newCommandDeps(workingDir string, opts stackapply.Options) newDeps {
	return newDeps{
		Launcher:    system.OSLauncher{},
		Executor:    system.OSExecutor{},
		LookPath:    exec.LookPath,
		GOOS:        "linux",
		Stdin:       strings.NewReader(""),
		WorkingDir:  func() (string, error) { return workingDir, nil },
		CheckParent: gitmanager.ProductionParentCheck(gitstore.ObserveFilesystem),
		Apply:       opts,
		Today:       func() string { return "2026-12-01" },
	}
}

func runNewIn(t *testing.T, workingDir string, opts stackapply.Options, args ...string) newRun {
	t.Helper()
	var stdout, stderr bytes.Buffer
	nd := newCommandDeps(workingDir, opts)
	nd.Stdout, nd.Stderr = &stdout, &stderr
	code := runNewCommand(context.Background(), args, nd)
	return newRun{code, stdout.String(), stderr.String()}
}

func planArgs(target, output string, extra ...string) []string {
	return append([]string{"plan", "--project-dir", target, "--lang", "go", "--version", "1.27", "--build", "go",
		"--output", output, "--format", "json"}, extra...)
}

// F017-FR-018: `new options` in text and JSON.
func TestNewOptions(t *testing.T) {
	newFakes(t)
	dir := physicalDir(t)
	run := runNewIn(t, dir, stackapply.Options{}, "options", "--format", "json")
	if run.code != 0 || run.stdout != string(stack.OptionsDocument()) {
		t.Fatalf("json: %d %q", run.code, run.stderr)
	}
	run = runNewIn(t, dir, stackapply.Options{}, "options")
	if run.code != 0 {
		t.Fatalf("text: %d", run.code)
	}
	inOrder(t, run.stdout, "java", "21, 25 (default 25)", "spring-boot 4.2.0", "gradle, maven", "kotlin", "go", "python", "django 6.1.3",
		"typescript", "react 9.4.0", "Rules:", "spring-boot-java", "kotlin-gradle-only", "Harness components:", "tests-lint-format",
		"Generators:", "npm", "uses the network", "accepts npm's download prompt for the pinned generator automatically", "Pinned tools:", "vitest 5.1.2")
	for _, args := range [][]string{{"options", "--format", "yaml"}, {"options", "extra"}} {
		if run := runNewIn(t, dir, stackapply.Options{}, args...); run.code != 2 {
			t.Errorf("%v: exit %d", args, run.code)
		}
	}
}

// F017-FR-015, FR-020: `new plan` writes the canonical plan outside the
// target and reports it.
func TestNewPlanWritesThePlan(t *testing.T) {
	newFakes(t)
	parent := productionDir(t)
	target, output := filepath.Join(parent, "svc"), filepath.Join(parent, "plan.json")
	run := runNewIn(t, parent, stackapply.Options{}, planArgs(target, output, "--harness", "agent-harness")...)
	res := run.result(t)
	want, _ := stack.BuildPlan(stack.Request{Target: target, Choice: goStackChoice("1.27"), Components: []string{"agent-harness"}})
	if run.code != 0 || res.Outcome != "plan_written" || res.Output == nil || *res.Output != output ||
		res.PlanDigest == nil || *res.PlanDigest != stack.PlanDigest(want) || len(res.Notices) != 0 {
		t.Fatalf("%d %+v %s", run.code, res, run.stderr)
	}
	data, err := os.ReadFile(output)
	if err != nil || !bytes.Equal(data, stack.EncodePlanFile(want)) {
		t.Fatalf("plan file: %v", err)
	}
	if info, _ := os.Stat(output); info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode())
	}
	if !slices.Equal(want.Choices.Agents, []string{"claude-code", "codex-cli"}) {
		t.Errorf("default agents %v", want.Choices.Agents)
	}
	if _, err := os.Lstat(target); err == nil {
		t.Error("planning created the target")
	}
	// The text form lists the plan.
	run = runNewIn(t, parent, stackapply.Options{}, "plan", "--project-dir", filepath.Join(parent, "svc2"), "--lang", "go",
		"--version", "1.27", "--build", "go", "--output", filepath.Join(parent, "plan2.json"))
	inOrder(t, run.stdout, "Plan for", `"go" "mod" "init" "svc2"`, "Plan digest: sha256:", "Plan written to")
}

func goStackChoice(version string) stack.Choice {
	return stack.Choice{Language: "go", LanguageVersion: version, Framework: "none", Build: "go"}
}

// The target defaults to the working directory; a relative output is then
// inside it and refused.
func TestNewPlanDefaultsToTheWorkingDirectory(t *testing.T) {
	newFakes(t)
	parent := productionDir(t)
	work := filepath.Join(parent, "here")
	os.Mkdir(work, 0o755)
	base := []string{"plan", "--lang", "go", "--version", "1.27", "--build", "go", "--format", "json"}
	run := runNewIn(t, work, stackapply.Options{}, append(base, "--output", filepath.Join(parent, "p.json"))...)
	if res := run.result(t); run.code != 0 || res.Target == nil || *res.Target != work {
		t.Fatalf("%d %+v", run.code, res)
	}
	run = runNewIn(t, work, stackapply.Options{}, append(base, "--output", "plan.json")...)
	if res := run.result(t); run.code != 2 || res.Outcome != "unsafe_output_path" {
		t.Fatalf("%d %+v", run.code, res)
	}
	if entries, _ := os.ReadDir(work); len(entries) != 0 {
		t.Errorf("wrote into the target: %v", entries)
	}
}

// Usage errors exit 2 and write nothing.
func TestNewPlanUsage(t *testing.T) {
	newFakes(t)
	parent := physicalDir(t)
	target, output := filepath.Join(parent, "svc"), filepath.Join(parent, "plan.json")
	cases := [][]string{
		{"plan", "--project-dir", target, "--version", "1.27", "--build", "go", "--output", output},
		{"plan", "--project-dir", target, "--lang", "go", "--build", "go", "--output", output},
		{"plan", "--project-dir", target, "--lang", "go", "--version", "1.27", "--output", output},
		{"plan", "--project-dir", target, "--lang", "go", "--version", "1.27", "--build", "go"},
		planArgs(target, output, "--color", "red"),
		planArgs(target, output, "--name", "-rf"),
		planArgs(target, output, "--module", "a b"),
		planArgs(target, output, "--group", "com.example"),
		planArgs(target, output, "--harness", "docs"),
		{"plan", "--project-dir", target, "--lang", "java", "--version", "25", "--framework", "spring-boot", "--build", "gradle", "--output", output},
		append(planArgs(target, output), "--format", "yaml"),
		planArgs(target, output, "extra"),
	}
	for _, args := range cases {
		run := runNewIn(t, parent, stackapply.Options{}, args...)
		if run.code != 2 {
			t.Errorf("%v: exit %d %s %s", args, run.code, run.stdout, run.stderr)
		}
		if _, err := os.Lstat(output); err == nil {
			t.Fatalf("%v wrote the plan", args)
		}
	}
}

// Domain refusals exit 1 with the reason, and write no plan.
func TestNewPlanRefusals(t *testing.T) {
	_, _ = newFakes(t)
	parent := productionDir(t)
	output := filepath.Join(parent, "plan.json")
	full := filepath.Join(parent, "full")
	os.Mkdir(full, 0o755)
	os.WriteFile(filepath.Join(full, "f"), nil, 0o644)
	cases := []struct {
		args            []string
		outcome, reason string
		subject         string
		path            string
	}{
		{[]string{"plan", "--project-dir", filepath.Join(parent, "k"), "--lang", "kotlin", "--version", "25", "--build", "maven", "--output", output, "--format", "json"},
			"incompatible", "kotlin-gradle-only", "", ""},
		{planArgs(full, output), "target_not_empty", "", "", ""},
		{planArgs(filepath.Join(parent, "no", "svc"), output), "target_parent_missing", "", "", ""},
		{planArgs(filepath.Join(parent, "svc"), output), "generator_missing", "", "go", "empty"},
	}
	for _, c := range cases {
		if c.path == "empty" {
			// An empty PATH, since /usr/bin may hold a real generator (SC-007).
			t.Setenv("PATH", t.TempDir())
		}
		run := runNewIn(t, parent, stackapply.Options{}, c.args...)
		res := run.result(t)
		if run.code != 1 || res.Outcome != c.outcome || (c.reason != "" && (res.Reason == nil || *res.Reason != c.reason)) ||
			(c.subject != "" && (res.Subject == nil || *res.Subject != c.subject)) {
			t.Errorf("%v: %d %+v", c.args, run.code, res)
		}
		if _, err := os.Lstat(output); err == nil {
			t.Fatalf("%v wrote the plan", c.args)
		}
	}
}

// R-09: the output follows 008's rules: never an existing file, the
// target, or the Git areas of a work tree that holds the target.
func TestNewPlanOutputRules(t *testing.T) {
	newFakes(t)
	parent := productionDir(t)
	existing := filepath.Join(parent, "exists.json")
	os.WriteFile(existing, []byte("x"), 0o644)
	repo := filepath.Join(parent, "repo")
	os.Mkdir(repo, 0o755)
	if out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
		t.Skipf("git init: %v %s", err, out)
	}
	cases := []struct {
		target, output, outcome string
	}{
		{filepath.Join(parent, "svc"), existing, "output_exists"},
		{filepath.Join(parent, "svc"), filepath.Join(parent, "svc", "plan.json"), "unsafe_output_path"},
		{filepath.Join(repo, "svc"), filepath.Join(repo, "plan.json"), "unsafe_output_path"},
		{filepath.Join(repo, "svc"), filepath.Join(repo, ".git", "plan.json"), "unsafe_output_path"},
	}
	for _, c := range cases {
		run := runNewIn(t, parent, stackapply.Options{}, planArgs(c.target, c.output)...)
		if res := run.result(t); run.code != 2 || res.Outcome != c.outcome {
			t.Errorf("%s: %d %+v", c.output, run.code, res)
		}
	}
	if data, _ := os.ReadFile(existing); string(data) != "x" {
		t.Error("overwrote the existing file")
	}
}

// Spec Edge Cases: the language notice is in the result, and the plan
// file is the same with or without it.
func TestNewPlanLanguageNotice(t *testing.T) {
	newFakes(t)
	parent := productionDir(t)
	target, output := filepath.Join(parent, "svc"), filepath.Join(parent, "plan.json")
	args := planArgs(target, output)
	args[6] = "1.26"
	run := runNewIn(t, parent, stackapply.Options{}, args...)
	res := run.result(t)
	if run.code != 0 || !slices.Equal(res.Notices, []string{"language_version_missing"}) {
		t.Fatalf("%d %+v", run.code, res)
	}
	want, _ := stack.BuildPlan(stack.Request{Target: target, Choice: goStackChoice("1.26")})
	if data, _ := os.ReadFile(output); !bytes.Equal(data, stack.EncodePlanFile(want)) {
		t.Error("the notice changed the plan")
	}
}

// T052 (F1): when `new apply` runs `uv add`, which needs the version with
// Python downloads off, the notice says so and how to install it; when
// only the project's own commands need it, the text is unchanged.
func TestNewPlanLanguageNoticeText(t *testing.T) {
	newFakes(t)
	t.Setenv("AI_DEV_FAKE_MODE", "exit3") // `uv python find` fails
	t.Setenv("AI_DEV_FAKE_MODE_ON", "uv")
	parent := productionDir(t)
	const needed = "Notice: language_version_missing: python 3.15 does not seem installed; " +
		"new apply needs it (uv add runs with Python downloads off): install it with uv python install 3.15.\n"
	const later = "does not seem installed; the project's own commands will need it.\n"
	cases := []struct {
		name  string
		args  []string
		ch    stack.Choice
		comps []string
		want  string
	}{
		{"python-lint", []string{"--lang", "python", "--version", "3.15", "--build", "uv", "--harness", "tests-lint-format"},
			stack.Choice{Language: "python", LanguageVersion: "3.15", Framework: "none", Build: "uv"}, []string{"tests-lint-format"}, needed},
		{"django", []string{"--lang", "python", "--version", "3.15", "--framework", "django", "--framework-version", "6.1.3", "--build", "uv"},
			stack.Choice{Language: "python", LanguageVersion: "3.15", Framework: "django", FrameworkVersion: "6.1.3", Build: "uv"}, nil,
			needed},
		{"python-bare", []string{"--lang", "python", "--version", "3.15", "--build", "uv", "--harness", "ci-commands"},
			stack.Choice{Language: "python", LanguageVersion: "3.15", Framework: "none", Build: "uv"}, []string{"ci-commands"},
			"Notice: language_version_missing: python 3.15 " + later},
		{"go", []string{"--lang", "go", "--version", "1.26", "--build", "go"}, goStackChoice("1.26"), nil,
			"Notice: language_version_missing: go 1.26 " + later},
	}
	for _, c := range cases {
		target, output := filepath.Join(parent, c.name), filepath.Join(parent, c.name+".json")
		args := append([]string{"plan", "--project-dir", target, "--output", output}, c.args...)
		run := runNewIn(t, parent, stackapply.Options{}, args...)
		if run.code != 0 || strings.Count(run.stdout, "Notice:") != 1 || !strings.Contains(run.stdout, c.want) {
			t.Errorf("%s: exit %d\n%s\n%s", c.name, run.code, run.stdout, run.stderr)
		}
		want, _ := stack.BuildPlan(stack.Request{Target: target, Choice: c.ch, Components: c.comps})
		if data, _ := os.ReadFile(output); !bytes.Equal(data, stack.EncodePlanFile(want)) {
			t.Errorf("%s: the notice changed the plan", c.name)
		}
	}
}
