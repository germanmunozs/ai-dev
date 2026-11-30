package advise

import (
	"bytes"
	_ "embed"
	"strings"
)

// The fixed texts of research R-03. Their only parameters are the values of
// the closed formatter and test tables below (F016-FR-019).
var (
	//go:embed templates/reviewer.md
	reviewerText string
	//go:embed templates/run-tests.md
	runTestsText string
	//go:embed templates/commit-message.md
	commitMessageText string
	//go:embed templates/agents.md
	agentsText string
)

// Part is one target of a template: a file created whole, or additions to
// a JSON file (created from {} when it does not exist), or a TOML block
// appended to a file only templates create.
type Part struct {
	Path       string
	Create     string
	Adds       []JSONAdd
	TOMLAppend string
	// IfAbsent parts are planned only when the file does not exist, such
	// as the AGENTS.md a CLAUDE.md imports (research R-03).
	IfAbsent bool
	Executes []string
	EnvRefs  []string
}

// JSONAdd adds Value at Container: as the new member Member, or appended to
// the array there when Member is empty (research R-09).
type JSONAdd struct {
	Container []string
	Member    string
	Value     string
}

// tool is one entry of the formatter or test table: the signal that
// selects it, the command, and the texts whose presence in an existing hook
// command means it is already there.
type tool struct {
	signal  string
	command string
	marks   []string
}

var formatters = []tool{
	{"manifest.go", "go fmt ./...", []string{"gofmt", "go fmt"}},
	{"manifest.rust", "cargo fmt", []string{"cargo fmt"}},
	{"config.ruff", "ruff format", []string{"ruff format"}},
	{"config.prettier", "npx --no-install prettier --write .", []string{"prettier"}},
}

var testers = []tool{
	{"manifest.go", "go test ./...", nil},
	{"manifest.rust", "cargo test", nil},
	{"manifest.node", "npm test", nil},
}

// params are the closed-table values a project selects.
type params struct {
	formatters []tool
	testers    []tool
}

func selectTools(table []tool, signals []Signal) []tool {
	var out []tool
	for _, t := range table {
		for _, s := range signals {
			if s.ID == t.signal {
				out = append(out, t)
				break
			}
		}
	}
	return out
}

// hookForm is where and how an agent declares hooks, from its hook
// documentation (research R-01, R-03; the pages are in the matrix sources).
type hookForm struct {
	path      string
	container []string // the members above the event names
	pre, post string
	matcher   string // the agent's file-editing tools
	toml      bool
}

var hookForms = map[string]hookForm{
	// code.claude.com/docs/en/hooks: Edit and Write, tool_input.file_path.
	"claude-code": {".claude/settings.json", []string{"hooks"}, "PreToolUse", "PostToolUse", "Edit|Write", false},
	// learn.chatgpt.com/docs/hooks.md: edits arrive as apply_patch, with
	// the patch in tool_input.command.
	"codex-cli": {".codex/hooks.json", []string{"hooks"}, "PreToolUse", "PostToolUse", "apply_patch", false},
	// docs.factory.com/reference/hooks-reference: Create, Edit and
	// ApplyPatch; events at the top level of hooks.json.
	"factory-droid": {".factory/hooks.json", nil, "PreToolUse", "PostToolUse", "Create|Edit|ApplyPatch", false},
	// geminicli.com/docs/hooks/ and /docs/tools/file-system/: BeforeTool
	// and AfterTool; write_file and replace, both with file_path.
	"gemini-cli": {".gemini/settings.json", []string{"hooks"}, "BeforeTool", "AfterTool", "write_file|replace", false},
	// qwenlm.github.io/qwen-code-docs/en/users/features/hooks/: the
	// matcher example (write_file|edit).
	"qwen-code": {".qwen/settings.json", []string{"hooks"}, "PreToolUse", "PostToolUse", "write_file|edit", false},
	// docs.mistral.ai/vibe/code/cli/hooks: [[hooks]] with type and match;
	// the page's own match example is re:edit|write_file.
	"mistral-vibe": {".vibe/hooks.toml", nil, "pre_tool", "post_tool", "re:edit|write_file", true},
}

// guardPattern matches a tool input that names a human-authority file, as a
// file path member or as a patch's file line (research R-03).
const guardPattern = `("(file_path|filePath|path)"[[:space:]]*:[[:space:]]*"[^"]*|\*\*\* (Add|Update|Delete) File: [^"\\]*)(workflow-state\.json|\.ai-dev/(agents|config)\.json)`

const guardReason = "ai-dev-guard: this is a human-authority file; the developer changes it with ai-dev, not through an agent edit"

// guardCommand refuses with exit 2 and the reason on stderr, which every
// agent but Mistral Vibe documents as a block; Vibe blocks through a deny
// decision on stdout. Neither form ever outputs an approval.
func guardCommand(vibe bool) string {
	if vibe {
		return `grep -qE '` + guardPattern + `' && { echo '{"decision":"deny","reason":"` + guardReason + `"}'; exit 0; }; exit 0`
	}
	return `grep -qE '` + guardPattern + `' && { echo '` + guardReason + `' >&2; exit 2; }; exit 0`
}

func jsonText(v any) string { return strings.TrimSuffix(string(canonical(v)), "\n") }

type hookEntry struct {
	Matcher string        `json:"matcher"`
	Hooks   []hookCommand `json:"hooks"`
}

type hookCommand struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

func hookParts(agent, name, event string, commands []string) []Part {
	form, ok := hookForms[agent]
	if !ok || len(commands) == 0 {
		return nil
	}
	part := Part{Path: form.path, Executes: commands}
	for i, command := range commands {
		if form.toml {
			hookName := name
			if len(commands) > 1 {
				hookName = name + "-" + string(rune('1'+i))
			}
			part.TOMLAppend += "[[hooks]]\nname = \"" + hookName + "\"\ntype = \"" + event + "\"\nmatch = \"" + form.matcher +
				"\"\ncommand = '''" + command + "'''\n"
			continue
		}
		container := append(append([]string(nil), form.container...), event)
		part.Adds = append(part.Adds, JSONAdd{Container: container, Value: jsonText(hookEntry{form.matcher, []hookCommand{{"command", command}}})})
	}
	return []Part{part}
}

func guardTemplate(agent string, _ params) []Part {
	form, ok := hookForms[agent]
	if !ok {
		return nil
	}
	return hookParts(agent, "ai-dev-guard", form.pre, []string{guardCommand(form.toml)})
}

func formatTemplate(agent string, p params) []Part {
	form, ok := hookForms[agent]
	if !ok {
		return nil
	}
	var commands []string
	for _, f := range p.formatters {
		commands = append(commands, f.command)
	}
	return hookParts(agent, "ai-dev-format", form.post, commands)
}

const reviewerName = "ai-dev-reviewer"

const reviewerDescription = "Reviews the current feature against its specification, plan, tasks and constitution, and reports findings. Changes nothing."

// reviewerTemplate sets each agent's most restrictive documented setting
// (research R-03). Codex documents no read-only agent setting: its agent
// gets the instruction and shell_tool = false. Kiro and Mistral Vibe have no
// verified agent format, so they get no template.
func reviewerTemplate(agent string, _ params) []Part {
	md := func(path, front string) []Part {
		return []Part{{Path: path, Create: "---\n" + front + "---\n\n" + reviewerText}}
	}
	nameDesc := "name: " + reviewerName + "\ndescription: " + reviewerDescription + "\n"
	switch agent {
	case "claude-code":
		return md(".claude/agents/ai-dev-reviewer.md", nameDesc+"tools: Read, Grep, Glob\n")
	case "codex-cli":
		return []Part{{Path: ".codex/agents/ai-dev-reviewer.toml", Create: "name = \"" + reviewerName + "\"\ndescription = \"" + reviewerDescription +
			"\"\ndeveloper_instructions = '''\n" + reviewerText + "'''\n\n[features]\nshell_tool = false\n"}}
	case "factory-droid":
		return md(".factory/droids/ai-dev-reviewer.md", nameDesc+"model: inherit\ntools: read-only\n")
	case "gemini-cli":
		return md(".gemini/agents/ai-dev-reviewer.md", nameDesc+"kind: local\ntools:\n  - read_file\n  - grep_search\n")
	case "qwen-code":
		return md(".qwen/agents/ai-dev-reviewer.md", nameDesc+"approvalMode: plan\n")
	case "opencode":
		return md(".opencode/agents/ai-dev-reviewer.md", "description: "+reviewerDescription+"\nmode: subagent\npermission:\n  edit: deny\n  bash: deny\n")
	}
	return nil
}

// skillDir is the first skill location of the agent's matrix entry (R-01).
func skillDir(agent string) string {
	e, _ := entry(agent, Skill)
	if e.Status != Supported {
		return ""
	}
	dir, _, _ := strings.Cut(e.Locations[0], "<name>")
	return dir
}

func skillPart(agent, name, description, body string) []Part {
	dir := skillDir(agent)
	if dir == "" {
		return nil
	}
	return []Part{{Path: dir + name + "/SKILL.md", Create: "---\nname: " + name + "\ndescription: " + description + "\n---\n\n" + body}}
}

func testsTemplate(agent string, p params) []Part {
	var lines []string
	for _, t := range p.testers {
		lines = append(lines, "    "+t.command)
	}
	if len(lines) == 0 {
		return nil
	}
	body := strings.Replace(runTestsText, "{{TEST_COMMANDS}}", strings.Join(lines, "\n"), 1)
	return skillPart(agent, "ai-dev-run-tests", "Run the project's tests before reporting work as done.", body)
}

func commitTemplate(agent string, _ params) []Part {
	return skillPart(agent, "ai-dev-commit-message", "Check a commit message with ai-dev before committing.", commitMessageText)
}

// GitHubMCPURL is GitHub's remote MCP server (research R-03).
const GitHubMCPURL = "https://api.githubcopilot.com/mcp/"

// thirdPartyServer is a third-party MCP server a template may name, with
// its official source and the version verified (F016-FR-011).
type thirdPartyServer struct {
	URL, Source, Version, VerifiedOn string
}

// GitHub's remote server is hosted, so there is no client package to pin;
// its version is the hosted endpoint as verified on VerifiedOn.
var thirdPartyServers = []thirdPartyServer{
	{URL: GitHubMCPURL, Source: "https://github.com/github/github-mcp-server", Version: "hosted remote server", VerifiedOn: VerifiedOn},
}

// GitHubTokenVariable is the variable the GitHub entry references; its
// value is never written (F016-FR-020).
const GitHubTokenVariable = "GITHUB_PERSONAL_ACCESS_TOKEN"

// githubTemplate is the remote GitHub entry in each agent's documented form,
// only for agents whose documentation shows variable expansion in headers
// (owner decision 4). Gemini CLI documents expansion only in env, as Qwen
// Code does, so both get advice only.
func githubTemplate(agent string, _ params) []Part {
	executes := []string{"remote MCP server " + GitHubMCPURL + " with the Authorization header from $" + GitHubTokenVariable}
	header := func(form string) map[string]string { return map[string]string{"Authorization": "Bearer " + form} }
	add := func(path string, container []string, value any) []Part {
		return []Part{{Path: path, Adds: []JSONAdd{{Container: container, Member: "github", Value: jsonText(value)}},
			Executes: executes, EnvRefs: []string{GitHubTokenVariable}}}
	}
	type httpServer struct {
		Type    string            `json:"type,omitempty"`
		URL     string            `json:"url"`
		Headers map[string]string `json:"headers"`
	}
	braced := "${" + GitHubTokenVariable + "}"
	switch agent {
	case "claude-code": // code.claude.com/docs/en/mcp: ${VAR} in headers
		return add(".mcp.json", []string{"mcpServers"}, httpServer{"http", GitHubMCPURL, header(braced)})
	case "factory-droid": // docs.factory.com/cli/configuration/mcp: ${NAME} in headers
		return add(".factory/mcp.json", []string{"mcpServers"}, httpServer{"http", GitHubMCPURL, header(braced)})
	case "kiro-cli": // kiro.dev/docs/mcp/configuration/: ${VAR} in headers
		return add(".kiro/settings/mcp.json", []string{"mcpServers"}, httpServer{"", GitHubMCPURL, header(braced)})
	case "opencode": // v1.19.6 config/variable.ts: {env:VAR}
		return add("opencode.json", []string{"mcp"}, httpServer{"remote", GitHubMCPURL, header("{env:" + GitHubTokenVariable + "}")})
	case "codex-cli": // config reference: bearer_token_env_var
		return []Part{{Path: ".codex/config.toml", Create: "[mcp_servers.github]\nurl = \"" + GitHubMCPURL + "\"\nbearer_token_env_var = \"" + GitHubTokenVariable + "\"\n",
			Executes: executes, EnvRefs: []string{GitHubTokenVariable}}}
	}
	return nil
}

// instructionsText is AGENTS.md with the format and test commands of the
// closed tables.
func instructionsText(p params) string {
	var b bytes.Buffer
	for _, f := range p.formatters {
		b.WriteString("- Format with `" + f.command + "`.\n")
	}
	for _, t := range p.testers {
		b.WriteString("- Test with `" + t.command + "`.\n")
	}
	return strings.Replace(agentsText, "{{FORMAT_AND_TEST}}", b.String(), 1)
}

// instructionsTemplate writes the agent's first instruction location
// (R-01). Claude Code and Gemini CLI import AGENTS.md, which is created
// beside them when it does not exist.
func instructionsTemplate(agent string, p params) []Part {
	full := instructionsText(p)
	agents := Part{Path: "AGENTS.md", Create: full, IfAbsent: true}
	switch agent {
	case "claude-code":
		return []Part{{Path: "CLAUDE.md", Create: "@AGENTS.md\n"}, agents}
	case "gemini-cli":
		return []Part{{Path: "GEMINI.md", Create: "@AGENTS.md\n"}, agents}
	case "kiro-cli":
		return []Part{{Path: ".kiro/steering/ai-dev.md", Create: full}}
	case "qwen-code":
		return []Part{{Path: "QWEN.md", Create: full}}
	case "codex-cli", "factory-droid", "mistral-vibe", "opencode":
		return []Part{{Path: "AGENTS.md", Create: full}}
	}
	return nil
}
