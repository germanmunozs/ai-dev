package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

// The end-to-end tests of ai-dev new run the built binary with the fake
// generators of internal/stackapply alone on PATH: no real generator and no
// coding agent runs, and no network is needed (SC-007).

type newEnv struct {
	bin, log string
	env      []string
}

func newEnvironment(t *testing.T) newEnv {
	t.Helper()
	bin := buildAIDev(t)
	fakes := t.TempDir()
	source := filepath.Join("..", "..", "internal", "stackapply", "testdata", "fakes")
	entries, err := os.ReadDir(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(source, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if e.Name() == "fake.sh" {
			err = os.WriteFile(filepath.Join(fakes, e.Name()), data, 0o644)
		} else {
			fakeagent.InstallScript(t, fakes, e.Name(), data)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	log := filepath.Join(t.TempDir(), "calls.log")
	env := append([]string{"PATH=" + fakes + string(os.PathListSeparator) + systemPath(), "HOME=" + t.TempDir(), "AI_DEV_FAKE_LOG=" + log}, fakeagent.ScriptEnv(t)...)
	if runtime.GOOS == "windows" {
		env = append(env, "USERPROFILE="+t.TempDir(), "SystemRoot="+os.Getenv("SystemRoot"))
	}
	return newEnv{bin, log, env}
}

func (e newEnv) run(t *testing.T, dir string, extraEnv []string, args ...string) (int, string, string) {
	t.Helper()
	cmd := exec.Command(e.bin, args...)
	cmd.Dir, cmd.Env = dir, append(slices.Clone(e.env), extraEnv...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, stdout.String(), stderr.String()
}

// newParent is a physical temporary directory on a filesystem the plan
// output accepts.
func newParent(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !onProductionFilesystem(dir) {
		t.Skip("the temporary directory is not on a production filesystem")
	}
	return dir
}

type newResultLine struct {
	Outcome    string  `json:"outcome"`
	PlanDigest *string `json:"plan_digest"`
	Subject    *string `json:"subject"`
}

func decodeNew(t *testing.T, stdout string) newResultLine {
	t.Helper()
	var r newResultLine
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		t.Fatalf("%v: %q", err, stdout)
	}
	return r
}

func newTree(root string) []string {
	var paths []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		paths = append(paths, rel+" "+d.Type().String())
		return nil
	})
	return paths
}

// SC-003, SC-006, SC-007: one stack per language, and Django, with all four harness
// components, planned and applied by the built binary. The fakes receive
// exactly the plan's argument vectors; the project holds every harness
// file; no staging, repository or agent configuration is left.
func TestNewEndToEnd(t *testing.T) {
	e := newEnvironment(t)
	stacks := [][]string{
		{"--lang", "java", "--version", "25", "--build", "gradle"},
		// T057: Maven too, for its .gitignore with no harness_collision.
		{"--lang", "java", "--version", "25", "--build", "maven"},
		{"--lang", "kotlin", "--version", "25", "--build", "gradle"},
		{"--lang", "go", "--version", "1.27", "--build", "go"},
		{"--lang", "python", "--version", "3.15", "--build", "uv"},
		// T054: Django too, for its .gitignore with no harness_collision.
		{"--lang", "python", "--version", "3.15", "--framework", "django", "--framework-version", "6.1.3", "--build", "uv"},
		{"--lang", "typescript", "--version", "24", "--build", "npm"},
		{"--lang", "javascript", "--version", "24", "--framework", "react", "--framework-version", "9.4.0", "--build", "npm"},
	}
	for _, choice := range stacks {
		t.Run(choice[1], func(t *testing.T) {
			os.Remove(e.log)
			parent, plans := newParent(t), newParent(t)
			target, planFile := filepath.Join(parent, "shop"), filepath.Join(plans, "plan.json")
			args := append(append([]string{"new", "plan", "--project-dir", target}, choice...),
				"--harness", "tests-lint-format", "--harness", "ci-commands", "--harness", "agent-harness", "--harness", "speckit-constitution",
				"--output", planFile, "--format", "json")
			code, stdout, stderr := e.run(t, plans, nil, args...)
			planned := decodeNew(t, stdout)
			if code != 0 || planned.Outcome != "plan_written" {
				t.Fatalf("plan: %d %s %s", code, stdout, stderr)
			}
			code, stdout, stderr = e.run(t, plans, nil, "new", "apply", "--plan", planFile, "--confirm-plan", *planned.PlanDigest, "--format", "json")
			if applied := decodeNew(t, stdout); code != 0 || applied.Outcome != "created" {
				t.Fatalf("apply: %d %s %s", code, stdout, stderr)
			}
			data, _ := os.ReadFile(planFile)
			plan, refusal := stack.ParsePlan(data)
			if refusal != nil {
				t.Fatal(*refusal)
			}
			calls, _ := os.ReadFile(e.log)
			var ran []string
			for _, line := range strings.Split(string(calls), "\n") {
				if line != "" && !strings.HasPrefix(line, "  ") && !strings.HasSuffix(line, "[version]") && !strings.HasSuffix(line, "[--version]") &&
					!strings.Contains(line, "[python] [find]") && !strings.HasPrefix(line, "java ") {
					ran = append(ran, line)
				}
			}
			var want []string
			for _, s := range plan.Steps {
				line := s.Program
				for _, arg := range s.Argv {
					line += " [" + arg + "]"
				}
				want = append(want, line)
			}
			if !slices.Equal(ran, want) {
				t.Errorf("generator calls:\n%s\nwant:\n%s", strings.Join(ran, "\n"), strings.Join(want, "\n"))
			}
			for _, f := range plan.Harness {
				if got, err := os.ReadFile(filepath.Join(target, f.Path)); err != nil || string(got) != f.Content {
					t.Errorf("%s: %v", f.Path, err)
				}
			}
			if leftover, _ := filepath.Glob(filepath.Join(parent, ".ai-dev-new-*")); len(leftover) != 0 {
				t.Errorf("staging left: %v", leftover)
			}
			for _, p := range []string{".git", ".ai-dev/agents.json", "workflow-state.json"} {
				if _, err := os.Lstat(filepath.Join(target, p)); err == nil {
					t.Errorf("%s exists", p)
				}
			}
		})
	}
}

// SC-004, quickstart step 3: every refusal and failure leaves the parent
// as it was, with no staging directory.
func TestNewEndToEndRefusals(t *testing.T) {
	e := newEnvironment(t)
	cases := []struct {
		name    string
		stackOf []string
		env     []string
		prepare func(target, planFile string) string
		outcome string
		subject string
	}{
		{name: "wrong digest", prepare: func(string, string) string { return "sha256:" + strings.Repeat("0", 64) }, outcome: "digest_mismatch"},
		{name: "plan modified", prepare: func(_, planFile string) string {
			data, _ := os.ReadFile(planFile)
			os.WriteFile(planFile, bytes.Replace(data, []byte(`"shop"`), []byte(`"shoq"`), 1), 0o600)
			return ""
		}, outcome: "plan_modified"},
		{name: "target filled", prepare: func(target, _ string) string {
			os.Mkdir(target, 0o755)
			os.WriteFile(filepath.Join(target, "README"), nil, 0o644)
			return ""
		}, outcome: "target_not_empty"},
		{name: "generator failed", env: []string{"AI_DEV_FAKE_MODE=exit3"}, outcome: "generator_failed", subject: "go"},
		{name: "symbolic link", env: []string{"AI_DEV_FAKE_MODE=symlink"}, outcome: "unsafe_output", subject: "link"},
		{name: "harness collision", stackOf: []string{"--lang", "typescript", "--version", "24", "--build", "npm", "--harness", "tests-lint-format"},
			env: []string{"AI_DEV_FAKE_MODE=prettierrc"}, outcome: "harness_collision", subject: ".prettierrc.json"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parent, plans := newParent(t), newParent(t)
			target, planFile := filepath.Join(parent, "shop"), filepath.Join(plans, "plan.json")
			choice := c.stackOf
			if choice == nil {
				choice = []string{"--lang", "go", "--version", "1.27", "--build", "go"}
			}
			code, stdout, _ := e.run(t, plans, nil, append(append([]string{"new", "plan", "--project-dir", target}, choice...),
				"--output", planFile, "--format", "json")...)
			digest := *decodeNew(t, stdout).PlanDigest
			if code != 0 {
				t.Fatalf("plan: %d", code)
			}
			if c.prepare != nil {
				if d := c.prepare(target, planFile); d != "" {
					digest = d
				}
			}
			before := newTree(parent)
			code, stdout, stderr := e.run(t, plans, c.env, "new", "apply", "--plan", planFile, "--confirm-plan", digest, "--format", "json")
			r := decodeNew(t, stdout)
			if code != 1 || r.Outcome != c.outcome || (c.subject != "" && (r.Subject == nil || *r.Subject != c.subject)) {
				t.Fatalf("%d %s %s", code, stdout, stderr)
			}
			if after := newTree(parent); !slices.Equal(before, after) {
				t.Errorf("parent changed:\n%v\n%v", before, after)
			}
		})
	}
}

// SC-003: a hostile name is a usage error, and no generator runs.
func TestNewEndToEndHostileName(t *testing.T) {
	e := newEnvironment(t)
	parent := newParent(t)
	for _, name := range []string{"-rf", "$(id)", "a b", "--help"} {
		code, _, _ := e.run(t, parent, nil, "new", "plan", "--project-dir", filepath.Join(parent, "x"), "--lang", "go", "--version", "1.27",
			"--build", "go", "--name="+name, "--output", filepath.Join(parent, "p.json"))
		if code != 2 {
			t.Errorf("--name %q: exit %d", name, code)
		}
	}
	if calls, _ := os.ReadFile(e.log); len(calls) != 0 {
		t.Errorf("a generator ran:\n%s", calls)
	}
}

// Review M2: SIGTERM and SIGHUP during a generator step cancel the apply
// like SIGINT: exit 2, `cancelled`, and no staging folder left.
func TestNewEndToEndTerminationSignals(t *testing.T) {
	e := newEnvironment(t)
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGHUP} {
		t.Run(sig.String(), func(t *testing.T) {
			parent, plans := newParent(t), newParent(t)
			target, planFile := filepath.Join(parent, "shop"), filepath.Join(plans, "plan.json")
			code, stdout, _ := e.run(t, plans, nil, "new", "plan", "--project-dir", target, "--lang", "go", "--version", "1.27",
				"--build", "go", "--output", planFile, "--format", "json")
			if code != 0 {
				t.Fatalf("plan: %d", code)
			}
			digest := *decodeNew(t, stdout).PlanDigest
			cmd := exec.Command(e.bin, "new", "apply", "--plan", planFile, "--confirm-plan", digest, "--format", "json")
			cmd.Dir, cmd.Env = plans, append(slices.Clone(e.env), "AI_DEV_FAKE_MODE=sleep")
			ownProcessGroup(cmd)
			var out bytes.Buffer
			cmd.Stdout = &out
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(10 * time.Second)
			for {
				if staging, _ := filepath.Glob(filepath.Join(parent, ".ai-dev-new-*")); len(staging) > 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("the apply never started its staging")
				}
				time.Sleep(20 * time.Millisecond)
			}
			time.Sleep(300 * time.Millisecond)
			stopSignal(cmd.Process, sig)
			err := cmd.Wait()
			exit, _ := err.(*exec.ExitError)
			if exit == nil || exit.ExitCode() != 2 || decodeNew(t, out.String()).Outcome != "cancelled" {
				t.Fatalf("%v %q", err, out.String())
			}
			if leftover, _ := filepath.Glob(filepath.Join(parent, ".ai-dev-new-*")); len(leftover) != 0 {
				t.Errorf("staging left: %v", leftover)
			}
		})
	}
}
