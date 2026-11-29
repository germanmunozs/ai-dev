package advise

import (
	"strings"
	"testing"
)

// F016-FR-008, research R-05: one fixture per check, and a safe variant
// of each that gives no finding.
func TestFindings(t *testing.T) {
	cases := []struct {
		name, path, unsafe, safe string
		agent                    string
		kind                     Kind
		check, member            string
	}{
		{"claude default mode", ".claude/settings.json", `{"permissions":{"defaultMode":"bypassPermissions"}}`, `{"permissions":{"defaultMode":"default"}}`,
			"claude-code", Hook, "claude.default_mode_relaxed", "/permissions/defaultMode"},
		{"claude all mcp", ".claude/settings.json", `{"enableAllProjectMcpServers":true}`, `{"enableAllProjectMcpServers":false}`,
			"claude-code", Hook, "claude.all_project_mcp_enabled", "/enableAllProjectMcpServers"},
		{"claude permission hook", ".claude/settings.json", `{"hooks":{"PermissionRequest":[{}]}}`, `{"hooks":{"PreToolUse":[{}]}}`,
			"claude-code", Hook, "claude.permission_request_hook", "/hooks/PermissionRequest"},
		{"claude subagent mode", ".claude/agents/a.md", "---\npermissionMode: acceptEdits\n---\n", "---\npermissionMode: plan\n---\n",
			"claude-code", Subagent, "claude.subagent_permission_mode", "permissionMode"},
		{"claude skill tools", ".claude/skills/s/SKILL.md", "---\nallowed-tools: Bash\n---\n", "---\nname: s\n---\n",
			"claude-code", Skill, "claude.skill_allowed_tools", "allowed-tools"},
		{"codex permission hook", ".codex/hooks.json", `{"hooks":{"PermissionRequest":[{}]}}`, `{"hooks":{}}`,
			"codex-cli", Hook, "codex.permission_request_hook", "/hooks/PermissionRequest"},
		{"droid fail open", ".factory/hooks.json", `{"PreToolUse":[{"hooks":[{"onFailure":"allow"}]}]}`, `{"PreToolUse":[{"hooks":[{"onFailure":"block"}]}]}`,
			"factory-droid", Hook, "droid.pretool_fail_open", "/PreToolUse/0/hooks/0/onFailure"},
		{"gemini trust", ".gemini/settings.json", `{"mcpServers":{"s":{"trust":true}}}`, `{"mcpServers":{"s":{"trust":false}}}`,
			"gemini-cli", MCPServer, "gemini.mcp_trust", "/mcpServers/s/trust"},
		{"kiro auto approve", ".kiro/settings/mcp.json", `{"mcpServers":{"s":{"autoApprove":["x"]}}}`, `{"mcpServers":{"s":{"autoApprove":[]}}}`,
			"kiro-cli", MCPServer, "kiro.auto_approve", "/mcpServers/s/autoApprove"},
		{"opencode permission", "opencode.json", `{"permission":{"edit":"allow"}}`, `{"permission":{"edit":"ask"}}`,
			"opencode", MCPServer, "opencode.permission_allow", "/permission/edit"},
		{"opencode agent permission", ".opencode/agents/a.md", "---\npermission: allow\n---\n", "---\nmode: subagent\n---\n",
			"opencode", Subagent, "opencode.permission_allow", "permission"},
		{"qwen trust", ".qwen/settings.json", `{"mcpServers":{"s":{"trust":true}}}`, `{"mcpServers":{"s":{}}}`,
			"qwen-code", MCPServer, "qwen.mcp_trust", "/mcpServers/s/trust"},
		{"qwen approval", ".qwen/agents/a.md", "---\napprovalMode: yolo\n---\n", "---\napprovalMode: plan\n---\n",
			"qwen-code", Subagent, "qwen.subagent_approval_mode", "approvalMode"},
		{"qwen permission mode", ".qwen/agents/a.md", "---\npermissionMode: bypassPermissions\n---\n", "---\npermissionMode: default\n---\n",
			"qwen-code", Subagent, "qwen.subagent_permission_mode", "permissionMode"},
		{"qwen skill tools", ".qwen/skills/s/SKILL.md", "---\nallowedTools: x\n---\n", "---\nname: s\n---\n",
			"qwen-code", Skill, "qwen.skill_allowed_tools", "allowedTools"},
	}
	for _, c := range cases {
		e, ok := findItem(Inventory(tree(map[string]string{c.path: c.unsafe})), c.agent, c.kind, c.path)
		if !ok || len(e.Findings) != 1 {
			t.Errorf("%s: item %v, findings %+v", c.name, ok, e.Findings)
			continue
		}
		if f := e.Findings[0]; f.Check != c.check || f.Member != c.member || f.Path != c.path {
			t.Errorf("%s: %+v", c.name, f)
		}
		safe, _ := findItem(Inventory(tree(map[string]string{c.path: c.safe})), c.agent, c.kind, c.path)
		if len(safe.Findings) != 0 {
			t.Errorf("%s: safe variant gave %+v", c.name, safe.Findings)
		}
	}
}

// A finding never carries the value it found.
func TestFindingsNeverQuoteValues(t *testing.T) {
	report := Evaluate(tree(map[string]string{".claude/settings.json": `{"permissions":{"defaultMode":"bypassPermissions"}}`}), builtin(), nil, Filters{})
	for _, out := range [][]byte{EncodeReportJSON(report), RenderReportText(report, identity)} {
		if strings.Contains(string(out), "bypassPermissions") {
			t.Fatalf("value leaked:\n%s", out)
		}
	}
}
