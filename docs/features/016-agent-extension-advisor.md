# 016 · Agent Extension Advisor

**English** · [Español](016-agent-extension-advisor.es.md)

**`ai-dev advise [--format text|json] [--kind KIND] [--agent ID] [--ask ID]`** reads the project and recommends extensions for its coding agents: hooks, subagents, skills, MCP servers and instruction files. Each recommendation names the signals that triggered it (a file and line, a manifest, the Git hosting), its priority, and whether it is `missing`, `present` or `unknown`. The agents are those of the project configuration (011), or the built-in assignment (claude-code and codex-cli); `--agent` names one catalog agent whatever the configuration says. The complete contract is in [`specs/016-agent-extension-advisor/contracts/advise.md`](../../specs/016-agent-extension-advisor/contracts/advise.md).

- **Capability matrix (`advise capabilities`):** for each of the eight catalog agents and each kind, whether it is `supported`, `unsupported` or `unverified`, the project location and format the agent reads, the official source and the agent version it was verified against. Every agent supports skills and instruction files. Two exceptions: OpenCode has no project hook in its configuration, and Mistral Vibe's MCP configuration is unverified. Formats ai-dev cannot parse strictly with the standard library (TOML, JSONC) make the inventory `unknown`, and additions to such files are refused.
- **The eight rules (`advise-rules/1`):**

  | Rule | Kind | When | Priority |
  |---|---|---|---|
  | `guard-authority-files` | hook | always: refuses the agent's file-editing tools on `workflow-state.json`, `.ai-dev/agents.json` and `.ai-dev/config.json` | high |
  | `review-subagent` | subagent | the constitution says "cross-agent review" | high |
  | `format-on-edit` | hook | a Go, Rust, Ruff or Prettier project: runs the formatter after each edit | medium |
  | `tests-skill` | skill | a Go, Rust or Node project: tells the agent to run the tests before reporting work as done | medium |
  | `speckit-skills` | skill | the project uses Spec Kit: adopt Spec Kit's own integration, which ai-dev does not install | medium |
  | `instructions-file` | instructions | always: the ai-dev workflow, that Human Gates are the developer's, and the format and test commands | medium |
  | `commit-message-skill` | skill | a Git repository: check each message with `ai-dev git commit validate` | low |
  | `hosting-mcp` | mcp-server | the remote is on GitHub: GitHub's remote MCP server, for the agents that support it; GitLab and Bitbucket get advice only | low |

  Templates take only closed parameters, copy no project text, and add no option that relaxes an agent's permissions. The GitHub server is the official hosted one, with its source cited; nothing is fetched unpinned and nothing auto-accepts. Of a remote URL only the hosting is derived (`github`, `gitlab`, `bitbucket` or `other`): the URL and any credential in it are never shown or stored.
- **Plan and apply:** `advise plan --select RULE/AGENT … --output FILE` writes a canonical plan outside the project, under the same location rules as `init plan --output` (`unsafe_output_path`, `output_exists`). It holds the full content of every file, what each one runs, the variables to set, and its digest. `advise apply --plan FILE --confirm-plan sha256:DIGEST` checks the plan and the digest, validates every target before writing any, and writes each file atomically without following symbolic links, never inside `.git`, and stages nothing. A target that changed since the plan is `stale`; a re-apply completes only targets still in their planned state. A plan applies only in the directory it was made in (`project_mismatch`), and before writing apply plans the selection again: a target the built-in rules would not produce for the project now is `stale` with `not_reproduced`, so a plan file from elsewhere cannot write anything else.

  | Outcome | Exit code |
  |---|---|
  | `report_produced`, `plan_written`, `applied`, `already_applied`, `partially_applied` (completed) | 0 |
  | `configuration_invalid`; `selection_refused`; `digest_mismatch`, `plan_modified`, `plan_invalid`, `project_mismatch`, `stale`, `unsafe_target`, `platform_unsupported`; an `--ask` agent that fails | 1 |
  | usage error; `output_exists`, `unsafe_output_path`, `output_failed`; `partially_applied` interrupted by a write failure; `write_failed` before any file was written | 2 |

- **What `--ask` sends:** after the report, `--ask ID` runs that agent through the same execution as `agent run`, with a fixed instruction that contains no project text: suggest extensions for this repository, and change, install or run nothing. Its answer follows the line "Agent opinion (…): suggestions only, not evidence; ai-dev does not check what the agent does." `--ask` works only with `--format text`.
- **Trust and permissions:** a created hook or MCP entry runs with your permissions, every time the agent triggers it. Read the plan before you confirm its digest. The authority-files hook guards the agent's edit tools; it is not a guarantee and does not cover shell commands the agent runs. An agent asked with `--ask` acts under its own sandbox; ai-dev does not check what it does.
- **In the cockpit:** the Advisor area, between Repository and Help, shows the same report. Its actions plan, apply and ask after the usual review and confirmation; the digest is typed, never filled in.
