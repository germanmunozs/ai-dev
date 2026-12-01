package app

import (
	"bytes"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/stack"
)

func renderedPlan(t *testing.T, r stack.Request) string {
	t.Helper()
	plan, refusal := stack.BuildPlan(r)
	if refusal != nil {
		t.Fatal(*refusal)
	}
	var out bytes.Buffer
	writeNewPlan(&out, plan)
	return out.String()
}

// Review M3, F017-FR-022: each automatic acceptance is shown for what it
// is, and Spec Kit's step says where it runs.
func TestNewPlanTextNamesEachAcceptance(t *testing.T) {
	text := renderedPlan(t, stack.Request{Target: "/work/svc", Choice: stack.Choice{Language: "go", LanguageVersion: "1.27", Framework: "none", Build: "go"},
		Components: []string{"speckit-constitution"}, CreatedOn: "2026-12-01"})
	init := text[strings.Index(text, `"specify" "init"`):]
	init = init[:strings.Index(init, `"specify" "integration"`)]
	for _, want := range []string{
		"runs in Spec Kit's own staging folder, which holds only the base constitution",
		"warning: accepts Spec Kit's not-empty confirmation automatically",
	} {
		if !strings.Contains(init, want) {
			t.Errorf("the specify step lacks %q:\n%s", want, init)
		}
	}
	if strings.Contains(text, "package manager") || strings.Contains(init, "project directory") {
		t.Errorf("the plan misdescribes Spec Kit's step:\n%s", text)
	}
	vite := renderedPlan(t, stack.Request{Target: "/work/web", Choice: stack.Choice{Language: "typescript", LanguageVersion: "24", Framework: "none", Build: "npm"}})
	if !strings.Contains(vite, "warning: accepts npm's download prompt for the pinned generator automatically") || strings.Contains(vite, "Spec Kit") {
		t.Errorf("the npm step:\n%s", vite)
	}
}

// Review L5: harness files are shown literally, with only control,
// format and line-separator characters escaped.
func TestNewPlanTextShowsContentLiterally(t *testing.T) {
	text := renderedPlan(t, stack.Request{Target: "/work/svc", Choice: stack.Choice{Language: "go", LanguageVersion: "1.27", Framework: "none", Build: "go"},
		Components: []string{"agent-harness", "ci-commands"}})
	for _, want := range []string{"    | {\n", `    |   "hooks": {`, "    | \tgo build ./...\n", `[[:space:]]*:`} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(text, `\"hooks\"`) {
		t.Error("content is escaped as a Go string")
	}
	for in, want := range map[string]string{
		"plain $HOME `x` \"q\"": "plain $HOME `x` \"q\"",
		"a\x1b[31mb":            `a\x1b[31mb`,
		"bidi\u202eevil":        `bidi\u202eevil`,
		"tab\there":             "tab\there",
		"cr\rline":              `cr\rline`,
		"del\x7f":               `del\x7f`,
	} {
		if got := literalLine(in); got != want {
			t.Errorf("literalLine(%q) = %q, want %q", in, got, want)
		}
	}
}
