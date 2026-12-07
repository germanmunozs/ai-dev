package stack

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/germanmunozs/ai-dev/internal/advise"
)

func pathsOf(tree fstest.MapFS) []string {
	var paths []string
	for p := range tree {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	return paths
}

// F017-FR-012 and research R-07: the synthetic tree holds the stack's
// manifest, the other components' files, and nothing else.
func TestSyntheticTree(t *testing.T) {
	cases := []struct {
		ch         Choice
		components []string
		want       []string
	}{
		{goNone, []string{"agent-harness"}, []string{"go.mod"}},
		{javaMaven, []string{"agent-harness"}, []string{"pom.xml"}},
		{javaMaven, []string{"agent-harness", "tests-lint-format"}, []string{".gitignore", "config/checkstyle/checkstyle.xml", "pom.xml"}},
		{kotlinSpring, []string{"agent-harness"}, []string{"build.gradle.kts"}},
		{pythonNone, []string{"agent-harness", "tests-lint-format"}, []string{".gitignore", "pyproject.toml", "ruff.toml", "tests/test_example.py"}},
		{tsVanilla, Components, []string{".github/workflows/ci.yml", ".prettierrc.json", ".specify/memory/constitution.md", "Makefile", "package.json", "src/example.test.ts"}},
	}
	for _, c := range cases {
		r := request(c.ch)
		r.Components = c.components
		if slices.Contains(c.components, "speckit-constitution") {
			r.CreatedOn = createdOn
		}
		plan, refusal := BuildPlan(r)
		if refusal != nil {
			t.Fatal(*refusal)
		}
		var others []HarnessFile
		for _, f := range plan.Harness {
			if f.Component != "agent-harness" {
				others = append(others, f)
			}
		}
		tree := syntheticTree(plan.Choices, others)
		if got := pathsOf(tree); !slices.Equal(got, c.want) {
			t.Errorf("%+v %v: %v", c.ch, c.components, got)
		}
	}
}

func recommendationsOf(t *testing.T, plan Plan) []string {
	t.Helper()
	var ids []string
	for _, f := range plan.Harness {
		if f.Component == "agent-harness" {
			ids = append(ids, f.Path)
		}
	}
	return ids
}

// F017-FR-012, US2 scenario 3, owner decision 6: the agent harness is what
// 016's rules and templates give for the implied signals, as creates.
func TestAgentHarnessIs016(t *testing.T) {
	for _, ch := range representative {
		r := request(ch)
		r.Components, r.CreatedOn = Components, createdOn
		plan, refusal := BuildPlan(r)
		if refusal != nil {
			t.Fatal(*refusal)
		}
		var others []HarnessFile
		for _, f := range plan.Harness {
			if f.Component != "agent-harness" {
				others = append(others, f)
			}
		}
		tree := syntheticTree(plan.Choices, others)
		report := advise.Evaluate(tree, advise.Targets{Source: advise.SourceAgentOption, Agents: plan.Choices.Agents, Reasons: []advise.TargetReason{}}, nil, advise.Filters{})
		var selected []string
		for _, rec := range report.Recommendations {
			if rec.Selectable && rec.Status == advise.Missing {
				selected = append(selected, rec.ID)
			}
			if strings.HasPrefix(rec.ID, "hosting-mcp") || strings.HasPrefix(rec.ID, "commit-message-skill") {
				t.Errorf("%+v recommends %s", ch, rec.ID)
			}
			jvm := ch.Language == "java" || ch.Language == "kotlin"
			if jvm && rec.Selectable && (strings.HasPrefix(rec.ID, "format-on-edit") || strings.HasPrefix(rec.ID, "tests-skill")) {
				t.Errorf("%+v recommends %s", ch, rec.ID)
			}
		}
		want, refusal016 := advise.BuildPlan(report, selected, tree)
		if refusal016 != nil {
			t.Fatal(*refusal016)
		}
		var wantPaths []string
		for _, target := range want.Targets {
			if target.Operation != advise.OperationCreate {
				t.Errorf("%+v: %s is %s", ch, target.Path, target.Operation)
			}
			f, ok := harnessFile(plan, target.Path)
			if !ok || f.Content != target.Content || f.Component != "agent-harness" {
				t.Errorf("%+v: %s differs from 016", ch, target.Path)
			}
			wantPaths = append(wantPaths, target.Path)
		}
		if got := recommendationsOf(t, plan); !slices.Equal(got, wantPaths) {
			t.Errorf("%+v: agent files %v, want %v", ch, got, wantPaths)
		}
		if !slices.Contains(wantPaths, "CLAUDE.md") || !slices.Contains(wantPaths, "AGENTS.md") {
			t.Errorf("%+v: no instruction files: %v", ch, wantPaths)
		}
	}
}

// The review subagent comes only with the base constitution (its
// "cross-agent review"); Go gets format-on-edit and the tests skill.
func TestAgentHarnessSignals(t *testing.T) {
	has := func(plan Plan, path string) bool { _, ok := harnessFile(plan, path); return ok }
	with := harnessPlanAgents(t, goNone, "agent-harness", "speckit-constitution")
	without := harnessPlanAgents(t, goNone, "agent-harness")
	if !has(with, ".claude/agents/ai-dev-reviewer.md") || has(without, ".claude/agents/ai-dev-reviewer.md") {
		t.Error("review subagent not tied to the constitution")
	}
	if !has(without, ".claude/skills/ai-dev-run-tests/SKILL.md") || !strings.Contains(fileContent(without, ".claude/settings.json"), "go fmt ./...") {
		t.Error("Go has no tests skill or format hook")
	}
	java := harnessPlanAgents(t, javaGradle, "agent-harness")
	if has(java, ".claude/skills/ai-dev-run-tests/SKILL.md") || strings.Contains(fileContent(java, ".claude/settings.json"), "PostToolUse") {
		t.Error("JVM has a tests skill or a format hook")
	}
}

func harnessPlanAgents(t *testing.T, ch Choice, components ...string) Plan {
	t.Helper()
	return harnessPlan(t, ch, components...)
}

func fileContent(plan Plan, path string) string {
	f, _ := harnessFile(plan, path)
	return f.Content
}
