package advise

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/germanmunozs/ai-dev/internal/report"
)

func allAgents() Targets {
	return Targets{Source: SourceAgentOption, Agents: MatrixAgents()}
}

func ids(r Report) []string {
	var out []string
	for _, rec := range r.Recommendations {
		out = append(out, rec.ID)
	}
	return out
}

func rulesOf(r Report) map[string]bool {
	out := map[string]bool{}
	for _, rec := range r.Recommendations {
		out[rec.Rule] = true
	}
	return out
}

// Each rule fires on its signal and not without it (F016-FR-009, FR-010).
func TestRulesFireOnTheirSignals(t *testing.T) {
	empty := rulesOf(Evaluate(tree(map[string]string{}), builtin(), nil, Filters{}))
	if !empty["guard-authority-files"] || !empty["instructions-file"] {
		t.Fatalf("empty project rules %v", empty)
	}
	for _, rule := range []string{"review-subagent", "format-on-edit", "tests-skill", "commit-message-skill", "speckit-skills", "hosting-mcp"} {
		if empty[rule] {
			t.Errorf("%s fired in an empty project", rule)
		}
	}
	for rule, files := range map[string]map[string]string{
		"review-subagent":      {".specify/memory/constitution.md": "cross-agent review"},
		"format-on-edit":       {"go.mod": "module x"},
		"tests-skill":          {"Cargo.toml": ""},
		"commit-message-skill": {".git/": ""},
		"speckit-skills":       {".specify/": ""},
	} {
		if !rulesOf(Evaluate(tree(files), builtin(), nil, Filters{}))[rule] {
			t.Errorf("%s did not fire", rule)
		}
	}
	github := []Remote{{Name: "origin", URL: "https://github.com/x/y"}}
	if !rulesOf(Evaluate(tree(nil), builtin(), github, Filters{}))["hosting-mcp"] {
		t.Error("hosting-mcp did not fire")
	}
	other := []Remote{{Name: "origin", URL: "https://example.com/x"}}
	if rulesOf(Evaluate(tree(nil), builtin(), other, Filters{}))["hosting-mcp"] {
		t.Error("hosting-mcp fired for other")
	}
	// instructions-file stops once an instruction file exists.
	if rulesOf(Evaluate(tree(map[string]string{"AGENTS.md": "x", "CLAUDE.md": "x"}), builtin(), nil, Filters{}))["instructions-file"] {
		// Present recommendations are still reported; check the status.
		r := Evaluate(tree(map[string]string{"AGENTS.md": "x"}), builtin(), nil, Filters{})
		for _, rec := range r.Recommendations {
			if rec.Rule == "instructions-file" && rec.Status != Present {
				t.Errorf("%s with AGENTS.md: %s", rec.ID, rec.Status)
			}
		}
	}
}

func TestPresence(t *testing.T) {
	r := Evaluate(tree(map[string]string{
		"go.mod":                               "module x",
		".claude/settings.json":                `{"hooks":{"PostToolUse":[{"matcher":"Edit|Write","hooks":[{"type":"command","command":"gofmt -w ."}]}]}}`,
		".claude/agents/Code-Review.md":        "x",
		".specify/memory/constitution.md":      "cross-agent review",
		".specify/":                            "",
		".claude/skills/speckit-plan/SKILL.md": "---\nname: speckit-plan\n---\n",
		".mcp.json":                            `{"mcpServers":{"github":{"type":"http","url":"https://example.com"}}}`,
		"AGENTS.md":                            "x",
	}), builtin(), []Remote{{Name: "origin", URL: "https://github.com/x"}}, Filters{})
	for id, want := range map[string]string{
		"format-on-edit/claude-code":    Present,
		"format-on-edit/codex-cli":      Missing, // US1 scenario 2
		"review-subagent/claude-code":   Present,
		"speckit-skills/claude-code":    Present,
		"speckit-skills/codex-cli":      Missing,
		"hosting-mcp/claude-code":       Present,
		"instructions-file/claude-code": Present,
		"instructions-file/codex-cli":   Present,
	} {
		rec, ok := findRec(r, id)
		if !ok || rec.Status != want {
			t.Errorf("%s: %+v", id, rec)
		}
	}
}

// Shared paths make a rule present for every agent that reads them.
func TestPresenceThroughSharedPaths(t *testing.T) {
	r := Evaluate(tree(map[string]string{
		".git/": "",
		".agents/skills/ai-dev-commit-message/SKILL.md": "---\nname: ai-dev-commit-message\n---\n",
	}), allAgents(), nil, Filters{})
	for _, agent := range []string{"codex-cli", "factory-droid", "gemini-cli", "mistral-vibe", "opencode", "qwen-code"} {
		if rec, _ := findRec(r, "commit-message-skill/"+agent); rec.Status != Present {
			t.Errorf("%s: %s", agent, rec.Status)
		}
	}
	if rec, _ := findRec(r, "commit-message-skill/claude-code"); rec.Status != Missing {
		t.Errorf("claude-code does not read .agents/skills: %s", rec.Status)
	}
}

func TestStatusUnknown(t *testing.T) {
	r := Evaluate(tree(map[string]string{
		"go.mod":             "module x",
		".codex/hooks.json":  "{bad",
		".codex/config.toml": "",
	}), allAgents(), []Remote{{Name: "origin", URL: "https://github.com/x"}}, Filters{})
	for id, reason := range map[string]string{
		"format-on-edit/codex-cli":        "invalid_json",
		"guard-authority-files/codex-cli": "invalid_json",
		"hosting-mcp/codex-cli":           "format_unsupported",
		"format-on-edit/kiro-cli":         "no_verified_template",
		"guard-authority-files/kiro-cli":  "no_verified_template",
		"review-subagent/kiro-cli":        "",
	} {
		rec, ok := findRec(r, id)
		if reason == "" {
			if ok {
				t.Errorf("%s offered without its signal", id)
			}
			continue
		}
		if !ok || rec.Status != Unknown || rec.Reason == nil || *rec.Reason != reason || rec.Selectable {
			t.Errorf("%s: %+v", id, rec)
		}
	}
}

func TestHostingRule(t *testing.T) {
	github := Evaluate(tree(nil), allAgents(), []Remote{{Name: "origin", URL: "git@github.com:x/y"}}, Filters{})
	create := []string{"claude-code", "codex-cli", "factory-droid", "kiro-cli", "opencode"}
	for _, agent := range MatrixAgents() {
		rec, ok := findRec(github, "hosting-mcp/"+agent)
		if agent == "mistral-vibe" {
			if ok {
				t.Error("mistral-vibe mcp-server is unverified")
			}
			continue
		}
		wantCreate := slices.Contains(create, agent)
		if !ok || (rec.Action == "create") != wantCreate || rec.Selectable != wantCreate {
			t.Errorf("%s: %+v", agent, rec)
		}
		if !slices.Contains(rec.Warnings, "third_party_server") || !slices.Contains(rec.Warnings, "runs_with_your_permissions") {
			t.Errorf("%s warnings %v", agent, rec.Warnings)
		}
	}
	for _, url := range []string{"https://gitlab.com/x", "https://bitbucket.org/x"} {
		r := Evaluate(tree(nil), allAgents(), []Remote{{Name: "origin", URL: url}}, Filters{})
		for _, rec := range r.Recommendations {
			if rec.Rule == "hosting-mcp" && (rec.Action != "adopt" || rec.Selectable) {
				t.Errorf("%s %s: %+v", url, rec.ID, rec)
			}
		}
	}
}

func TestSelectable(t *testing.T) {
	r := Evaluate(tree(map[string]string{"go.mod": "", ".specify/": "", ".git/": ""}), allAgents(), nil, Filters{})
	for _, rec := range r.Recommendations {
		want := rec.Status == Missing && rec.Action == "create"
		if rec.Rule == "speckit-skills" && rec.Selectable {
			t.Errorf("%s adopt is selectable", rec.ID)
		}
		if rec.Selectable != want {
			t.Errorf("%s: selectable %v, status %s, action %s", rec.ID, rec.Selectable, rec.Status, rec.Action)
		}
	}
}

// SC-003: over every combination of signals, no recommendation targets a
// kind the matrix does not support for that agent.
func TestNoUnsupportedRecommendation(t *testing.T) {
	signalFiles := []map[string]string{
		{"go.mod": ""}, {"Cargo.toml": ""}, {"package.json": ""}, {"ruff.toml": ""}, {".prettierrc": ""},
		{".specify/": ""}, {".specify/memory/constitution.md": "cross-agent review"}, {".git/": ""},
	}
	remotes := [][]Remote{nil, {{Name: "o", URL: "https://github.com/x"}}, {{Name: "o", URL: "https://gitlab.com/x"}}}
	for mask := 0; mask < 1<<len(signalFiles); mask++ {
		files := map[string]string{}
		for i, f := range signalFiles {
			if mask&(1<<i) != 0 {
				for k, v := range f {
					files[k] = v
				}
			}
		}
		for _, rem := range remotes {
			r := Evaluate(tree(files), allAgents(), rem, Filters{})
			for _, rec := range r.Recommendations {
				if e, _ := entry(rec.Agent, rec.Kind); e.Status != Supported {
					t.Fatalf("mask %b: %s for %s/%s", mask, rec.ID, rec.Agent, rec.Kind)
				}
			}
			if mask == 0 && rem == nil {
				want := []NotOffered{{"mistral-vibe", MCPServer, Unverified}, {"opencode", Hook, Unsupported}}
				if !slices.Equal(r.NotOffered, want) {
					t.Fatalf("not offered %v", r.NotOffered)
				}
			}
		}
	}
}

func TestOrderFiltersAndInvalidTargets(t *testing.T) {
	files := map[string]string{"go.mod": "", ".git/": "", ".specify/memory/constitution.md": "cross-agent review"}
	r := Evaluate(tree(files), builtin(), nil, Filters{})
	order := map[string]int{"high": 0, "medium": 1, "low": 2}
	sorted := slices.IsSortedFunc(r.Recommendations, func(a, b Recommendation) int {
		if c := order[a.Priority] - order[b.Priority]; c != 0 {
			return c
		}
		if c := kindIndex(a.Kind) - kindIndex(b.Kind); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	if !sorted {
		t.Fatalf("order %v", ids(r))
	}
	hook := Hook
	for _, rec := range Evaluate(tree(files), builtin(), nil, Filters{Kind: &hook}).Recommendations {
		if rec.Kind != Hook {
			t.Fatalf("kind filter leaked %s", rec.ID)
		}
	}
	agent := "codex-cli"
	for _, rec := range Evaluate(tree(files), Targets{Source: SourceAgentOption, Agents: []string{agent}}, nil, Filters{Agent: &agent}).Recommendations {
		if rec.Agent != agent {
			t.Fatalf("agent filter leaked %s", rec.ID)
		}
	}
	invalid := Evaluate(tree(files), Targets{Source: SourceConfigurationInvalid, Reasons: []TargetReason{{Code: "no_agents"}}}, nil, Filters{})
	if invalid.Outcome != "configuration_invalid" || len(invalid.Recommendations) != 0 || len(invalid.Targets.Reasons) != 1 {
		t.Fatalf("invalid %+v", invalid)
	}
}

// The spec's edge case: one extension from two rules appears once, with
// both evidences. The eight rules have no such pair (R-03), so a rule table
// that exists only in this test proves the merge.
func TestEvidenceMerge(t *testing.T) {
	recs := mergeRecommendations([]Recommendation{
		{ID: "x/claude-code", Rule: "x", Evidence: []Signal{{ID: "manifest.go", File: "go.mod"}}},
		{ID: "x/claude-code", Rule: "x", Evidence: []Signal{{ID: "manifest.rust", File: "Cargo.toml"}, {ID: "manifest.go", File: "go.mod"}}},
	})
	if len(recs) != 1 || len(recs[0].Evidence) != 2 || recs[0].Evidence[0].ID != "manifest.go" {
		t.Fatalf("%+v", recs)
	}
}

// SC-005: two evaluations of every fixture encode to identical bytes.
func TestDeterminism(t *testing.T) {
	fixtures := []fstest.MapFS{
		tree(nil),
		tree(map[string]string{"go.mod": "", ".git/": "", ".specify/memory/constitution.md": "cross-agent review", ".claude/settings.json": `{"hooks":{}}`}),
		tree(map[string]string{"package.json": "{}", ".prettierrc": "", "opencode.json": `{"mcp":{}}`, ".qwen/agents/r.md": "---\napprovalMode: yolo\n---\n"}),
	}
	remotes := []Remote{{Name: "upstream", URL: "https://gitlab.com/x"}, {Name: "origin", URL: "https://github.com/x"}}
	for i, fixture := range fixtures {
		a := EncodeReportJSON(Evaluate(fixture, allAgents(), remotes, Filters{}))
		b := EncodeReportJSON(Evaluate(fixture, allAgents(), slices.Clone(remotes), Filters{}))
		if !bytes.Equal(a, b) {
			t.Fatalf("fixture %d differs", i)
		}
		if bytes.Contains(a, []byte(`"time"`)) || bytes.Count(a, []byte("\n")) != 1 {
			t.Fatalf("fixture %d: time field or not one line", i)
		}
		var doc map[string]any
		if err := json.Unmarshal(a, &doc); err != nil || doc["schema_version"] != ReportSchema {
			t.Fatalf("fixture %d: %v", i, err)
		}
	}
}

func TestReportText(t *testing.T) {
	r := Evaluate(tree(map[string]string{"go.mod": ""}), allAgents(), nil, Filters{})
	text := string(RenderReportText(r, report.ShellInertQuote))
	for _, want := range []string{
		"Recommendations (targets: claude-code codex-cli factory-droid gemini-cli kiro-cli mistral-vibe opencode qwen-code, from --agent)\n",
		"[high] guard-authority-files/claude-code  hook  create  missing\n",
		"  evidence: none (applies to every project)\n",
		"  note: guards the agent's file-editing tools only; not shell commands\n",
		"  note: takes effect after the agent trusts this project\n",
		"  status: unknown (no_verified_template)\n",
		"Not offered:\n  mistral-vibe: mcp-server (unverified)\n  opencode: hook (unsupported)\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q", want)
		}
	}
	if got := string(RenderReportText(Evaluate(tree(nil), Targets{Source: SourceAgentOption, Agents: []string{}}, nil, Filters{}), identity)); !strings.Contains(got, "No recommendations.") {
		t.Errorf("empty report %q", got)
	}
}

// Every value from the project is quoted in text (F016-FR-007, R-11).
func TestReportTextQuotesProjectValues(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "quote-vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct{ Name, Input, Want string }
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatal(err)
	}
	for _, v := range vectors {
		if v.Input == "" || strings.ContainsAny(v.Input, "/\x00") || v.Input == "." || v.Input == ".." {
			continue
		}
		path := ".claude/agents/" + v.Input + ".md"
		r := Evaluate(tree(map[string]string{path: "->x"}), builtin(), nil, Filters{})
		text := string(RenderReportText(r, report.ShellInertQuote))
		if !strings.Contains(text, report.ShellInertQuote(path)) {
			t.Errorf("%s: path not quoted in %q", v.Name, text)
		}
		for _, c := range v.Input {
			if c < 0x20 && c != '\n' && strings.ContainsRune(text, c) {
				t.Errorf("%s: raw control %q in text", v.Name, c)
			}
		}
	}
}

func TestRulesVersion(t *testing.T) {
	if RulesVersion != "advise-rules/1" {
		t.Fatal(RulesVersion)
	}
	if got := fmt.Sprint(len(rules)); got != "8" {
		t.Fatalf("%s rules", got)
	}
}

// The text lists each unreadable file once and counts the files it could
// not inspect; the JSON keeps every item.
func TestReportTextInventoryProblems(t *testing.T) {
	r := Evaluate(tree(map[string]string{
		".agents/skills/a/SKILL.md": "---\nmetadata:\n  x: y\n---\n",
		".agents/skills/b/SKILL.md": "---\nmetadata:\n  x: y\n---\n",
		".mcp.json":                 "->elsewhere",
	}), allAgents(), nil, Filters{})
	text := string(RenderReportText(r, identity))
	for _, want := range []string{
		"Unreadable (not followed, not changed):\n  .mcp.json: symlink (claude-code)\n",
		"Not inspected for unsafe settings: 2 files (frontmatter_unparsed); --format json lists them\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
	unknown := 0
	for _, item := range r.Inventory {
		if item.Status == StatusUnknown {
			unknown++
		}
	}
	if unknown < 2*6 {
		t.Fatalf("JSON inventory has %d unknown items, want one per agent and file", unknown)
	}
}
