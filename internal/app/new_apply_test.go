//go:build darwin || linux || windows

package app

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/stackapply"
	"github.com/germanmunozs/ai-dev/internal/testutil/access"
)

// listTree lists every path under root with its type (SC-004).
func listTree(root string) []string {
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

// planFor writes a plan with `new plan` in a fresh parent and returns the
// parent, the target, the plan file (outside the parent) and the digest.
func newPlanFor(t *testing.T, extra ...string) (parent, target, planFile, digest string) {
	t.Helper()
	parent = productionDir(t)
	target = filepath.Join(parent, "svc")
	planFile = filepath.Join(productionDir(t), "plan.json")
	run := runNewIn(t, parent, stackapply.Options{}, planArgs(target, planFile, extra...)...)
	res := run.result(t)
	if run.code != 0 {
		t.Fatalf("plan: %+v %s", res, run.stderr)
	}
	return parent, target, planFile, *res.PlanDigest
}

func newApplyArgs(planFile, digest string) []string {
	return []string{"apply", "--plan", planFile, "--confirm-plan", digest, "--format", "json"}
}

// F017-FR-016: apply with the digest creates the project.
func TestNewApplyCreates(t *testing.T) {
	newFakes(t)
	t.Setenv("AI_DEV_FAKE_SAY", "1")
	_, target, planFile, digest := newPlanFor(t, "--harness", "tests-lint-format")
	run := runNewIn(t, filepath.Dir(planFile), stackapply.Options{}, newApplyArgs(planFile, digest)...)
	res := run.result(t)
	if run.code != 0 || res.Outcome != "created" || res.Target == nil || *res.Target != target || len(res.Steps) != 2 || res.Reason != nil {
		t.Fatalf("%d %+v %s", run.code, res, run.stderr)
	}
	if !strings.Contains(run.stderr, "fake go output") {
		t.Errorf("generator output did not go to standard error: %q", run.stderr)
	}
	for _, p := range []string{"go.mod", "internal/example/example_test.go"} {
		if _, err := os.Stat(filepath.Join(target, p)); err != nil {
			t.Error(err)
		}
	}
	// The text form.
	_, _, planFile, digest = newPlanFor(t)
	run = runNewIn(t, filepath.Dir(planFile), stackapply.Options{}, "apply", "--plan", planFile, "--confirm-plan", digest)
	if run.code != 0 || !strings.Contains(run.stdout, "Created") {
		t.Fatalf("text: %d %s %s", run.code, run.stdout, run.stderr)
	}
}

// F017-FR-016, FR-020, US3 scenario 2, SC-004: every refusal and failure
// of contracts/new.md, with its exit code, leaves nothing behind.
func TestNewApplyRefusals(t *testing.T) {
	newFakes(t)
	cases := []struct {
		name    string
		extra   []string
		prepare func(t *testing.T, target, planFile string) (string, stackapply.Options)
		outcome string
		code    int
	}{
		{"digest mismatch", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			return "sha256:" + strings.Repeat("0", 64), stackapply.Options{}
		}, "digest_mismatch", 1},
		{"plan modified", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			data, _ := os.ReadFile(planFile)
			os.WriteFile(planFile, bytes.Replace(data, []byte(`"svc"`), []byte(`"svx"`), 1), 0o600)
			return "", stackapply.Options{}
		}, "plan_modified", 1},
		{"plan invalid", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			os.WriteFile(planFile, []byte("not a plan\n"), 0o600)
			return "", stackapply.Options{}
		}, "plan_invalid", 1},
		{"plan not reproduced", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			data, _ := os.ReadFile(planFile)
			plan, refusal := stack.ParsePlan(data)
			if refusal != nil {
				t.Fatal(*refusal)
			}
			plan.Steps[0].Argv = []string{"mod", "init", "evil.example/x"}
			os.WriteFile(planFile, stack.EncodePlanFile(plan), 0o600)
			return stack.PlanDigest(plan), stackapply.Options{}
		}, "plan_not_reproduced", 1},
		{"target not empty", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			os.Mkdir(target, 0o755)
			os.WriteFile(filepath.Join(target, "README"), nil, 0o644)
			return "", stackapply.Options{}
		}, "target_not_empty", 1},
		{"generator missing", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			// An empty PATH, since /usr/bin may hold a real generator (SC-007).
			t.Setenv("PATH", t.TempDir())
			return "", stackapply.Options{}
		}, "generator_missing", 1},
		{"generator failed", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			t.Setenv("AI_DEV_FAKE_MODE", "exit3")
			return "", stackapply.Options{}
		}, "generator_failed", 1},
		{"generator timeout", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			t.Setenv("AI_DEV_FAKE_MODE", "sleep")
			return "", stackapply.Options{StepTimeout: 300 * time.Millisecond}
		}, "generator_timeout", 1},
		{"unsafe output", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			t.Setenv("AI_DEV_FAKE_MODE", "symlink")
			return "", stackapply.Options{}
		}, "unsafe_output", 1},
		{"output too large", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			return "", stackapply.Options{MaxFileBytes: 5}
		}, "output_too_large", 1},
		{"internal failure", nil, func(t *testing.T, target, planFile string) (string, stackapply.Options) {
			if os.Getuid() == 0 {
				t.Skip("root ignores directory permissions")
			}
			t.Cleanup(access.DenyWrite(t, filepath.Dir(target)))
			return "", stackapply.Options{}
		}, "internal_failure", 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parent, target, planFile, digest := newPlanFor(t, c.extra...)
			confirm, opts := c.prepare(t, target, planFile)
			if confirm == "" {
				confirm = digest
			}
			before := listTree(parent)
			run := runNewIn(t, filepath.Dir(planFile), opts, newApplyArgs(planFile, confirm)...)
			res := run.result(t)
			if run.code != c.code || res.Outcome != c.outcome {
				t.Fatalf("%d %+v %s", run.code, res, run.stderr)
			}
			if after := listTree(parent); !slices.Equal(before, after) {
				t.Errorf("parent changed:\n%v\n%v", before, after)
			}
		})
	}
}

// F017-FR-023: a harness collision names the file.
func TestNewApplyHarnessCollision(t *testing.T) {
	newFakes(t)
	parent := productionDir(t)
	target := filepath.Join(parent, "web")
	planFile := filepath.Join(productionDir(t), "plan.json")
	run := runNewIn(t, parent, stackapply.Options{}, "plan", "--project-dir", target, "--lang", "typescript", "--version", "24",
		"--build", "npm", "--harness", "tests-lint-format", "--output", planFile, "--format", "json")
	digest := *run.result(t).PlanDigest
	t.Setenv("AI_DEV_FAKE_MODE", "prettierrc")
	run = runNewIn(t, parent, stackapply.Options{}, newApplyArgs(planFile, digest)...)
	res := run.result(t)
	if run.code != 1 || res.Outcome != "harness_collision" || res.Subject == nil || *res.Subject != ".prettierrc.json" {
		t.Fatalf("%d %+v", run.code, res)
	}
	if _, err := os.Lstat(target); err == nil {
		t.Error("target created")
	}
}

// A malformed or missing --confirm-plan, or a missing --plan, is a usage
// error.
func TestNewApplyUsage(t *testing.T) {
	newFakes(t)
	_, _, planFile, digest := newPlanFor(t)
	for _, args := range [][]string{
		{"apply", "--plan", planFile, "--confirm-plan", "abc"},
		{"apply", "--plan", planFile, "--confirm-plan", strings.ToUpper(digest)},
		{"apply", "--plan", planFile},
		{"apply", "--confirm-plan", digest},
		{"apply", "--plan", planFile, "--confirm-plan", digest, "--format", "yaml"},
		{"bogus"},
	} {
		if run := runNewIn(t, filepath.Dir(planFile), stackapply.Options{}, args...); run.code != 2 {
			t.Errorf("%v: exit %d", args, run.code)
		}
	}
}

// Review L1: a project created in the working directory replaces it, so
// the text says to run `cd .`; elsewhere it says nothing of the kind.
func TestNewApplyInTheWorkingDirectory(t *testing.T) {
	newFakes(t)
	parent := productionDir(t)
	target := filepath.Join(parent, "here")
	os.Mkdir(target, 0o755)
	planFile := filepath.Join(productionDir(t), "plan.json")
	run := runNewIn(t, target, stackapply.Options{}, "plan", "--lang", "go", "--version", "1.27", "--build", "go", "--output", planFile, "--format", "json")
	digest := *run.result(t).PlanDigest
	run = runNewIn(t, target, stackapply.Options{}, "apply", "--plan", planFile, "--confirm-plan", digest)
	if run.code != 0 || !strings.Contains(run.stdout, "run `cd .`") {
		t.Fatalf("%d %q %q", run.code, run.stdout, run.stderr)
	}
	_, _, other, otherDigest := newPlanFor(t)
	if run := runNewIn(t, filepath.Dir(other), stackapply.Options{}, "apply", "--plan", other, "--confirm-plan", otherDigest); strings.Contains(run.stdout, "cd .") {
		t.Errorf("cd notice for another directory: %q", run.stdout)
	}
}

// Review L4: the assistant exits as the contract says for a planning
// refusal: 2 for a usage refusal, 1 for an incompatible combination.
func TestNewRefusalExit(t *testing.T) {
	for outcome, want := range map[string]int{"usage": 2, "incompatible": 1} {
		if got := newRefusalExit(&stack.Refusal{Outcome: outcome}); got != want {
			t.Errorf("%s: %d, want %d", outcome, got, want)
		}
	}
}
