package advise

import (
	"strings"
	"testing"
)

// R-10: the instruction is a fixed constant that names the five kinds, asks
// that nothing be changed, installed or run, and has no placeholder.
func TestAskInstruction(t *testing.T) {
	for _, want := range []string{"hook", "subagent", "skill", "MCP server", "instruction file", "Do not change, install or run anything"} {
		if !strings.Contains(AskInstruction, want) {
			t.Errorf("AskInstruction lacks %q", want)
		}
	}
	for _, bad := range []string{"%", "{{", "}}", "<", ">", "$"} {
		if strings.Contains(AskInstruction, bad) {
			t.Errorf("AskInstruction contains %q", bad)
		}
	}
	if got := AskHeader("Claude Code"); got != "Agent opinion (Claude Code): suggestions only, not evidence; ai-dev does not check what the agent does.\n" {
		t.Fatalf("header %q", got)
	}
}
