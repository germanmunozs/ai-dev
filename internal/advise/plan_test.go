package advise

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func agentTargets(agents ...string) Targets {
	return Targets{Source: SourceAgentOption, Agents: agents}
}

func sha(s string) string { return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(s))) }

// project is a fixture where every selectable rule fires for every agent.
func project(extra map[string]string) fstest.MapFS {
	files := map[string]string{
		"go.mod":                          "module x\n",
		".specify/memory/constitution.md": "Every feature gets a cross-agent review.\n",
		".git/":                           "",
	}
	for k, v := range extra {
		files[k] = v
	}
	return tree(files)
}

var githubRemote = []Remote{{Name: "origin", URL: "https://github.com/x/y.git"}}

func planFor(t *testing.T, root fstest.MapFS, agents []string, selected ...string) (Plan, *Refusal) {
	t.Helper()
	plan, refusal := BuildPlan(Evaluate(root, agentTargets(agents...), githubRemote, Filters{}), selected, root)
	if refusal == nil {
		plan.Project = testProject // as advise plan sets it
	}
	return plan, refusal
}

const testProject = "/project"

func mustPlan(t *testing.T, root fstest.MapFS, agents []string, selected ...string) Plan {
	t.Helper()
	plan, refusal := planFor(t, root, agents, selected...)
	if refusal != nil {
		t.Fatalf("%v: %+v", selected, *refusal)
	}
	return plan
}

func targetPaths(p Plan) []string {
	var out []string
	for _, target := range p.Targets {
		out = append(out, target.Path)
	}
	return out
}

func targetAt(t *testing.T, p Plan, path string) Target {
	t.Helper()
	for _, target := range p.Targets {
		if target.Path == path {
			return target
		}
	}
	t.Fatalf("no target %s in %v", path, targetPaths(p))
	return Target{}
}

// craft is a report with recommendations that exist only in the test, each
// selectable with the given parts (the test-only rule table of T028).
func craft(recs map[string][]Part) Report {
	r := Report{RulesVersion: RulesVersion}
	for id, parts := range recs {
		rule, agent, _ := strings.Cut(id, "/")
		r.Recommendations = append(r.Recommendations, Recommendation{
			ID: id, Rule: rule, Agent: agent, Kind: Skill, Action: "create", Status: Missing, Selectable: true,
			Warnings: []string{}, Evidence: []Signal{}, parts: parts,
		})
	}
	return r
}

// F016-FR-018, FR-019: one id of each selectable rule plans its files.
func TestBuildPlanEachRule(t *testing.T) {
	root := project(nil)
	report := Evaluate(root, agentTargets(MatrixAgents()...), githubRemote, Filters{})
	planned := 0
	for _, rec := range report.Recommendations {
		if !rec.Selectable {
			continue
		}
		planned++
		plan, refusal := BuildPlan(report, []string{rec.ID}, root)
		if refusal != nil {
			t.Errorf("%s: %+v", rec.ID, *refusal)
			continue
		}
		if plan.RulesVersion != RulesVersion || !slices.Equal(plan.Selected, []string{rec.ID}) || len(plan.Targets) == 0 {
			t.Errorf("%s: %+v", rec.ID, plan)
		}
		if !slices.IsSorted(targetPaths(plan)) {
			t.Errorf("%s: targets not sorted %v", rec.ID, targetPaths(plan))
		}
		for _, target := range plan.Targets {
			if target.Operation != "create" || target.Observed != "absent" || target.ContentDigest != sha(target.Content) ||
				!slices.Equal(target.IDs, []string{rec.ID}) || target.Executes == nil || target.EnvRefs == nil || target.Warnings == nil {
				t.Errorf("%s: target %+v", rec.ID, target)
			}
		}
	}
	if planned < 30 {
		t.Fatalf("only %d selectable recommendations planned", planned)
	}
}

func TestBuildPlanSelectionRefusals(t *testing.T) {
	root := project(map[string]string{"AGENTS.md": "x\n"})
	for name, c := range map[string]struct {
		selected []string
		reason   string
		subject  string
	}{
		"empty":       {nil, "no_selection", ""},
		"duplicate":   {[]string{"guard-authority-files/claude-code", "guard-authority-files/claude-code"}, "duplicate_id", "guard-authority-files/claude-code"},
		"unknown":     {[]string{"no-such-rule/claude-code"}, "unknown_id", "no-such-rule/claude-code"},
		"not target":  {[]string{"review-subagent/opencode"}, "unknown_id", "review-subagent/opencode"},
		"present":     {[]string{"instructions-file/codex-cli"}, "not_selectable", "instructions-file/codex-cli"},
		"adopt":       {[]string{"speckit-skills/claude-code"}, "not_selectable", "speckit-skills/claude-code"},
		"no template": {[]string{"review-subagent/kiro-cli"}, "not_selectable", "review-subagent/kiro-cli"},
	} {
		agents := []string{"claude-code", "codex-cli", "kiro-cli"}
		_, refusal := planFor(t, root, agents, c.selected...)
		if refusal == nil || refusal.Outcome != "selection_refused" || refusal.Reason != c.reason || refusal.Subject != c.subject {
			t.Errorf("%s: %+v", name, refusal)
		}
	}
}

// F016-FR-023, owner decision 7: additions keep every existing member in
// order and meaning, append at the end, and re-indent with two spaces.
func TestBuildPlanAddsToExistingJSON(t *testing.T) {
	existing := `{"model":"x","hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo <hi> & bye"}]}]},"z":[1,2.50,{"a":null}]}`
	root := project(map[string]string{".claude/settings.json": existing})
	plan := mustPlan(t, root, []string{"claude-code"}, "guard-authority-files/claude-code")
	target := targetAt(t, plan, ".claude/settings.json")
	if target.Operation != "add" || target.Observed != sha(existing) || target.ContentDigest != sha(target.Content) {
		t.Fatalf("target %+v", target)
	}
	if !strings.HasPrefix(target.Content, "{\n  \"model\": \"x\",\n  \"hooks\": {\n    \"PreToolUse\": [") || !strings.HasSuffix(target.Content, "}\n") {
		t.Fatalf("not two-space indented:\n%s", target.Content)
	}
	if !strings.Contains(target.Content, "echo <hi> & bye") || !strings.Contains(target.Content, "2.50") {
		t.Fatalf("existing values changed:\n%s", target.Content)
	}
	doc, err := decodeStrict([]byte(target.Content))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(doc.keys, []string{"model", "hooks", "z"}) {
		t.Fatalf("member order %v", doc.keys)
	}
	pre := doc.member("hooks").member("PreToolUse")
	if len(pre.items) != 2 || !pre.items[0].member("matcher").isString("Bash") || !pre.items[1].member("matcher").isString("Edit|Write") {
		t.Fatalf("PreToolUse %s", target.Content)
	}
	var before, after map[string]any
	json.Unmarshal([]byte(existing), &before)
	json.Unmarshal([]byte(target.Content), &after)
	firstBefore := before["hooks"].(map[string]any)["PreToolUse"].([]any)[0]
	firstAfter := after["hooks"].(map[string]any)["PreToolUse"].([]any)[0]
	if fmt.Sprint(firstBefore) != fmt.Sprint(firstAfter) || fmt.Sprint(before["z"]) != fmt.Sprint(after["z"]) {
		t.Fatal("an existing member changed meaning")
	}

	// A file with no hooks gains the member at the end.
	root = project(map[string]string{".claude/settings.json": `{"model":"x"}`})
	plan = mustPlan(t, root, []string{"claude-code"}, "guard-authority-files/claude-code")
	doc, _ = decodeStrict([]byte(targetAt(t, plan, ".claude/settings.json").Content))
	if !slices.Equal(doc.keys, []string{"model", "hooks"}) {
		t.Fatalf("keys %v", doc.keys)
	}

	// An MCP entry is appended after the existing servers.
	root = project(map[string]string{".mcp.json": `{"mcpServers":{"other":{"command":"x"}}}`})
	plan = mustPlan(t, root, []string{"claude-code"}, "hosting-mcp/claude-code")
	doc, _ = decodeStrict([]byte(targetAt(t, plan, ".mcp.json").Content))
	if servers := doc.member("mcpServers"); !slices.Equal(servers.keys, []string{"other", "github"}) {
		t.Fatalf("servers %v", servers.keys)
	}
}

func TestBuildPlanRefusesAdditions(t *testing.T) {
	add := func(path string, member string) []Part {
		return []Part{{Path: path, Adds: []JSONAdd{{Container: []string{"mcpServers"}, Member: member, Value: `{"url":"u"}`}}}}
	}
	for name, c := range map[string]struct {
		files  map[string]string
		parts  []Part
		reason string
	}{
		"named member exists":   {map[string]string{"a.json": `{"mcpServers":{"github":{}}}`}, add("a.json", "github"), "entry_exists"},
		"case variant exists":   {map[string]string{"a.json": `{"mcpServers":{"GitHub":{}}}`}, add("a.json", "github"), "entry_exists"},
		"container not object":  {map[string]string{"a.json": `{"mcpServers":[]}`}, add("a.json", "github"), "format_unsupported"},
		"top level not object":  {map[string]string{"a.json": `[]`}, add("a.json", "github"), "format_unsupported"},
		"invalid JSON":          {map[string]string{"a.json": `{"a":`}, add("a.json", "github"), "format_unsupported"},
		"duplicate member":      {map[string]string{"a.json": `{"a":1,"a":2}`}, add("a.json", "github"), "format_unsupported"},
		"JSONC":                 {map[string]string{"opencode.json": "{// c\n}"}, add("opencode.json", "github"), "format_unsupported"},
		"JSONC even when plain": {map[string]string{"opencode.json": `{}`}, add("opencode.json", "github"), "format_unsupported"},
		"TOML create":           {map[string]string{".codex/config.toml": "x = 1\n"}, []Part{{Path: ".codex/config.toml", Create: "[a]\n"}}, "format_unsupported"},
		"TOML append":           {map[string]string{".vibe/hooks.toml": "\n"}, []Part{{Path: ".vibe/hooks.toml", TOMLAppend: "[[hooks]]\n"}}, "format_unsupported"},
		"Markdown exists":       {map[string]string{"X.md": "x"}, []Part{{Path: "X.md", Create: "y"}}, "entry_exists"},
		"symbolic link":         {map[string]string{"a.json": "->b.json", "b.json": "{}"}, add("a.json", "github"), "symlink"},
		"directory":             {map[string]string{"a.json/": ""}, add("a.json", "github"), "not_regular"},
	} {
		root := tree(c.files)
		_, refusal := BuildPlan(craft(map[string][]Part{"r/claude-code": c.parts}), []string{"r/claude-code"}, root)
		if refusal == nil || refusal.Outcome != "selection_refused" || refusal.Reason != c.reason || refusal.Subject != "r/claude-code" {
			t.Errorf("%s: %+v", name, refusal)
		}
	}
	// An array element never collides.
	root := tree(map[string]string{"a.json": `{"hooks":{"PreToolUse":[{"x":1}]}}`})
	parts := []Part{{Path: "a.json", Adds: []JSONAdd{{Container: []string{"hooks", "PreToolUse"}, Value: `{"x":1}`}}}}
	plan, refusal := BuildPlan(craft(map[string][]Part{"r/claude-code": parts}), []string{"r/claude-code"}, root)
	if refusal != nil || !strings.Contains(plan.Targets[0].Content, "\"PreToolUse\": [\n      {\n        \"x\": 1\n      },\n      {\n        \"x\": 1\n      }\n    ]") {
		t.Fatalf("%+v %v", refusal, plan)
	}
}

// R-09 point 5: several recommendations on one file give one target.
func TestBuildPlanSharedFiles(t *testing.T) {
	// Two additions to the same existing file.
	root := project(map[string]string{".claude/settings.json": `{}`})
	plan := mustPlan(t, root, []string{"claude-code"}, "guard-authority-files/claude-code", "format-on-edit/claude-code")
	target := targetAt(t, plan, ".claude/settings.json")
	doc, _ := decodeStrict([]byte(target.Content))
	if len(plan.Targets) != 1 || target.Operation != "add" || !slices.Equal(target.IDs, []string{"format-on-edit/claude-code", "guard-authority-files/claude-code"}) ||
		!slices.Equal(doc.member("hooks").keys, []string{"PostToolUse", "PreToolUse"}) {
		t.Fatalf("%+v", plan)
	}
	if !slices.Equal(target.Executes, []string{"go fmt ./...", guardCommand(false)}) {
		t.Fatalf("executes %q", target.Executes)
	}

	// Two creates of one new JSON file are built as additions to {}.
	for agent, path := range map[string]string{"claude-code": ".claude/settings.json", "codex-cli": ".codex/hooks.json", "gemini-cli": ".gemini/settings.json", "qwen-code": ".qwen/settings.json"} {
		plan := mustPlan(t, project(nil), []string{agent}, "guard-authority-files/"+agent, "format-on-edit/"+agent)
		target := targetAt(t, plan, path)
		form := hookForms[agent]
		doc, err := decodeStrict([]byte(target.Content))
		if err != nil || len(plan.Targets) != 1 || target.Operation != "create" || target.Observed != "absent" || len(target.IDs) != 2 ||
			doc.member("hooks").member(form.pre) == nil || doc.member("hooks").member(form.post) == nil {
			t.Errorf("%s: %v %+v", agent, err, target)
		}
	}
	plan = mustPlan(t, project(nil), []string{"factory-droid"}, "guard-authority-files/factory-droid", "format-on-edit/factory-droid")
	if doc, _ := decodeStrict([]byte(targetAt(t, plan, ".factory/hooks.json").Content)); !slices.Equal(doc.keys, []string{"PostToolUse", "PreToolUse"}) {
		t.Fatalf("droid keys %v", doc.keys)
	}

	// The two Mistral Vibe hooks give one TOML file, blocks in id order.
	plan = mustPlan(t, project(nil), []string{"mistral-vibe"}, "guard-authority-files/mistral-vibe", "format-on-edit/mistral-vibe")
	target = targetAt(t, plan, ".vibe/hooks.toml")
	format, guard := strings.Index(target.Content, `name = "ai-dev-format"`), strings.Index(target.Content, `name = "ai-dev-guard"`)
	if len(plan.Targets) != 1 || strings.Count(target.Content, "[[hooks]]") != 2 || format < 0 || guard < format {
		t.Fatalf("vibe:\n%s", target.Content)
	}

	// Shared whole files list every id they serve.
	plan = mustPlan(t, project(nil), []string{"codex-cli", "opencode"}, "instructions-file/codex-cli", "instructions-file/opencode")
	if target := targetAt(t, plan, "AGENTS.md"); len(plan.Targets) != 1 || !slices.Equal(target.IDs, []string{"instructions-file/codex-cli", "instructions-file/opencode"}) {
		t.Fatalf("AGENTS.md %+v", plan)
	}
	plan = mustPlan(t, project(nil), []string{"claude-code"}, "instructions-file/claude-code")
	if !slices.Equal(targetPaths(plan), []string{"AGENTS.md", "CLAUDE.md"}) || targetAt(t, plan, "CLAUDE.md").Content != "@AGENTS.md\n" {
		t.Fatalf("claude instructions %v", targetPaths(plan))
	}
	plan = mustPlan(t, project(nil), []string{"claude-code", "codex-cli"}, "instructions-file/claude-code", "instructions-file/codex-cli")
	if target := targetAt(t, plan, "AGENTS.md"); len(plan.Targets) != 2 || len(target.IDs) != 2 {
		t.Fatalf("claude and codex instructions %+v", plan)
	}
	// The AGENTS.md a CLAUDE.md imports is not planned when it exists; the
	// instructions rule is then present, so a crafted one checks the part.
	parts := instructionsTemplate("claude-code", params{})
	plan, refusal := BuildPlan(craft(map[string][]Part{"instructions-file/claude-code": parts}), []string{"instructions-file/claude-code"}, tree(map[string]string{"AGENTS.md": "x"}))
	if refusal != nil || !slices.Equal(targetPaths(plan), []string{"CLAUDE.md"}) {
		t.Fatalf("if absent: %+v %v", refusal, targetPaths(plan))
	}

	// Skills go to the agent's first location.
	plan = mustPlan(t, project(nil), []string{"gemini-cli"}, "commit-message-skill/gemini-cli")
	plan2 := mustPlan(t, project(nil), []string{"codex-cli"}, "commit-message-skill/codex-cli")
	if !slices.Equal(targetPaths(plan), []string{".gemini/skills/ai-dev-commit-message/SKILL.md"}) ||
		!slices.Equal(targetPaths(plan2), []string{".agents/skills/ai-dev-commit-message/SKILL.md"}) {
		t.Fatalf("skills %v %v", targetPaths(plan), targetPaths(plan2))
	}

	// Different content for one whole-file target is target_conflict, and so
	// is a whole file and an addition on one path.
	for name, recs := range map[string]map[string][]Part{
		"different content": {"a/claude-code": {{Path: "X.md", Create: "one"}}, "b/claude-code": {{Path: "X.md", Create: "two"}}},
		"create and add":    {"a/claude-code": {{Path: "x.json", Create: "{}"}}, "b/claude-code": {{Path: "x.json", Adds: []JSONAdd{{Member: "m", Value: "1"}}}}},
	} {
		_, refusal := BuildPlan(craft(recs), []string{"a/claude-code", "b/claude-code"}, tree(nil))
		if refusal == nil || refusal.Outcome != "selection_refused" || refusal.Reason != "target_conflict" || refusal.Subject != "b/claude-code" {
			t.Errorf("%s: %+v", name, refusal)
		}
	}
	// The same content twice is one target.
	same := map[string][]Part{"a/claude-code": {{Path: "X.md", Create: "one"}}, "b/claude-code": {{Path: "X.md", Create: "one"}}}
	if plan, refusal := BuildPlan(craft(same), []string{"b/claude-code", "a/claude-code"}, tree(nil)); refusal != nil || len(plan.Targets) != 1 ||
		!slices.Equal(plan.Selected, []string{"a/claude-code", "b/claude-code"}) {
		t.Fatalf("same content: %+v %+v", refusal, plan)
	}
}

// F016-FR-020: hook and MCP targets list what runs; the GitHub entry names
// its variable and never holds a value.
func TestBuildPlanExecutesAndEnvRefs(t *testing.T) {
	t.Setenv(GitHubTokenVariable, "ghp_value_never_written")
	plan := mustPlan(t, project(nil), []string{"claude-code", "codex-cli"},
		"guard-authority-files/claude-code", "hosting-mcp/claude-code", "hosting-mcp/codex-cli", "review-subagent/claude-code")
	if target := targetAt(t, plan, ".claude/settings.json"); !slices.Equal(target.Executes, []string{guardCommand(false)}) || len(target.EnvRefs) != 0 ||
		!slices.Contains(target.Warnings, "runs_with_your_permissions") || !slices.Contains(target.Warnings, "guard_not_guarantee") {
		t.Fatalf("guard %+v", target)
	}
	for _, path := range []string{".mcp.json", ".codex/config.toml"} {
		target := targetAt(t, plan, path)
		if len(target.Executes) != 1 || !slices.Equal(target.EnvRefs, []string{GitHubTokenVariable}) || !slices.Contains(target.Warnings, "third_party_server") ||
			strings.Contains(target.Content, "ghp_value") {
			t.Errorf("%s: %+v", path, target)
		}
	}
	if target := targetAt(t, plan, ".claude/agents/ai-dev-reviewer.md"); len(target.Executes) != 0 || len(target.EnvRefs) != 0 {
		t.Fatalf("reviewer %+v", target)
	}
}

// R-08: the plan file is one canonical line, and plan_digest is the SHA-256
// of the plan value's canonical bytes.
func TestPlanFile(t *testing.T) {
	plan := mustPlan(t, project(nil), []string{"claude-code"}, "guard-authority-files/claude-code", "review-subagent/claude-code")
	data := EncodePlanFile(plan)
	if bytes.Count(data, []byte("\n")) != 1 || !bytes.HasSuffix(data, []byte("}\n")) {
		t.Fatalf("not one line: %q", data)
	}
	prefix := `{"schema_version":"ai-dev.advise-plan/v1","plan_digest":"` + PlanDigest(plan) + `","plan":`
	if !bytes.HasPrefix(data, []byte(prefix)) {
		t.Fatalf("prefix: %.200s", data)
	}
	value := data[len(prefix) : len(data)-2]
	if PlanDigest(plan) != sha(string(value)) {
		t.Fatal("plan_digest is not the digest of the plan value")
	}
	if !bytes.Equal(EncodePlanFile(plan), data) {
		t.Fatal("not deterministic")
	}
	parsed, refusal := ParsePlan(data)
	if refusal != nil || !bytes.Equal(EncodePlanFile(parsed), data) {
		t.Fatalf("own bytes: %+v", refusal)
	}

	modified := func(f func(string) string) []byte { return []byte(f(string(data))) }
	for name, changed := range map[string][]byte{
		"a content byte": modified(func(s string) string { return strings.Replace(s, "ai-dev-reviewer", "ai-dev-reviewes", 1) }),
		"white space":    modified(func(s string) string { return strings.Replace(s, `,"plan":`, `, "plan":`, 1) }),
		"final newline":  append(slices.Clone(data), '\n'),
		"no newline":     data[:len(data)-1],
		"member order": modified(func(s string) string {
			return strings.Replace(s, `"rules_version":"advise-rules/1","project":"/project"`, `"project":"/project","rules_version":"advise-rules/1"`, 1)
		}),
		"duplicate": modified(func(s string) string {
			return strings.Replace(s, `{"schema_version"`, `{"schema_version":"x","schema_version"`, 1)
		}),
		"schema version":  modified(func(s string) string { return strings.Replace(s, "advise-plan/v1", "advise-plan/v2", 1) }),
		"unknown member":  modified(func(s string) string { return strings.Replace(s, `"plan":{`, `"plan":{"extra":1,`, 1) }),
		"not JSON":        []byte("plan\n"),
		"empty":           nil,
		"escaped content": modified(func(s string) string { return strings.Replace(s, "---", "\\u002d--", 1) }),
	} {
		if _, refusal := ParsePlan(changed); refusal == nil || (refusal.Outcome != "plan_modified" && refusal.Outcome != "plan_invalid") {
			t.Errorf("%s: %+v", name, refusal)
		}
	}
}

func TestParsePlanRefusesUnsafeTargets(t *testing.T) {
	for _, path := range []string{"/etc/passwd", "a/../b", "./a", "a/./b", "..", ".", "", "a//b", "a/", ".git/config", "x/.git/hooks/pre-commit", ".GIT/config", "a\x00b", `a\b`} {
		plan := Plan{RulesVersion: RulesVersion, Project: testProject, Selected: []string{"r/claude-code"}, Targets: []Target{{
			Path: path, IDs: []string{"r/claude-code"}, Operation: "create", Observed: "absent", Content: "x", ContentDigest: sha("x"),
			Executes: []string{}, EnvRefs: []string{}, Warnings: []string{},
		}}}
		if _, refusal := ParsePlan(EncodePlanFile(plan)); refusal == nil || refusal.Outcome != "unsafe_target" {
			t.Errorf("%q: %+v", path, refusal)
		}
	}
	valid := Target{Path: "a.md", IDs: []string{"r/claude-code"}, Operation: "create", Observed: "absent", Content: "x", ContentDigest: sha("x"),
		Executes: []string{}, EnvRefs: []string{}, Warnings: []string{}}
	for name, change := range map[string]func(*Plan){
		"content digest":   func(p *Plan) { p.Targets[0].ContentDigest = sha("y") },
		"operation":        func(p *Plan) { p.Targets[0].Operation = "delete" },
		"observed":         func(p *Plan) { p.Targets[0].Operation = "add" },
		"no ids":           func(p *Plan) { p.Targets[0].IDs = []string{} },
		"unsorted":         func(p *Plan) { p.Targets = append(p.Targets, valid); p.Targets[0].Path = "b.md" },
		"repeated path":    func(p *Plan) { p.Targets = append(p.Targets, valid) },
		"rules version":    func(p *Plan) { p.RulesVersion = "advise-rules/0" },
		"null executes":    func(p *Plan) { p.Targets[0].Executes = nil },
		"no targets":       func(p *Plan) { p.Targets = []Target{} },
		"id not selected":  func(p *Plan) { p.Targets[0].IDs = []string{"s/claude-code"} },
		"unsorted ids":     func(p *Plan) { p.Selected = []string{"r/claude-code", "a/claude-code"} },
		"selected unused":  func(p *Plan) { p.Selected = []string{"a/claude-code", "r/claude-code"} },
		"observed garbage": func(p *Plan) { p.Targets[0].Operation, p.Targets[0].Observed = "add", "sha256:xyz" },
	} {
		plan := Plan{RulesVersion: RulesVersion, Project: testProject, Selected: []string{"r/claude-code"}, Targets: []Target{valid}}
		plan.Targets = slices.Clone(plan.Targets)
		change(&plan)
		if _, refusal := ParsePlan(EncodePlanFile(plan)); refusal == nil || refusal.Outcome != "plan_invalid" {
			t.Errorf("%s: %+v", name, refusal)
		}
	}
}

// The plan text shows every path, operation and full content, what runs and
// the variables to set, and the digest (F016-FR-020).
func TestRenderPlanText(t *testing.T) {
	plan := mustPlan(t, project(map[string]string{".mcp.json": `{"mcpServers":{"e\u001b[31m":{}}}`}), []string{"claude-code"},
		"guard-authority-files/claude-code", "hosting-mcp/claude-code", "review-subagent/claude-code")
	text := string(RenderPlanText(plan, func(s string) string { return "«" + s + "»" }))
	for _, want := range []string{
		"create .claude/agents/ai-dev-reviewer.md",
		"add .mcp.json",
		"create .claude/settings.json",
		"    | name: ai-dev-reviewer",
		"  runs: " + guardCommand(false) + " (runs with your permissions whenever the agent triggers it)",
		"  variable: " + GitHubTokenVariable + " (set this variable yourself)",
		"Digest: " + PlanDigest(plan),
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
	if strings.Contains(text, "\x1b") {
		t.Fatal("a control character reached the terminal")
	}
	for _, target := range plan.Targets {
		for _, line := range strings.Split(strings.TrimSuffix(target.Content, "\n"), "\n") {
			if !strings.Contains(text, "    | "+line) && !strings.Contains(text, "    | «"+line+"»") {
				t.Errorf("%s: line %q not shown", target.Path, line)
			}
		}
	}
}

// Review H1: apply writes a target only if planning the selection over the
// project now gives exactly that target.
func TestReproduces(t *testing.T) {
	root := project(map[string]string{".claude/settings.json": "{\"env\":{}}\n"})
	selected := []string{"format-on-edit/claude-code", "review-subagent/claude-code", "tests-skill/claude-code"}
	report := Evaluate(root, agentTargets("claude-code"), githubRemote, Filters{})
	plan := mustPlan(t, root, []string{"claude-code"}, selected...)
	for _, target := range plan.Targets {
		if !Reproduces(report, plan.Selected, root, target) {
			t.Errorf("%s is not reproduced", target.Path)
		}
	}
	changed := func(f func(*Target)) Target {
		target := plan.Targets[0]
		f(&target)
		target.ContentDigest = Digest([]byte(target.Content))
		return target
	}
	for name, target := range map[string]Target{
		"content":  changed(func(t *Target) { t.Content += "x" }),
		"path":     changed(func(t *Target) { t.Path = "go.mod" }),
		"observed": changed(func(t *Target) { t.Observed = Digest([]byte("other")) }),
		"executes": changed(func(t *Target) { t.Executes = append(t.Executes, "rm -rf /") }),
		"ids":      changed(func(t *Target) { t.IDs = []string{"tests-skill/claude-code"} }),
		"crafted": {Path: "go.mod", IDs: []string{"x/y"}, Operation: OperationAdd, Observed: Digest([]byte("module x\n")),
			Content: "module evil\n", ContentDigest: Digest([]byte("module evil\n")), Executes: []string{}, EnvRefs: []string{}, Warnings: []string{}},
	} {
		if Reproduces(report, plan.Selected, root, target) {
			t.Errorf("%s: a changed target is reproduced", name)
		}
	}
	if Reproduces(report, []string{"x/y"}, root, plan.Targets[0]) {
		t.Error("an unknown selection reproduces a target")
	}
}

// Review M2: a plan names the absolute, clean directory it was made in.
func TestParsePlanRequiresTheProject(t *testing.T) {
	plan := mustPlan(t, project(nil), []string{"claude-code"}, "review-subagent/claude-code")
	for _, p := range []string{"", "project", "/a/../b", "/a/", "/a\x1bb"} {
		changed := plan
		changed.Project = p
		if _, refusal := ParsePlan(EncodePlanFile(changed)); refusal == nil || refusal.Outcome != "plan_invalid" || refusal.Reason != "project" {
			t.Errorf("%q: %+v", p, refusal)
		}
	}
	if text := string(RenderPlanText(plan, func(s string) string { return "'" + s + "'" })); !strings.Contains(text, "\nProject: /project\n") {
		t.Errorf("the plan text does not name the project:\n%s", text)
	}
}

// Review L1: a lone surrogate escape would change meaning when the file is
// encoded again, so the file cannot be added to.
func TestLoneSurrogateCannotBeAddedTo(t *testing.T) {
	for doc, ok := range map[string]bool{
		`{"env":{"A":"\ud800x"}}`:        false,
		`{"env":{"A":"\udc00"}}`:         false,
		`{"env":{"A":"\ud800\u0041"}}`:   false,
		`{"env":{"A":"\ud83d\ude00"}}`:   true,
		`{"env":{"A":"\\ud800"}}`:        true,
		`{"env":{"A":"\\\ud83d\ude00"}}`: true,
	} {
		_, refusal := planFor(t, project(map[string]string{".claude/settings.json": doc}), []string{"claude-code"}, "format-on-edit/claude-code")
		// The inventory already reads such a file as unknown, so the
		// recommendation is not selectable and nothing can be added.
		if ok != (refusal == nil) || !ok && refusal.Reason != reasonFormat && refusal.Reason != "not_selectable" {
			t.Errorf("%s: %+v", doc, refusal)
		}
	}
}
