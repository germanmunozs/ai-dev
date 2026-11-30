package advise

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCapabilitiesJSON(t *testing.T) {
	data := EncodeCapabilitiesJSON(Capabilities(Filters{}))
	if !strings.HasPrefix(string(data), `{"schema_version":"ai-dev.advise-capabilities/v1","matrix":[{"agent":"claude-code","kind":"hook","status":"supported","locations":[".claude/settings.json"],"format":"json","readable":true,"sources":["https://code.claude.com/docs/en/hooks"],"version_verified":"2.1.311","verified_on":"2026-11-27","trust_required":false}`) {
		t.Fatalf("unexpected start: %.400s", data)
	}
	if !strings.HasSuffix(string(data), "}\n") || strings.Count(string(data), "\n") != 1 {
		t.Fatal("not one line")
	}
	var doc struct{ Matrix []MatrixEntry }
	if err := json.Unmarshal(data, &doc); err != nil || len(doc.Matrix) != 40 {
		t.Fatalf("decode %v, %d entries", err, len(doc.Matrix))
	}
}

func TestCapabilitiesFilters(t *testing.T) {
	agent := "opencode"
	kind := Hook
	if got := Capabilities(Filters{Agent: &agent}); len(got) != 5 || got[0].Agent != "opencode" {
		t.Fatalf("agent filter %v", got)
	}
	got := Capabilities(Filters{Kind: &kind})
	if len(got) != 8 {
		t.Fatalf("kind filter %d", len(got))
	}
	for _, e := range got {
		if e.Kind != Hook {
			t.Fatal("kind filter leaked")
		}
	}
	if got := Capabilities(Filters{Agent: &agent, Kind: &kind}); len(got) != 1 || got[0].Status != Unsupported {
		t.Fatalf("both filters %v", got)
	}
}

func TestCapabilitiesText(t *testing.T) {
	text := string(RenderCapabilitiesText(Capabilities(Filters{})))
	if !strings.HasPrefix(text, "claude-code\n") {
		t.Fatalf("text starts %.80q", text)
	}
	for _, want := range []string{
		"  hook  supported  .claude/settings.json  json  source: https://code.claude.com/docs/en/hooks",
		"  hook  unsupported",
		"  mcp-server  unverified",
		"verified 1.19.6 on 2026-11-27",
		"takes effect after the agent trusts this project",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q", want)
		}
	}
	// Agents in catalog order.
	last := -1
	for _, a := range MatrixAgents() {
		i := strings.Index(text, a+"\n")
		if i < last {
			t.Fatalf("%s out of order", a)
		}
		last = i
	}
}
