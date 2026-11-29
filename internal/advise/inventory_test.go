package advise

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func findItem(items []Existing, agent string, kind Kind, path string) (Existing, bool) {
	for _, e := range items {
		if e.Agent == agent && e.Kind == kind && e.Path == path {
			return e, true
		}
	}
	return Existing{}, false
}

func reasonOf(e Existing) string {
	if e.Reason == nil {
		return ""
	}
	return *e.Reason
}

// F016-FR-006: one extension at each supported location is found.
func TestInventoryFindsEveryLocation(t *testing.T) {
	files := map[string]string{}
	type want struct {
		agent string
		kind  Kind
		path  string
	}
	var wants []want
	for _, e := range Matrix() {
		if e.Status != Supported {
			continue
		}
		for _, loc := range e.Locations {
			path := strings.ReplaceAll(loc, "<name>", "x")
			content := "---\nname: x\n---\nbody\n"
			switch {
			case strings.HasSuffix(path, ".json"):
				content = "{}"
			case strings.HasSuffix(path, ".toml"), strings.HasSuffix(path, ".jsonc"):
				content = "a = 1"
			}
			files[path] = content
			wants = append(wants, want{e.Agent, e.Kind, path})
		}
	}
	items := Inventory(tree(files))
	for _, w := range wants {
		if _, ok := findItem(items, w.agent, w.kind, w.path); !ok {
			t.Errorf("%s/%s: %s not found", w.agent, w.kind, w.path)
		}
	}
	if e, _ := findItem(items, "claude-code", Skill, ".claude/skills/x/SKILL.md"); e.Name != "x" || e.Status != StatusReadable {
		t.Errorf("skill item %+v", e)
	}
	// Inventory order: agent in catalog order, kind, path.
	sorted := slices.IsSortedFunc(items, func(a, b Existing) int {
		if c := agentIndex(a.Agent) - agentIndex(b.Agent); c != 0 {
			return c
		}
		if c := kindIndex(a.Kind) - kindIndex(b.Kind); c != 0 {
			return c
		}
		return strings.Compare(a.Path, b.Path)
	})
	if !sorted {
		t.Fatal("inventory not sorted")
	}
}

func TestInventoryStatuses(t *testing.T) {
	big := "{\"a\":\"" + strings.Repeat("x", 1<<20) + "\"}"
	bigFront := "---\nname: x\ndescription: " + strings.Repeat("y", 65<<10) + "\n---\n"
	items := Inventory(tree(map[string]string{
		".claude/settings.json":          "{\"hooks\":{},\"hooks\":{}}",
		".mcp.json":                      "{\"mcpServers\":{},\"MCPServers\":{}}",
		".factory/hooks.json":            "{not json",
		".factory/mcp.json":              big,
		".codex/config.toml":             "[mcp_servers.x]",
		".vibe/hooks.toml":               "[[hooks]]",
		"opencode.jsonc":                 "{}",
		".claude/agents/list.md":         "---\ntools:\n  - Read\n---\n",
		".claude/agents/nested.md":       "---\npermission:\n  edit: deny\n---\n",
		".claude/agents/multi.md":        "---\ndescription: |\n  two\n---\n",
		".claude/agents/big.md":          bigFront,
		".claude/agents/plain.md":        "no frontmatter",
		".claude/agents/link.md":         "->../../elsewhere.md",
		".claude/skills/linked/":         "",
		".claude/skills/linked/SKILL.md": "->../../../x",
		".gemini/agents/ok.md":           "---\nname: ok\ndescription: \"quoted\"\n---\nbody",
	}))
	for _, c := range []struct {
		agent  string
		kind   Kind
		path   string
		status string
		reason string
	}{
		{"claude-code", Hook, ".claude/settings.json", StatusUnreadable, "duplicate_member"},
		{"claude-code", MCPServer, ".mcp.json", StatusUnreadable, "duplicate_member"},
		{"factory-droid", Hook, ".factory/hooks.json", StatusUnreadable, "invalid_json"},
		{"factory-droid", MCPServer, ".factory/mcp.json", StatusUnknown, "too_large"},
		{"codex-cli", MCPServer, ".codex/config.toml", StatusUnknown, "format_unsupported"},
		{"mistral-vibe", Hook, ".vibe/hooks.toml", StatusUnknown, "format_unsupported"},
		{"opencode", MCPServer, "opencode.jsonc", StatusUnknown, "format_unsupported"},
		{"claude-code", Subagent, ".claude/agents/list.md", StatusUnknown, "frontmatter_unparsed"},
		{"claude-code", Subagent, ".claude/agents/nested.md", StatusUnknown, "frontmatter_unparsed"},
		{"claude-code", Subagent, ".claude/agents/multi.md", StatusUnknown, "frontmatter_unparsed"},
		{"claude-code", Subagent, ".claude/agents/big.md", StatusUnknown, "too_large"},
		{"claude-code", Subagent, ".claude/agents/plain.md", StatusReadable, ""},
		{"claude-code", Subagent, ".claude/agents/link.md", StatusUnreadable, "symlink"},
		{"claude-code", Skill, ".claude/skills/linked/SKILL.md", StatusUnreadable, "symlink"},
		{"gemini-cli", Subagent, ".gemini/agents/ok.md", StatusReadable, ""},
	} {
		e, ok := findItem(items, c.agent, c.kind, c.path)
		if !ok {
			t.Errorf("%s not found", c.path)
			continue
		}
		if e.Status != c.status || reasonOf(e) != c.reason {
			t.Errorf("%s: %s %q, want %s %q", c.path, e.Status, reasonOf(e), c.status, c.reason)
		}
	}
	if e, _ := findItem(items, "gemini-cli", Subagent, ".gemini/agents/ok.md"); e.front["description"] != "quoted" {
		t.Errorf("frontmatter %v", e.front)
	}
}

func TestInventoryListsAtMost500(t *testing.T) {
	files := map[string]string{}
	for i := range 501 {
		files[fmt.Sprintf(".claude/agents/a%03d.md", i)] = "x"
	}
	var n int
	for _, e := range Inventory(tree(files)) {
		if e.Agent == "claude-code" && e.Kind == Subagent {
			n++
			if e.Path == ".claude/agents/a500.md" {
				t.Fatal("the 501st entry was listed")
			}
		}
	}
	if n != 500 {
		t.Fatalf("%d entries", n)
	}
}

// All reads together stop at 8 MiB; past it every item is too_large and
// nothing more is read (research R-04).
func TestInventoryTotalBudget(t *testing.T) {
	files := map[string]string{}
	for i := range 10 {
		files[fmt.Sprintf(".kiro/hooks/h%02d.json", i)] = "{\"a\":\"" + strings.Repeat("x", 1000<<10) + "\"}"
	}
	counter := &countingFS{FS: tree(files)}
	items := Inventory(counter)
	tooLarge := 0
	for _, e := range items {
		if reasonOf(e) == "too_large" {
			tooLarge++
		}
	}
	if tooLarge == 0 || counter.read > MaxTotalRead {
		t.Fatalf("too_large %d, read %d", tooLarge, counter.read)
	}
}

func TestInventoryNeverOpensInstructionFiles(t *testing.T) {
	counter := &countingFS{FS: tree(map[string]string{
		"AGENTS.md": "secret", "CLAUDE.md": "secret", "GEMINI.md": "secret", ".kiro/steering/x.md": "secret",
	})}
	items := Inventory(counter)
	if _, ok := findItem(items, "codex-cli", Instructions, "AGENTS.md"); !ok {
		t.Fatal("AGENTS.md not reported")
	}
	if _, ok := findItem(items, "kiro-cli", Instructions, ".kiro/steering/x.md"); !ok {
		t.Fatal("steering file not reported")
	}
	for _, name := range counter.opened {
		if strings.HasSuffix(name, ".md") {
			t.Fatalf("opened %s", name)
		}
	}
}
