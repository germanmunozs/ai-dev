package advise

import (
	"path"
	"slices"
	"strings"
)

// RulesVersion versions the rule set and its templates; any change to
// either increments it (F016-FR-009).
const RulesVersion = "advise-rules/1"

// rule is one entry of the rule set of research R-03.
type rule struct {
	id        string
	kind      Kind
	action    string
	priority  string
	rationale string
	// trigger returns the evidence, and whether the rule applies.
	trigger func(signals []Signal) ([]Signal, bool)
	// present reports an equivalent extension among the agent's items.
	present func(agent string, items []Existing, p params) bool
	// template returns the parts to create, or nil when the agent has no
	// verified template.
	template func(agent string, p params) []Part
}

func withID(signals []Signal, ids ...string) []Signal {
	var out []Signal
	for _, s := range signals {
		if slices.Contains(ids, s.ID) {
			out = append(out, s)
		}
	}
	return out
}

func always([]Signal) ([]Signal, bool) { return []Signal{}, true }

func onSignals(ids ...string) func([]Signal) ([]Signal, bool) {
	return func(signals []Signal) ([]Signal, bool) {
		evidence := withID(signals, ids...)
		return evidence, len(evidence) > 0
	}
}

// hookCommands returns every hook command of an item, on the given event,
// in either the nested form (hooks.<event>) or Droid's top-level form.
func hookCommands(item Existing, event string) []string {
	var out []string
	for _, events := range []*node{item.doc.member("hooks"), item.doc} {
		groups := events.member(event)
		if groups == nil || groups.kind != 'a' {
			continue
		}
		for _, group := range groups.items {
			handlers := group.member("hooks")
			if handlers == nil || handlers.kind != 'a' {
				continue
			}
			for _, h := range handlers.items {
				if c := h.member("command"); c != nil && c.kind == 's' {
					out = append(out, c.str)
				}
			}
		}
	}
	return out
}

func anyCommandContains(items []Existing, event string, marks []string) bool {
	for _, item := range items {
		for _, command := range hookCommands(item, event) {
			for _, mark := range marks {
				if strings.Contains(command, mark) {
					return true
				}
			}
		}
	}
	return false
}

func itemBase(item Existing) string {
	if strings.HasSuffix(item.Path, "/SKILL.md") {
		return path.Base(path.Dir(item.Path))
	}
	return strings.TrimSuffix(path.Base(item.Path), path.Ext(item.Path))
}

func skillPresent(name string) func(string, []Existing, params) bool {
	return func(_ string, items []Existing, _ params) bool {
		for _, item := range items {
			if itemBase(item) == name {
				return true
			}
		}
		return false
	}
}

var hostingServerNames = []string{"github", "gitlab", "atlassian"}

var rules = []rule{
	{
		id: "guard-authority-files", kind: Hook, action: "create", priority: "high",
		rationale: "ai-dev's human-authority files (workflow-state.json, .ai-dev/agents.json, .ai-dev/config.json) record decisions only the developer may make. " +
			"This hook refuses the agent's file-editing tools on them. It is a guard, not a guarantee: it does not cover shell commands the agent runs.",
		trigger: always,
		present: func(agent string, items []Existing, _ params) bool {
			form := hookForms[agent]
			return anyCommandContains(items, form.pre, []string{"ai-dev-guard"})
		},
		template: guardTemplate,
	},
	{
		id: "review-subagent", kind: Subagent, action: "create", priority: "high",
		rationale: "The constitution requires cross-agent review. A read-only reviewer subagent reports findings against the spec, plan, tasks and constitution, and records the implementing and reviewing agents.",
		trigger:   onSignals("constitution.cross_agent_review"),
		present: func(_ string, items []Existing, _ params) bool {
			for _, item := range items {
				if strings.Contains(strings.ToLower(itemBase(item)), "review") {
					return true
				}
			}
			return false
		},
		template: reviewerTemplate,
	},
	{
		id: "format-on-edit", kind: Hook, action: "create", priority: "medium",
		rationale: "The project has a formatter for its language. A hook after each agent edit runs it, so edits arrive formatted.",
		trigger:   onSignals("manifest.go", "manifest.rust", "config.ruff", "config.prettier"),
		present: func(agent string, items []Existing, p params) bool {
			form := hookForms[agent]
			for _, f := range p.formatters {
				if !anyCommandContains(items, form.post, f.marks) {
					return false
				}
			}
			return len(p.formatters) > 0
		},
		template: formatTemplate,
	},
	{
		id: "tests-skill", kind: Skill, action: "create", priority: "medium",
		rationale: "The project has a test command. A skill tells the agent to run it before it reports work as done; the skill runs nothing itself.",
		trigger:   onSignals("manifest.go", "manifest.rust", "manifest.node"),
		present:   skillPresent("ai-dev-run-tests"),
		template:  testsTemplate,
	},
	{
		id: "commit-message-skill", kind: Skill, action: "create", priority: "low",
		rationale: "The project is a Git repository. A skill tells the agent to check each commit message with ai-dev git commit validate before committing.",
		trigger:   onSignals("git.repository"),
		present:   skillPresent("ai-dev-commit-message"),
		template:  commitTemplate,
	},
	{
		id: "speckit-skills", kind: Skill, action: "adopt", priority: "medium",
		rationale: "The project uses Spec Kit. Its skills for this agent are installed with Spec Kit's own integration for the agent, not by ai-dev.",
		trigger:   onSignals("speckit"),
		present: func(_ string, items []Existing, _ params) bool {
			for _, item := range items {
				if strings.HasPrefix(itemBase(item), "speckit-") {
					return true
				}
			}
			return false
		},
	},
	{
		id: "hosting-mcp", kind: MCPServer, action: "create", priority: "low",
		rationale: "The project's Git remote is hosted on a service with an MCP server, which lets the agent read issues, pull requests and code review there.",
		trigger: func(signals []Signal) ([]Signal, bool) {
			// One recommendation per agent: the first known hosting, in
			// the order github, gitlab, bitbucket.
			for _, hosting := range []string{"github", "gitlab", "bitbucket"} {
				var evidence []Signal
				for _, s := range withID(signals, "git.hosting") {
					if s.Value == hosting {
						evidence = append(evidence, s)
					}
				}
				if len(evidence) > 0 {
					return evidence, true
				}
			}
			return nil, false
		},
		present: func(_ string, items []Existing, _ params) bool {
			for _, item := range items {
				for _, servers := range []*node{item.doc.member("mcpServers"), item.doc.member("mcp")} {
					if servers == nil || servers.kind != 'o' {
						continue
					}
					for i, name := range servers.keys {
						if slices.Contains(hostingServerNames, strings.ToLower(name)) || servers.vals[i].member("url").isString(GitHubMCPURL) {
							return true
						}
					}
				}
			}
			return false
		},
		template: githubTemplate,
	},
	{
		id: "instructions-file", kind: Instructions, action: "create", priority: "medium",
		rationale: "A project instruction file tells every agent the ai-dev workflow, that Human Gates are the developer's, and the format and test commands.",
		trigger:   always,
		present:   func(_ string, items []Existing, _ params) bool { return len(items) > 0 },
		template:  instructionsTemplate,
	},
}

// The hosting advice for services whose entries are not created (R-03).
var hostingAdvice = map[string]string{
	"gitlab":    "GitLab's MCP server is documented at docs.gitlab.com/user/model_context_protocol/mcp_server/; add it with the agent's own MCP setup.",
	"bitbucket": "Atlassian's MCP server is https://mcp.atlassian.com/v2/mcp; add it with the agent's own MCP setup.",
	"github":    "GitHub's remote MCP server is " + GitHubMCPURL + "; this agent documents no variable expansion in headers, so add it with the agent's own MCP setup.",
}
