package stack

import (
	"testing"

	"github.com/germanmunozs/ai-dev/internal/testutil/templatecheck"
)

// SC-005, F017-FR-014: no harness file of any combination, agent harness
// included, relaxes an agent's approvals, permissions, trust or sandbox.
func TestHarnessNeverRelaxes(t *testing.T) {
	texts := map[string]string{}
	for _, ch := range Builtin().Combinations() {
		r := request(ch)
		r.Components = Components
		r.Agents = []string{"claude-code", "codex-cli", "factory-droid", "gemini-cli", "kiro-cli", "mistral-vibe", "opencode", "qwen-code"}
		r.CreatedOn = createdOn
		plan, refusal := BuildPlan(r)
		if refusal != nil {
			t.Fatalf("%+v: %+v", ch, *refusal)
		}
		for _, f := range plan.Harness {
			texts[ch.Language+"/"+ch.Framework+"/"+ch.Build+" "+f.Path] = f.Content
		}
	}
	if len(texts) < 100 {
		t.Fatalf("only %d texts", len(texts))
	}
	templatecheck.CheckNeverRelaxes(t, texts)
}

// T054 (F2): the Python stacks get the .gitignore `uv init --vcs git`
// writes (uv 0.12.19), Django also db.sqlite3; no other stack gets one.
func TestPythonGitignore(t *testing.T) {
	const uvGitignore = "# Python-generated files\n__pycache__/\n*.py[oc]\nbuild/\ndist/\nwheels/\n*.egg-info\n\n# Virtual environments\n.venv\n"
	for _, ch := range Builtin().Combinations() {
		r := request(ch)
		r.Components = []string{"tests-lint-format"}
		plan, refusal := BuildPlan(r)
		if refusal != nil {
			t.Fatalf("%+v: %+v", ch, *refusal)
		}
		want := ""
		switch {
		case ch.Framework == "django":
			want = uvGitignore + "db.sqlite3\n"
		case ch.Language == "python":
			want = uvGitignore
		}
		got := ""
		for _, f := range plan.Harness {
			if f.Path == ".gitignore" {
				got = f.Content
			}
		}
		if got != want {
			t.Errorf("%+v: .gitignore %q, want %q", ch, got, want)
		}
	}
}
