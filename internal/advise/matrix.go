package advise

import "slices"

// VerifiedOn is the date every matrix entry was verified (research R-01).
const VerifiedOn = "2026-11-27"

// Location patterns: "<name>" is one entry of a listed directory; anything
// else is a fixed path relative to the project root.

// matrix is the capability matrix of research R-01, in catalog order (013)
// and kind order. Each supported entry's sources are the vendor pages read
// on 2026-11-27; OpenCode's are its v1.19.6 source files, because its
// website documents version 2 (owner decision 5). No agent was run with an
// instruction to build it (F016-FR-002).
var matrix = func() []MatrixEntry {
	type cell struct {
		status    string
		locations []string
		format    string
		sources   []string
	}
	supported := func(format string, sources []string, locations ...string) cell {
		return cell{Supported, locations, format, sources}
	}
	not := func(status, reason string) cell { return cell{status: status, sources: []string{reason}} }
	const (
		claude = "https://code.claude.com/docs/en/"
		codex  = "https://learn.chatgpt.com/docs/"
		droid  = "https://docs.factory.com/"
		gemini = "https://geminicli.com/docs/"
		kiro   = "https://kiro.dev/docs/"
		vibe   = "https://docs.mistral.ai/vibe/code/"
		opencd = "https://github.com/sst/opencode/blob/v1.19.6/"
		qwen   = "https://qwenlm.github.io/qwen-code-docs/en/users/"
		jsonF  = "json"
		mdF    = "markdown-frontmatter"
		tomlF  = "toml"
		mdText = "markdown"
	)
	agents := []struct {
		id, version string
		trust       bool
		cells       [5]cell
	}{
		{"claude-code", "2.1.311", false, [5]cell{
			supported(jsonF, []string{claude + "hooks"}, ".claude/settings.json"),
			supported(mdF, []string{claude + "sub-agents"}, ".claude/agents/<name>.md"),
			supported(mdF, []string{claude + "skills"}, ".claude/skills/<name>/SKILL.md"),
			supported(jsonF, []string{claude + "mcp"}, ".mcp.json"),
			supported(mdText, []string{claude + "memory"}, "CLAUDE.md", ".claude/CLAUDE.md", "AGENTS.md"),
		}},
		{"codex-cli", "0.166.0", true, [5]cell{
			supported(jsonF, []string{codex + "hooks.md"}, ".codex/hooks.json"),
			supported(tomlF, []string{codex + "agent-configuration/subagents"}, ".codex/agents/<name>.toml"),
			supported(mdF, []string{codex + "build-skills"}, ".agents/skills/<name>/SKILL.md"),
			supported(tomlF, []string{codex + "config-file/config-reference"}, ".codex/config.toml"),
			supported(mdText, []string{codex + "agent-configuration/agents-md"}, "AGENTS.md", "AGENTS.override.md"),
		}},
		{"factory-droid", "1.17.2", false, [5]cell{
			supported(jsonF, []string{droid + "reference/hooks-reference"}, ".factory/hooks.json"),
			supported(mdF, []string{droid + "cli/configuration/custom-droids"}, ".factory/droids/<name>.md"),
			supported(mdF, []string{droid + "cli/configuration/skills"}, ".factory/skills/<name>/SKILL.md", ".agents/skills/<name>/SKILL.md"),
			supported(jsonF, []string{droid + "cli/configuration/mcp"}, ".factory/mcp.json"),
			supported(mdText, []string{droid + "cli/configuration/agents-md"}, "AGENTS.md", "CLAUDE.md", ".factory/AGENTS.md", ".agents/AGENTS.md", ".agent/AGENTS.md"),
		}},
		{"gemini-cli", "0.70.0", true, [5]cell{
			supported(jsonF, []string{gemini + "hooks/", gemini + "hooks/reference/", gemini + "tools/file-system/"}, ".gemini/settings.json"),
			supported(mdF, []string{gemini + "core/subagents/"}, ".gemini/agents/<name>.md"),
			supported(mdF, []string{gemini + "cli/skills/"}, ".gemini/skills/<name>/SKILL.md", ".agents/skills/<name>/SKILL.md"),
			supported(jsonF, []string{gemini + "tools/mcp-server/"}, ".gemini/settings.json"),
			supported(mdText, []string{gemini + "cli/gemini-md/"}, "GEMINI.md"),
		}},
		{"kiro-cli", "3.5.0", true, [5]cell{
			supported(jsonF, []string{kiro + "hooks/"}, ".kiro/hooks/<name>.json"),
			supported(jsonF, []string{kiro + "configuration/"}, ".kiro/agents/<name>.json", ".kiro/agents/<name>.md"),
			supported(mdF, []string{kiro + "skills/"}, ".kiro/skills/<name>/SKILL.md"),
			supported(jsonF, []string{kiro + "mcp/configuration/"}, ".kiro/settings/mcp.json"),
			supported(mdText, []string{kiro + "configuration/"}, ".kiro/steering/<name>.md"),
		}},
		{"mistral-vibe", "3.1.4", true, [5]cell{
			supported(tomlF, []string{vibe + "cli/hooks"}, ".vibe/hooks.toml"),
			supported(tomlF, []string{vibe + "cli/configuration-reference"}, ".vibe/agents/<name>.toml"),
			supported(mdF, []string{vibe + "cli/skills"}, ".vibe/skills/<name>/SKILL.md", ".agents/skills/<name>/SKILL.md"),
			not(Unverified, "the documentation places MCP servers in the user's config.toml and does not say that the project's .vibe/config.toml accepts mcp_servers"),
			supported(mdText, []string{vibe + "cli/configuration"}, "AGENTS.md"),
		}},
		{"opencode", "1.19.6", false, [5]cell{
			not(Unsupported, "hooks exist only as code plugins (.opencode/plugins), not as a declarative entry a template could write"),
			supported(mdF, []string{opencd + "packages/opencode/src/config/agent.ts", opencd + "packages/opencode/src/config/paths.ts"}, ".opencode/agents/<name>.md", ".opencode/agent/<name>.md"),
			supported(mdF, []string{opencd + ".opencode/skills", opencd + "packages/opencode/src/config/paths.ts"}, ".opencode/skills/<name>/SKILL.md", ".agents/skills/<name>/SKILL.md", ".claude/skills/<name>/SKILL.md"),
			supported("jsonc-or-json", []string{opencd + "packages/core/src/v1/config/mcp.ts", opencd + "packages/opencode/src/config/variable.ts"}, "opencode.json", "opencode.jsonc"),
			supported(mdText, []string{opencd + "packages/core/src/v1/config/config.ts"}, "AGENTS.md"),
		}},
		{"qwen-code", "0.28.4", true, [5]cell{
			supported(jsonF, []string{qwen + "features/hooks/"}, ".qwen/settings.json"),
			supported(mdF, []string{qwen + "features/sub-agents/"}, ".qwen/agents/<name>.md"),
			supported(mdF, []string{qwen + "features/skills/"}, ".qwen/skills/<name>/SKILL.md", ".agents/skills/<name>/SKILL.md"),
			supported(jsonF, []string{qwen + "features/mcp/", qwen + "configuration/settings/"}, ".qwen/settings.json"),
			supported(mdText, []string{qwen + "features/memory/"}, "QWEN.md", "AGENTS.md"),
		}},
	}
	var entries []MatrixEntry
	for _, a := range agents {
		for i, c := range a.cells {
			e := MatrixEntry{
				Agent: a.id, Kind: Kinds[i], Status: c.status, Locations: nonNil(c.locations), Format: c.format,
				Readable: c.format == jsonF || c.format == mdF, Sources: c.sources,
				VersionVerified: a.version, VerifiedOn: VerifiedOn,
			}
			// Project layers load only after the agent's own trust step;
			// instruction files are not among them (research R-01).
			e.TrustRequired = a.trust && c.status == Supported && Kinds[i] != Instructions
			entries = append(entries, e)
		}
	}
	return entries
}()

// Matrix returns a copy of the 40 matrix entries.
func Matrix() []MatrixEntry {
	out := make([]MatrixEntry, len(matrix))
	for i, e := range matrix {
		e.Locations = slices.Clone(e.Locations)
		e.Sources = slices.Clone(e.Sources)
		out[i] = e
	}
	return out
}

// MatrixAgents returns the matrix's agents in catalog order.
func MatrixAgents() []string {
	var agents []string
	for _, e := range matrix {
		if !slices.Contains(agents, e.Agent) {
			agents = append(agents, e.Agent)
		}
	}
	return agents
}

// KnownAgent reports whether id is one of the matrix's agents.
func KnownAgent(id string) bool { return slices.Contains(MatrixAgents(), id) }

func entry(agent string, kind Kind) (MatrixEntry, bool) {
	for _, e := range matrix {
		if e.Agent == agent && e.Kind == kind {
			return e, true
		}
	}
	return MatrixEntry{}, false
}

func agentIndex(agent string) int { return slices.Index(MatrixAgents(), agent) }
