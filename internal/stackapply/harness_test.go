//go:build darwin || linux || windows

package stackapply

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/stack"
)

func harnessPlanFor(t *testing.T, target string, ch stack.Choice, components ...string) stack.Plan {
	t.Helper()
	r := stack.Request{Target: target, Choice: ch, Components: components}
	if ch.Language == "go" {
		r.Metadata = map[string]string{"module": "example.com/shop"}
	}
	if slices.Contains(components, "speckit-constitution") {
		r.CreatedOn = "2026-12-01"
	}
	plan, refusal := stack.BuildPlan(r)
	if refusal != nil {
		t.Fatal(*refusal)
	}
	return plan
}

// F017-FR-013, FR-023, the Phase 4 decision: every harness file reaches
// the target with its content; Spec Kit ran in its own folder, which held
// the base constitution, and the constitution is unchanged.
func TestApplyWritesTheHarness(t *testing.T) {
	_, target, log := setup(t)
	plan := harnessPlanFor(t, target, goStack, stack.Components...)
	result := apply(t, plan, Options{})
	if result.Outcome != "created" {
		t.Fatalf("%+v", result)
	}
	for _, f := range plan.Harness {
		data, err := os.ReadFile(filepath.Join(target, f.Path))
		if err != nil || string(data) != f.Content {
			t.Errorf("%s: %v %q", f.Path, err, data)
		}
		info, _ := os.Stat(filepath.Join(target, f.Path))
		if info.Mode().Perm() != 0o644 && runtime.GOOS != "windows" {
			t.Errorf("%s mode %v", f.Path, info.Mode())
		}
	}
	// Spec Kit's own files were moved in.
	for _, p := range []string{".specify/templates/spec-template.md", ".specify/integrations/codex", "go.mod"} {
		if _, err := os.Stat(filepath.Join(target, p)); err != nil {
			t.Error(err)
		}
	}
	calls, _ := os.ReadFile(log)
	var specify []string
	for _, line := range strings.Split(string(calls), "\n") {
		if strings.HasPrefix(line, "specify ") {
			specify = append(specify, line)
		}
	}
	want := []string{
		"specify [init] [--here] [--force] [--non-interactive] [--integration] [claude] [--script] [sh] [--ignore-agent-tools]",
		"specify [integration] [install] [codex] [--script] [sh]",
	}
	if !slices.Equal(specify, want) {
		t.Errorf("specify calls %q", specify)
	}
	if !strings.Contains(string(calls), "/.speckit NO_COLOR=1") {
		t.Errorf("specify did not run in its own folder:\n%s", calls)
	}
}

// The manifest edits run after the generators, in the project.
func TestApplyRunsManifestEdits(t *testing.T) {
	_, target, log := setup(t)
	plan := harnessPlanFor(t, target, choice("python", "3.15", "none", "", "uv"), "tests-lint-format")
	if result := apply(t, plan, Options{}); result.Outcome != "created" {
		t.Fatalf("%+v", result)
	}
	calls, _ := os.ReadFile(log)
	if !strings.Contains(string(calls), "uv [add] [--dev] [--frozen] [pytest==9.2.0] [ruff==0.17.6]\n") ||
		strings.Index(string(calls), "uv [init]") > strings.Index(string(calls), "uv [add]") {
		t.Errorf("calls:\n%s", calls)
	}
	data, _ := os.ReadFile(filepath.Join(target, "pyproject.toml"))
	if !strings.Contains(string(data), "# added: add --dev --frozen pytest==9.2.0 ruff==0.17.6") {
		t.Errorf("pyproject:\n%s", data)
	}
}

// F017-FR-023, SC-004: a collision between a harness file, Spec Kit's
// output and a generated file refuses the apply, naming the file, and
// leaves the parent unchanged.
func TestApplyHarnessCollisions(t *testing.T) {
	cases := []struct {
		name       string
		choice     stack.Choice
		components []string
		mode, on   string
		outcome    string
		subject    string
	}{
		{"generator writes a harness file", choice("typescript", "24", "none", "", "npm"), []string{"tests-lint-format"}, "prettierrc", "npm", "harness_collision", ".prettierrc.json"},
		{"Spec Kit replaces the constitution", goStack, []string{"speckit-constitution"}, "constitution", "specify", "harness_collision", ".specify/memory/constitution.md"},
		{"generator writes a Spec Kit file", goStack, []string{"speckit-constitution"}, "speckitfile", "go", "harness_collision", ".specify/templates/spec-template.md"},
		{"Spec Kit writes a link", goStack, []string{"speckit-constitution"}, "symlink", "specify", "unsafe_output", "link"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parent, target, _ := setup(t)
			plan := harnessPlanFor(t, target, c.choice, c.components...)
			t.Setenv("AI_DEV_FAKE_MODE", c.mode)
			t.Setenv("AI_DEV_FAKE_MODE_ON", c.on)
			before := tree(t, parent)
			result := apply(t, plan, Options{})
			if result.Outcome != c.outcome || result.Subject != c.subject {
				t.Fatalf("%+v, want %s %s", result, c.outcome, c.subject)
			}
			if after := tree(t, parent); !slices.Equal(before, after) {
				t.Errorf("parent changed:\n%v\n%v", before, after)
			}
		})
	}
}

// Review M4: a Node project's package is named after the chosen name.
func TestApplyNamesTheNodePackage(t *testing.T) {
	_, target, _ := setup(t)
	r := stack.Request{Target: target, Choice: choice("typescript", "24", "react", "9.4.0", "npm"), Metadata: map[string]string{"name": "storefront"}}
	plan, refusal := stack.BuildPlan(r)
	if refusal != nil {
		t.Fatal(*refusal)
	}
	if result := apply(t, plan, Options{}); result.Outcome != "created" {
		t.Fatalf("%+v", result)
	}
	data, _ := os.ReadFile(filepath.Join(target, "package.json"))
	if !strings.Contains(string(data), `"name":"storefront"`) {
		t.Errorf("package.json: %s", data)
	}
}
