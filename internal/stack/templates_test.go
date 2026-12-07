package stack

import (
	"strings"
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
// writes (uv 0.12.19), Django also db.sqlite3. T057: Java with Maven and no
// framework gets Maven's build output, since the quickstart archetype writes
// no .gitignore; `gradle init` and `spring init` write their own, so no
// other stack gets one.
func TestHarnessGitignore(t *testing.T) {
	const uvGitignore = "# Python-generated files\n__pycache__/\n*.py[oc]\nbuild/\ndist/\nwheels/\n*.egg-info\n\n# Virtual environments\n.venv\n"
	const mavenGitignore = "# Maven build output\ntarget/\n"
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
		case ch.Language == "java" && ch.Build == "maven" && ch.Framework == "none":
			want = mavenGitignore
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

// T058 (F3): gradle init makes a multi-project build with the code in
// :app, so the init script must configure every project that applies the
// plugin, not only the root, and find Checkstyle's configuration from the
// root directory.
func TestGradleInitScriptConfiguresEveryProject(t *testing.T) {
	for _, ch := range Builtin().Combinations() {
		if ch.Build != "gradle" {
			continue
		}
		r := request(ch)
		r.Components = []string{"tests-lint-format"}
		plan, refusal := BuildPlan(r)
		if refusal != nil {
			t.Fatalf("%+v: %+v", ch, *refusal)
		}
		script := ""
		for _, f := range plan.Harness {
			if f.Path == "gradle/ai-dev-quality.init.gradle" {
				script = f.Content
			}
		}
		if !strings.Contains(script, "\nallprojects {\n") || strings.Contains(script, "rootProject {") {
			t.Errorf("%+v: the init script does not configure every project:\n%s", ch, script)
		}
		if ch.Language == "java" && (!strings.Contains(script, "rootProject.file('config/checkstyle/checkstyle.xml')") ||
			strings.Contains(script, "= file('config/")) {
			t.Errorf("%+v: Checkstyle's configuration is not found from the root:\n%s", ch, script)
		}
	}
}
