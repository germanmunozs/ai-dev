package advise

import (
	"slices"
	"testing"
)

// SC-002: the matrix is complete and every supported entry carries its
// evidence (F016-FR-002, research R-01).
func TestMatrixComplete(t *testing.T) {
	agents := []string{"claude-code", "codex-cli", "factory-droid", "gemini-cli", "kiro-cli", "mistral-vibe", "opencode", "qwen-code"}
	versions := map[string]string{
		"claude-code": "2.1.311", "codex-cli": "0.166.0", "factory-droid": "1.17.2", "gemini-cli": "0.70.0",
		"kiro-cli": "3.5.0", "mistral-vibe": "3.1.4", "opencode": "1.19.6", "qwen-code": "0.28.4",
	}
	entries := Matrix()
	if len(entries) != 40 {
		t.Fatalf("%d entries, want 40", len(entries))
	}
	if !slices.Equal(MatrixAgents(), agents) {
		t.Fatalf("agents %v", MatrixAgents())
	}
	supported := 0
	for i, e := range entries {
		if e.Agent != agents[i/5] || e.Kind != Kinds[i%5] {
			t.Fatalf("entry %d is %s/%s", i, e.Agent, e.Kind)
		}
		if e.VersionVerified != versions[e.Agent] || e.VerifiedOn != "2026-11-27" {
			t.Errorf("%s/%s version %q on %q", e.Agent, e.Kind, e.VersionVerified, e.VerifiedOn)
		}
		if len(e.Sources) == 0 {
			t.Errorf("%s/%s has no source or reason", e.Agent, e.Kind)
		}
		switch e.Status {
		case Supported:
			supported++
			if len(e.Locations) == 0 || e.Format == "" {
				t.Errorf("%s/%s supported without location or format", e.Agent, e.Kind)
			}
		case Unsupported, Unverified:
			if len(e.Locations) != 0 {
				t.Errorf("%s/%s not supported but has locations", e.Agent, e.Kind)
			}
		default:
			t.Errorf("%s/%s status %q", e.Agent, e.Kind, e.Status)
		}
		if e.Readable != (e.Format == "json" || e.Format == "markdown-frontmatter") {
			t.Errorf("%s/%s readable %v for %s", e.Agent, e.Kind, e.Readable, e.Format)
		}
	}
	if supported != 38 {
		t.Fatalf("%d supported, want 38", supported)
	}
	if e, _ := entry("opencode", Hook); e.Status != Unsupported {
		t.Error("opencode hook must be unsupported (owner decision 5)")
	}
	if e, _ := entry("mistral-vibe", MCPServer); e.Status != Unverified {
		t.Error("mistral-vibe mcp-server must be unverified (owner decision 5)")
	}
	trusted := map[string]bool{"codex-cli": true, "gemini-cli": true, "kiro-cli": true, "mistral-vibe": true, "qwen-code": true}
	for _, e := range entries {
		want := trusted[e.Agent] && e.Status == Supported && e.Kind != Instructions
		if e.TrustRequired != want {
			t.Errorf("%s/%s trust_required %v", e.Agent, e.Kind, e.TrustRequired)
		}
	}
}
