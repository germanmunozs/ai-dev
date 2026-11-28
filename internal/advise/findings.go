package advise

import "strconv"

// findings applies the checks of research R-05 to one readable item. Each
// finding names the member, never its value (F016-FR-008).
func findings(agent string, kind Kind, path string, doc *node, front map[string]string) []Finding {
	var out []Finding
	add := func(check, member string) { out = append(out, Finding{Check: check, Path: path, Member: member}) }
	frontIn := func(key string, values ...string) bool {
		v, ok := front[key]
		if !ok {
			return false
		}
		for _, candidate := range values {
			if v == candidate {
				return true
			}
		}
		return false
	}
	switch agent {
	case "claude-code":
		switch kind {
		case Hook:
			if mode := doc.member("permissions").member("defaultMode"); mode.isString("acceptEdits") || mode.isString("bypassPermissions") || mode.isString("auto") {
				add("claude.default_mode_relaxed", pointer("permissions", "defaultMode"))
			}
			if doc.member("enableAllProjectMcpServers").isTrue() {
				add("claude.all_project_mcp_enabled", pointer("enableAllProjectMcpServers"))
			}
			if doc.member("hooks").member("PermissionRequest") != nil {
				add("claude.permission_request_hook", pointer("hooks", "PermissionRequest"))
			}
		case Subagent:
			if v, ok := front["permissionMode"]; ok && v != "default" && v != "plan" && v != "dontAsk" {
				add("claude.subagent_permission_mode", "permissionMode")
			}
		case Skill:
			if _, ok := front["allowed-tools"]; ok {
				add("claude.skill_allowed_tools", "allowed-tools")
			}
		}
	case "codex-cli":
		if kind == Hook && doc.member("hooks").member("PermissionRequest") != nil {
			add("codex.permission_request_hook", pointer("hooks", "PermissionRequest"))
		}
	case "factory-droid":
		if kind == Hook {
			walk(doc.member("PreToolUse"), []string{"PreToolUse"}, func(at []string, n *node) {
				if failure := n.member("onFailure"); failure != nil && !failure.isString("block") {
					add("droid.pretool_fail_open", pointer(append(at, "onFailure")...))
				}
			})
		}
	case "gemini-cli", "qwen-code":
		if kind == MCPServer {
			servers := doc.member("mcpServers")
			if servers != nil && servers.kind == 'o' {
				for i, id := range servers.keys {
					if servers.vals[i].member("trust").isTrue() {
						add(agentPrefix(agent)+".mcp_trust", pointer("mcpServers", id, "trust"))
					}
				}
			}
		}
		if agent == "qwen-code" && kind == Subagent {
			if frontIn("approvalMode", "auto-edit", "yolo") {
				add("qwen.subagent_approval_mode", "approvalMode")
			}
			if frontIn("permissionMode", "acceptEdits", "auto", "bypassPermissions") {
				add("qwen.subagent_permission_mode", "permissionMode")
			}
		}
		if agent == "qwen-code" && kind == Skill {
			if _, ok := front["allowedTools"]; ok {
				add("qwen.skill_allowed_tools", "allowedTools")
			}
		}
	case "kiro-cli":
		walk(doc, nil, func(at []string, n *node) {
			if approve := n.member("autoApprove"); approve != nil && (approve.isTrue() || approve.kind == 'a' && len(approve.items) > 0) {
				add("kiro.auto_approve", pointer(append(at, "autoApprove")...))
			}
		})
	case "opencode":
		if kind == MCPServer {
			walk(doc.member("permission"), []string{"permission"}, func(at []string, n *node) {
				for i, key := range n.keys {
					if n.vals[i].isString("allow") {
						add("opencode.permission_allow", pointer(append(at, key)...))
					}
				}
			})
		}
		if kind == Subagent && frontIn("permission", "allow") {
			add("opencode.permission_allow", "permission")
		}
	}
	return out
}

func agentPrefix(agent string) string {
	if agent == "qwen-code" {
		return "qwen"
	}
	return "gemini"
}

// walk calls visit for every object in the tree under n, with its path.
func walk(n *node, at []string, visit func(at []string, n *node)) {
	if n == nil {
		return
	}
	switch n.kind {
	case 'o':
		visit(at, n)
		for i, key := range n.keys {
			walk(n.vals[i], append(append([]string(nil), at...), key), visit)
		}
	case 'a':
		for i, item := range n.items {
			walk(item, append(append([]string(nil), at...), strconv.Itoa(i)), visit)
		}
	}
}
