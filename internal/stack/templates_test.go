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
