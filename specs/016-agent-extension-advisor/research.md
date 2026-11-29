# Research: Agent Extension Advisor

**Feature**: 016 | **Date**: 2026-11-27 | **Plan**: [plan.md](plan.md)

All verification was done on 2026-11-27. No coding agent was run with an instruction (F016-FR-002, SC-009). The evidence comes from:
- the vendor's documentation, read on that date;
- `--version` of the three agents installed on the maintainer's machine (Claude Code 2.1.311, Codex CLI 0.166.0, Gemini CLI 0.70.0), with no instruction;
- the agent's public source at the catalog's version, when the documentation describes another version (OpenCode, R-01);
- the npm registry and GitHub releases, read for the latest published version, without installing anything.

The evidence policy is 013's (013 research R-01): a kind is `supported` only with an official source for its location and format; when the source is silent, it is `unverified`, which counts as not supported (F016-FR-004).

## R-01: Capability matrix

**Decision:** the matrix below, built into ai-dev as data. "Version" is the catalog's verified version (013 R-05); the latest published version on 2026-11-27 is in brackets when it differs. Every location is relative to the project root.

| Agent | `hook` | `subagent` | `skill` | `mcp-server` | `instructions` |
|---|---|---|---|---|---|
| `claude-code` 2.1.311 [2.1.332] | supported: `.claude/settings.json`, key `hooks`, JSON | supported: `.claude/agents/<name>.md`, Markdown with frontmatter | supported: `.claude/skills/<name>/SKILL.md` | supported: `.mcp.json`, key `mcpServers`, JSON | supported: `CLAUDE.md` or `.claude/CLAUDE.md`; `AGENTS.md` is read in place of `CLAUDE.md` |
| `codex-cli` 0.166.0 [0.172.0] | supported: `.codex/hooks.json`, key `hooks`, JSON | supported: `.codex/agents/<name>.toml`, TOML | supported: `.agents/skills/<name>/SKILL.md` | supported: `.codex/config.toml`, table `mcp_servers.<id>`, TOML | supported: `AGENTS.md` (and `AGENTS.override.md`) |
| `factory-droid` 1.17.2 [1.21.1] | supported: `.factory/hooks.json`, event names at the top level, JSON | supported: `.factory/droids/<name>.md`, Markdown with frontmatter | supported: `.factory/skills/<name>/SKILL.md` | supported: `.factory/mcp.json`, key `mcpServers`, JSON | supported: `AGENTS.md` (also `CLAUDE.md`, and the same names under `.factory/`, `.agents/` and `.agent/`) |
| `gemini-cli` 0.70.0 [0.71.1] | supported: `.gemini/settings.json`, key `hooks`, JSON | supported: `.gemini/agents/<name>.md`, Markdown with frontmatter | supported: `.gemini/skills/<name>/SKILL.md` or `.agents/skills/<name>/SKILL.md` | supported: `.gemini/settings.json`, key `mcpServers`, JSON | supported: `GEMINI.md` |
| `kiro-cli` 3.5.0 | supported: `.kiro/hooks/<id>.json`, `version` `v1` with a `hooks` array, JSON | supported: `.kiro/agents/<name>.json` or `.md` | supported: `.kiro/skills/<name>/SKILL.md` | supported: `.kiro/settings/mcp.json`, key `mcpServers`, JSON | supported: `.kiro/steering/<name>.md` |
| `mistral-vibe` 3.1.4 [3.1.5] | supported: `.vibe/hooks.toml`, `[[hooks]]`, TOML | supported: `.vibe/agents/<name>.toml`, TOML | supported: `.vibe/skills/<name>/SKILL.md` or `.agents/skills/<name>/SKILL.md` | **unverified**: the documentation places servers in the user's `config.toml` and does not say that the project's `.vibe/config.toml` accepts `mcp_servers` | supported: `AGENTS.md`, from the working directory up to the trusted root |
| `opencode` 1.19.6 | **unsupported**: hooks exist only as code plugins (`.opencode/plugins`), not as a declarative entry ai-dev could write from a template | supported: `.opencode/agents/<name>.md` (also `agent/`), Markdown with frontmatter `mode: subagent` | supported: `.opencode/skills/<name>/SKILL.md`; also reads `.agents/skills` and `.claude/skills` | supported: `opencode.json` or `opencode.jsonc`, key `mcp.<name>`, `type` `local` or `remote` | supported: `AGENTS.md` |
| `qwen-code` 0.28.4 [0.28.7] | supported: `.qwen/settings.json`, key `hooks`, JSON | supported: `.qwen/agents/<name>.md`, Markdown with frontmatter | supported: `.qwen/skills/<name>/SKILL.md` or `.agents/skills/<name>/SKILL.md` | supported: `.qwen/settings.json`, key `mcpServers`, JSON | supported: `QWEN.md`; `AGENTS.md` is also read |

When a cell lists several locations, the inventory reads all of them, and a template writes to the first one listed. So Gemini, Qwen and Mistral Vibe skills go to their own directory, only Codex uses `.agents/skills`, Claude instructions go to `CLAUDE.md`, and OpenCode subagents to `.opencode/agents/`. The only target several agents share is `AGENTS.md`.

Sources (all read on 2026-11-27):
- **Claude Code:** code.claude.com/docs/en/hooks, /sub-agents, /skills, /mcp and /memory.
- **Codex CLI:**
  - developers.openai.com/codex/config-reference, which redirects to learn.chatgpt.com/docs/config-file/config-reference;
  - learn.chatgpt.com/docs/hooks.md, /agent-configuration/subagents, /build-skills and /agent-configuration/agents-md.
- **Factory Droid:** docs.factory.com/reference/hooks-reference, /cli/configuration/custom-droids, /cli/configuration/mcp and /cli/configuration/agents-md. docs.factory.ai redirects there.
- **Gemini CLI:** geminicli.com/docs/hooks/, /core/subagents/, /cli/skills/, /tools/mcp-server/ and /cli/gemini-md/.
- **Kiro CLI:** kiro.dev/docs/configuration/, /hooks/, /skills/ and /mcp/configuration/.
- **Mistral Vibe:** docs.mistral.ai/vibe/code/cli/hooks, /skills, /mcp-servers, /configuration and /configuration-reference, and /vibe/code/safety-approvals-permissions.
- **OpenCode:**
  - opencode.ai/docs/config/, /agents/, /mcp-servers/ and /skills/;
  - the v1.19.6 source: `packages/core/src/v1/config/mcp.ts`, `packages/core/src/v1/config/config.ts`, `packages/opencode/src/config/{paths,agent,variable}.ts`, and the repository's own `.opencode/skills/*/SKILL.md`.
- **Qwen Code:** qwenlm.github.io/qwen-code-docs/en/users/features/hooks/, /skills/, /sub-agents/, /mcp/ and /memory/, and /users/configuration/settings/.

Findings that shape the design:
- **OpenCode's website documents version 2.** It uses `mcp.servers`, `agents` and `permissions`, but the published release, and the catalog's version, is 1.19.6, whose source reads `mcp.<name>`, `agent` and `permission`. The matrix and the templates follow the 1.19.6 source, which 013's evidence policy accepts. Moving to version 2 is catalog maintenance (spec Assumptions).
- **Project layers load only after trust.** Codex, Gemini, Kiro, Mistral Vibe and Qwen load project hooks, skills or configuration only when the user trusts the folder; Codex and Qwen also ask the user to review each new or changed hook. This is the agents' own control, so ai-dev neither bypasses it nor relies on it. The text report says, per agent, that a created extension takes effect only after the agent's own trust step.
- **Options that relax approvals exist in every agent's formats.** F016-FR-011 forbids them in templates, and F016-FR-008 reports them when found (R-05):
  - Claude Code: `permissionMode`, skill `allowed-tools`, a hook decision `allow`;
  - Codex: `PermissionRequest` hooks that answer `allow`;
  - Droid: `permissionDecision: allow`;
  - Gemini and Qwen: `trust: true` on an MCP server;
  - Kiro: `autoApprove`;
  - Mistral Vibe: tool `permission = "always"`;
  - OpenCode: `permission` values `allow`;
  - Qwen: subagent `approvalMode` `auto-edit` or `yolo`, and skill `allowedTools`.
- **A Qwen subagent defaults to `auto-edit`.** It gets that mode under a default-mode parent in a trusted folder. Every subagent template therefore states its most restrictive documented mode or tool set explicitly (R-03).

**Alternatives considered:** marking an agent `supported` from community guides, search excerpts or older documentation was rejected by the evidence policy. Search excerpts were used only to find pages, which were then read.

## R-02: Formats ai-dev can read strictly

**Decision:** only JSON is parsed as a structured format, with the standard library's `encoding/json` decoder. The decoder is used with the duplicate-member and exact-name checks already used for Workflow State records (`gate.objectMembers`); the same rules are reimplemented locally, so no import of `gate` is needed. Everything else is handled as follows:
- **Markdown with frontmatter** (subagents, skills): presence is decided by the file's path and name. The frontmatter is read only for the unsafe-field checks of R-05, with a restricted reader. That reader accepts the opening `---` on the first line, top-level `key: scalar` lines and a closing `---`, within 64 KiB. Anything else (nesting, lists, anchors, multi-line scalars) makes that file's status `unknown` with reason `frontmatter_unparsed`.
- **TOML** (Codex `config.toml` and agents, Mistral Vibe hooks and agents) and **JSONC** (`opencode.jsonc`): not parsed. An existing file of these formats has status `unknown` with reason `format_unsupported`. A plan may **create** such a file when it does not exist, because the content is the template's, but it may never **add** to one (F016-FR-023, Clarification 2026-11-27). `opencode.json` is JSON and is parsed.
- **Instruction files** (`AGENTS.md`, `CLAUDE.md`, ...): presence only. Their content is never read.

**Rationale:** the constraint of no new dependency (spec Assumptions; constitution III). A TOML or YAML parser would be the only reason for one, and adding to such files is a convenience the owner already bounded.

**Alternatives considered:**
- a hand-written TOML subset: rejected, because it is a parser ai-dev would have to keep correct against two vendors' formats;
- a dependency (`BurntSushi/toml`, `gopkg.in/yaml.v3`): rejected under the constraint.

## R-03: Initial rule set and templates

**Decision:** eight rules. Each recommendation is one rule for one target agent, with the identifier `<rule>/<agent>` (F016-FR-012). Templates are fixed text in the binary, under `internal/advise/templates/`, embedded with `embed`. Their only parameters come from closed tables (F016-FR-019).

| Rule | Kind, action | Signal | Priority | Template per agent |
|---|---|---|---|---|
| `guard-authority-files` | hook, create | always (ai-dev project or not) | high | A `PreToolUse` hook (Vibe: `pre_tool`) on the agent's file-editing tools. It refuses, with exit 2 and a fixed reason, a tool input naming `workflow-state.json`, `.ai-dev/agents.json` or `.ai-dev/config.json`. The rationale states that it guards the agent's edit tools only, not shell commands (Clarification 2026-11-27) |
| `review-subagent` | subagent, create | `.specify/memory/constitution.md` contains `cross-agent review`, ignoring case (R-06) | high | A read-only reviewer named `ai-dev-reviewer`. Its fixed instructions review against the spec, plan, tasks and constitution, report findings, record the implementing and reviewing agents (principle VIII), and change nothing. Each agent's most restrictive documented setting is set explicitly: Claude `tools: Read, Grep, Glob`; Droid `tools: read-only`; Qwen `approvalMode: plan`; OpenCode `mode: subagent` with `permission` `edit: deny` and `bash: deny`; Codex `features.shell_tool = false`. Gemini, Kiro and Vibe get an explicit read-only tool list |
| `format-on-edit` | hook, create | a manifest of a language in the formatter table | medium | A `PostToolUse` hook (Vibe: `post_tool`) on the edit tools that runs the language's formatter from the closed table: `go.mod` → `go fmt ./...`; `Cargo.toml` → `cargo fmt`; `ruff.toml` or `.ruff.toml` → `ruff format`; `.prettierrc`, `.prettierrc.json` or `prettier.config.js` → `npx --no-install prettier --write .` |
| `tests-skill` | skill, create | a manifest in the test table | medium | A skill, `ai-dev-run-tests`, whose fixed instructions tell the agent to run the language's test command before it reports the work done: `go.mod` → `go test ./...`; `Cargo.toml` → `cargo test`; `package.json` → `npm test` |
| `commit-message-skill` | skill, create | the project is a Git repository | low | A skill, `ai-dev-commit-message`, whose fixed instructions tell the agent to check each message with `ai-dev git commit validate --message '<message>'` before committing |
| `speckit-skills` | skill, adopt | `.specify/` exists, and the agent's skill location has no `speckit-*` skill | medium | none. The rationale says to install them with Spec Kit's own integration for that agent. Not selectable (F016-FR-018) |
| `hosting-mcp` | mcp-server, create or adopt | the hosting of R-07 | low | `github` → create GitHub's remote server, `https://api.githubcopilot.com/mcp/`, with an `Authorization` header that references the environment variable `GITHUB_PERSONAL_ACCESS_TOKEN`, in each agent's documented form. Only agents whose documentation shows variable expansion in headers get it (Claude, Codex `bearer_token_env_var`, Droid, Gemini, Kiro, OpenCode `{env:…}`). For Qwen, which documents expansion only in `env`, the action is adopt, not selectable. `gitlab` and `bitbucket` → adopt, citing GitLab's MCP server (docs.gitlab.com/user/model_context_protocol/mcp_server/) and Atlassian's (`https://mcp.atlassian.com/v2/mcp`); not selectable. Third-party warning (F016-FR-012) |
| `instructions-file` | instructions, create | none of the agent's instruction files exists | medium | `AGENTS.md` with fixed text: the ai-dev workflow (`ai-dev workflow guide`), that Human Gates are the developer's, and the language's format and test commands from the tables. Claude gets `CLAUDE.md` holding `@AGENTS.md`; Gemini gets `GEMINI.md` holding `@AGENTS.md`; Kiro gets `.kiro/steering/ai-dev.md` with the same text. One `AGENTS.md` serves every agent that reads it. Claude, Gemini and Kiro's templates also create `AGENTS.md` when it does not exist, so the `@AGENTS.md` reference resolves |

Rules for the template content:
- **Edit-tool names and hook input fields** come from each agent's documentation. Claude: `Edit|Write`, `tool_input.file_path`. Codex: `apply_patch`, patch text with `*** Update File:`. Droid: `Edit|Create|ApplyPatch`. Qwen: `edit|write_file`. Vibe: `re:edit|write_file`.
  - The task that writes the templates must cite the page for each name, and the same holds for Gemini.
  - An agent whose edit-tool names are not documented gets neither hook rule. Kiro is the current case. The report says "no verified template for this agent" (status `unknown`).
- **No template** contains an option that accepts or approves (F016-FR-011, F016-FR-020). In particular it never contains `-y` or `--yes` for `npx`, `trust: true`, `autoApprove`, `allowed-tools` or `allowedTools`, `permissionMode`, `approvalMode` other than `plan`, `permission = "always"`, or a hook that outputs `allow`.
- **Hook commands** are POSIX `sh -c` strings built only from table values. They read the tool input on standard input and use only `grep -E`, with no `jq`.
- **Presence**, so a rule reports `present` and not `missing`:
  - a hook: an entry on the same event whose command contains the formatter's executable name, or the guard's marker `ai-dev-guard`;
  - a subagent: a definition file whose name contains `review`, ignoring case;
  - a skill: a skill directory of the same name, or for `speckit-skills` any `speckit-*`;
  - an MCP server: an entry whose URL is the hosting's endpoint, or named `github`, `gitlab` or `atlassian`;
  - instructions: any of the agent's instruction files exists.
- **Two rules, one extension.** No two of the eight rules recommend the same extension for the same agent. The evidence merge of the spec's edge case is still implemented and is tested with a rule table that exists only in the test.

**Verified while writing the templates** (T025, 2026-11-27, vendor pages re-read; no agent run). These correct the table above, and the code follows them:
- **Gemini CLI** hooks use the events `BeforeTool` and `AfterTool`, not `PreToolUse` and `PostToolUse`. Its edit tools are `write_file` and `replace`, both with `file_path` (geminicli.com/docs/hooks/, /docs/tools/file-system/), so Gemini gets both hook templates.
- **Gemini CLI does not document variable expansion in MCP headers**: geminicli.com/docs/tools/mcp-server/ documents it only in `env`. Under the evidence policy, `hosting-mcp/gemini-cli` is advice only, like Qwen Code. Five agents get the GitHub entry: Claude Code (`${VAR}`), Codex CLI (`bearer_token_env_var`), Factory Droid (`${NAME}`), Kiro CLI (`${VAR}`) and OpenCode (`{env:VAR}`). This narrows owner decision 4 from six agents to five.
- **Mistral Vibe** blocks a `pre_tool` call with exit 0 and `{"decision":"deny","reason":…}` on stdout; a non-zero exit is a hook failure. Its guard uses that form. Its keys are `name`, `type`, `match` and `command`.
- **Codex CLI** documents no read-only setting for a custom agent: `sandbox_mode` in an agent file does not override the parent. Its reviewer gets the instruction to change nothing and `features.shell_tool = false`; `developer_instructions` is required.
- **Kiro CLI and Mistral Vibe** have no verified format for a read-only reviewer agent, so `review-subagent` reports `no_verified_template` for them.
- **Claude Code** reads `AGENTS.md` when there is no `CLAUDE.md` (code.claude.com/docs/en/memory, from v2.1.277), as the matrix states.
- **Factory Droid** reads project skills from `.factory/skills/` and also `.agents/skills/` (docs.factory.com/cli/configuration/skills).

**Rationale:**
- **Tests as a skill, not as a `Stop` hook:** a `Stop` hook that blocks while tests fail can keep the agent from ever finishing; Claude documents a `stop_hook_active` guard for exactly this loop. A skill gives the same advice without running anything on its own.
- **The formatter and test tables are small and closed,** so F016-FR-019 holds by construction.
- **GitLab and Bitbucket stay advisory:** their servers use OAuth or tokens whose client support varies per agent. Creating entries that would not work is worse than advice.

**Alternatives considered:**
- a `Stop` hook for tests (rejected above);
- a `jq`-based guard (an extra tool the project may not have);
- an ai-dev subcommand as the guard (scope growth: a new command in the agents' tool path);
- GitHub's local server through `docker` or `npx` (needs a pinned image or package and runs code; the remote endpoint needs neither).

## R-04: Project signals and file limits

**Decision:** signals are read only at fixed paths, with no tree walk:
- **Manifests:** `go.mod`, `Cargo.toml`, `package.json`, `pyproject.toml`, `ruff.toml`, `.ruff.toml`, the prettier files of R-03 and `Makefile`. Only their existence is checked.
- **CI:** the presence of `.github/workflows/` or `.gitlab-ci.yml`.
- **Spec Kit:** the presence of `.specify/`, and `.specify/memory/constitution.md`, read for R-06.
- **The agent configuration of 011:** `.ai-dev/agents.json`, read in `app` through `projectconfig.Load`, the read-only parser, which reports `configuration_invalid` with its reasons. The result reaches `advise` as target identifiers and a source (`project_configuration`, `builtin_assignment`, `agent_option` or `configuration_invalid`).
- **The Git hosting:** read as in R-07.
- **Git repository:** `.git` at the project root, a directory or a regular file (a worktree's `gitdir:` file), checked with `Lstat`; a symbolic link does not count. No process is started for it.

The extension inventory reads only the matrix locations of R-01:
- directory listings of the subagent and skill directories, at most 500 entries each, in name order;
- the JSON files.

Limits:

| Item | Limit |
|---|---|
| A JSON file | 1 MiB |
| The constitution | 1 MiB |
| Frontmatter | 64 KiB |
| All reads together | 8 MiB |

Every path is opened through an `os.Root` of the project, with `Lstat` before each read. A symbolic link, a non-regular file or a path outside the root is reported, never followed (F016-FR-007). Over a limit, the item's status is `unknown`, with reason `too_large`.

**Rationale:**
- Fixed paths keep the report deterministic and cheap, and avoid scanning a large repository.
- `os.Root` (Go 1.24 and later) confines every open to the project.

**Alternatives considered:** a tree walk for nested `CLAUDE.md` or `AGENTS.md` files and nested `.agents/skills`. Rejected for this version: the agents load them, but project-root advice does not need them.

## R-05: Unsafe findings (F016-FR-008)

**Decision:** a fixed list of checks over what R-02 can read. Each finding names the agent, the file, the member and a fixed reason; it never quotes a value.

| Agent | Check |
|---|---|
| Claude Code | `permissions.defaultMode` in `acceptEdits`, `bypassPermissions` or `auto`; `enableAllProjectMcpServers: true`; a `PermissionRequest` hook; subagent `permissionMode` other than `default`, `plan` or `dontAsk`; a skill with `allowed-tools` |
| Codex CLI | a `PermissionRequest` hook in `.codex/hooks.json`. `config.toml` is TOML, so its `approval_policy` and `sandbox_mode` are `unknown` |
| Factory Droid | a hook file whose handlers cannot be inspected is not a finding. Only `onFailure` values other than `block` on `PreToolUse` are reported, as a fail-open guard |
| Gemini CLI | `mcpServers.<id>.trust: true` |
| Kiro CLI | a non-empty `autoApprove` |
| OpenCode | any `permission` member whose value is `allow` in `opencode.json`; an agent frontmatter `permission` with `allow` |
| Qwen Code | `mcpServers.<id>.trust: true`; subagent `approvalMode` `auto-edit` or `yolo`, or `permissionMode` `acceptEdits`, `auto` or `bypassPermissions`; a skill with `allowedTools` |
| Mistral Vibe | its files are TOML: `unknown` |

**Rationale:** the checks cover the documented options of R-01 that grant more than the default. What a hook script decides at run time cannot be known statically, so it is not claimed.

**Alternatives considered:** heuristics over hook script text. Rejected, because they would yield false findings.

## R-06: The cross-agent review signal

**Decision:** read `.specify/memory/constitution.md` (R-04 limits) as bytes, and lower-case ASCII letters only. Search for `cross-agent review` with a single space; this keeps the match independent of locale. Report the first matching line, 1-based, as the evidence (file and line). This repository matches at line 85.

**Alternatives considered:** a regular expression allowing line breaks or hyphen variants. Rejected: the owner chose a literal match.

## R-07: Git remotes and hosting

**Decision:**
- Run `git config --get-regexp ^remote\..*\.url$` once, in the project, through the existing `system.Executor`. It is read-only and starts no editor or pager. It is the only process `advise` starts (F016-FR-015).
- Parse each URL in memory. The forms are `scheme://[user[:password]@]host[:port]/…` and the scp-like `[user@]host:path`.
- Map the lower-cased host exactly: `github.com` → `github`; `gitlab.com` → `gitlab`; `bitbucket.org` → `bitbucket`; any other host → `other`.
- The hosting signal names the remote's name, which comes from `remote.<name>.url`, and the hosting. The URL is discarded as soon as it is parsed. No error or report includes the command's output.

**Behavior without Git:** not a repository, `git` missing, or the command failing → no hosting signal. A remote name longer than 64 bytes, or with characters outside `[A-Za-z0-9._-]`, is reported as `remote` without its name.

**Rationale:**
- Reading `.git/config` directly would miss `include`, `includeIf`, `insteadOf` and worktree layouts that Git resolves itself.
- `gitmanager`'s inspection resolves them, but it is a heavy, write-capable package that F016-FR-028 keeps out.

**Alternatives considered:** `git remote -v`, which prints URLs twice, and parsing `.git/config`.

**Tests:** SC-011 uses fixture URLs with `user:password@`, `token@` and `x-access-token:…@`; the report, the plan and every error are checked for their absence.

## R-08: Plan file, digest and location

**Decision:**
- **The file:** `advise plan` writes one JSON document `{"schema_version":"ai-dev.advise-plan/v1","plan_digest":"sha256:<hex>","plan":{…}}`. `plan` is encoded canonically: fixed member order, no insignificant white space, UTF-8, and a final newline after the document.
- **The digest:** the SHA-256 of the canonical bytes of the `plan` value.
- **Apply:**
  - it parses strictly (R-02 rules);
  - it re-encodes `plan` and refuses `plan_modified` unless the re-encoding equals the file's bytes;
  - it recomputes the digest;
  - it refuses `digest_mismatch` unless the digest equals both `plan_digest` and `--confirm-plan`.
- **Location:** the plan output follows `init plan --output` (008) by reusing its check, extracted unchanged into `internal/planoutput`:
  - the parent is resolved physically;
  - the destination must be outside every prohibited area;
  - an existing destination is `output_exists`, and anything else unsafe is `unsafe_output_path`, both exit 2 and before creating anything;
  - the file is created exclusively with mode 0600 and synced, and so is its parent.
- **The prohibited areas** are:
  - the physical project root;
  - when the project is a Git repository, the paths printed by `git rev-parse --path-format=absolute --show-toplevel --git-dir --git-common-dir`, and each linked worktree and its Git directory from `git worktree list --porcelain`. Both are read-only processes that only `plan` and `apply` start.
- **The parent's filesystem check** of 008 (a supported production filesystem) lives in `gitmanager`, so `planoutput.Write` receives it as `CheckParent` (owner adjustment, 2026-11-27).

**Rationale:**
- Byte-exact canonical form makes "modified plan" decidable without a second digest.
- Extracting the existing check keeps one implementation of a security rule, and 008's behavior and tests stay as they are (the regression suite proves it).

**Alternatives considered:**
- calling `gitmanager.WritePlanOutput`: rejected, because it needs a full Git inspection and would bring `gitmanager` into the advisor;
- a copy of the check: rejected, because two copies of a security rule drift.

## R-09: Apply: atomic files, additions and classification

**Decision:** apply works inside an `os.Root` of the project.

1. **Validate every target** before writing anything (F016-FR-021): a relative, clean path; not under `.git/`; no component a symbolic link (`Lstat` of each component); the target absent or a regular file.
2. **Classify every target** by its current state:
   - `pre`: absent, when the plan creates it, or its digest equals the recorded `observed`;
   - `planned`: its digest equals the planned content's digest;
   - `other`: anything else.

   Then decide:
   - every target `planned` → `already_applied`, write nothing, exit 0;
   - any target `other` → `stale`, write nothing, exit 1;
   - a mix of `pre` and `planned` → `partially_applied`; the `pre` targets are written, and the report lists both sets;
   - all `pre` → apply.
3. **Write each target atomically:**
   - create missing parent directories, which are reported;
   - write the content to an exclusive temporary file in the same directory, `fsync` it and close it;
   - **a created file:** `link` the temporary file to the target, which fails if the target appeared since validation (then `stale`), and remove the temporary file;
   - **an addition to an existing JSON file:** re-read it, check its digest is still the observed one, then `rename` over it;
   - `fsync` the directory.

   Targets are written in plan order. If one write fails, apply stops and reports `partially_applied` with what was written; the next apply completes or refuses (step 2). If it fails before any file is written, the result is `write_failed`, and the empty directories it created are removed.
   - **Before the link of a created file**, every component of its path is checked again with `Lstat`, since `os.Root` follows links that stay inside the root.
   - **Residual risk (review L2):** a process running in the project at the same time could still swap a directory for a link to another place inside the project, or edit an addition's file, between that last check and the `link` or `rename`. Closing it needs per-directory handles opened without following links (`openat` with `O_NOFOLLOW`, or `openat2` on Linux), which the standard library's `os.Root` does not expose. Such a process already has write access to the project, `.git` included, so the window gives it nothing it lacks; the risk is accepted and recorded here.
6. **Apply checks the plan against the rules (review H1, M2).** The digest proves the plan is the one confirmed, not where it came from. So the plan records the physical project directory, and apply refuses any other directory (`project_mismatch`). Before writing, apply plans the plan's selection again over the project as it is now, one target path at a time, and writes a `pre` target only if that gives exactly the same target (`stale` with `not_reproduced` otherwise). A target already as planned writes nothing and is not checked, so an interrupted apply can still be completed.
4. **Additions to an existing JSON file** (F016-FR-023) are computed at **planning** time; apply only writes the bytes:
   - decode the file into an ordered member tree, which preserves every existing member and its order;
   - append the new member at the end of its object;
   - a hook is added as a new element at the end of its event's array (`hooks.<Event>`, or Droid's top-level event); existing elements are kept unchanged. A missing event member is added at the end of its object;
   - re-encode with two-space indentation;
   - a named member that already exists (for example `mcpServers.github`, `mcp.github`) refuses that recommendation at planning, with `entry_exists`. An array element never collides.

   The bytes of existing members may change in white space only. The plan shows the full new file, so the change is reviewable.
5. **Shared targets.** Several agents read the same paths (`AGENTS.md`, `.agents/skills/<name>/SKILL.md`).
   - Planning merges the creates of one path with identical content into one target that lists every selected id.
   - A new JSON file that several recommendations target is built as additions to an empty object `{}`, with the machinery of point 4. A new Mistral Vibe `.vibe/hooks.toml` concatenates the templates' `[[hooks]]` blocks in id order, which is valid TOML.
   - Different content for the same whole-file target (Markdown) refuses with `target_conflict`.
   - A target already present for one agent makes the same rule `present` for every agent that reads that path.

**Rationale:**
- A per-file link or rename gives the atomicity the owner chose (Clarification 2026-11-27) with the standard library.
- Computing the new bytes at planning makes the digest cover exactly what will be written.

**Alternatives considered:**
- a journal across files: rejected, because it is the 008 machinery the owner excluded;
- rewriting with the original white space kept: rejected, because it needs a formatting-preserving JSON editor, which the standard library lacks.

## R-10: `--ask`

**Decision:**
- `advise --ask ID` first produces and prints the text report, which is identical to a run without `--ask`.
- It then prints a fixed header: `Agent opinion (<label>): suggestions only, not evidence; ai-dev does not check what the agent does.`
- It runs the agent through the same path as `ai-dev agent run --agent ID`, which is 002's execution with the catalog invocation (013). The instruction is a fixed constant, `advise.AskInstruction`. It asks for project-level extension suggestions in five kinds, and asks that nothing be changed, installed or run. It contains no project text.
- **Exit codes:** the agent's 002 outcome decides them: 0 on completion, 1 on `agent_failed`, `agent_unavailable` or `execution_failed`. `--ask` with `--format json` is a usage error before anything runs.
- An invalid configuration still lets `--ask` run, because it names its agent. The exit code is 1 for `configuration_invalid`, whatever the agent's outcome.

**Rationale:** reuse keeps 002's streaming, interruption, secret and outcome rules exactly (F016-FR-016).

## R-11: Contracts, text format and quoting

**Decision:** four schemas, defined in [contracts/advise.md](contracts/advise.md):
- `ai-dev.advise/v1`, the report;
- `ai-dev.advise-capabilities/v1`;
- `ai-dev.advise-plan/v1`, the plan file;
- `ai-dev.advise-apply/v1`, the plan and apply results.

The JSON encoding is canonical, as R-08 describes, so SC-005 holds byte for byte. The JSON report has no time field.

The text format uses the existing shell-inert quoting, `report.ShellInertQuote`. As in `watch`, the renderer takes it as a function value, so `internal/advise` does not import `report`. It quotes every value that comes from files or the environment: names, paths and reasons.

**Compatibility:** within v1, members may only be added.

## R-12: Package boundaries and structural tests

**Decision:**
- **`internal/advise`** (new) holds the matrix, signals, inventory, rules, templates, recommendations, plan model, digest and renderers.
  - It reads only through an injected `fs.FS` backed by `os.Root`, and gets remotes through a port `Remotes() ([]Remote, error)`.
  - It receives the catalog order and the target agents as identifier strings. `internal/agent` and `internal/projectconfig` import `internal/system`, and through it `os/exec`, so `app` resolves the targets (011 or 003) and passes them in. A test in `app` checks that the matrix has exactly the catalog's agents, in catalog order.
  - It writes nothing and starts nothing.
- **`internal/adviseapply`** (new) is the only writer.
  - It takes a parsed plan and an `*os.Root`.
  - It imports `advise` and the standard library only.
- **`internal/planoutput`** (new, extracted from `gitmanager`) holds the 008 location check and the exclusive write. `gitmanager` calls it, unchanged in behavior.
- **`internal/app/advise.go`** (new) wires options, the Git reads, the plan output, `--ask` through `execution`, and rendering.

**Structural tests**, as in 015:
- `go list -deps` of `internal/advise` excludes `gatestore`, `configstore`, `gitstore`, `gitmanager`, `gitprocess`, `execution`, `workflow`, `gate`, `system`, `report` and `os/exec`;
- `internal/adviseapply` excludes the same packages except `advise`;
- an AST scan of `internal/advise` refuses write calls. The 015 checker in `internal/watch/deps_test.go` moves, unchanged, into `internal/testutil/sourcecheck`, and both packages' tests use it;
- a recording executor shows that `advise` starts only R-07's command, and `plan` and `apply` only R-08's `git rev-parse` and `git worktree list --porcelain` (SC-006).

**Rationale:** F016-FR-015, F016-FR-028 and SC-006 become properties the compiler and tests enforce.

## R-13: Cockpit, help and completion

**Decision:**
- **Cockpit (A1).** The Advisor area is produced in process from the same function as `advise --format json` (F012-FR-005); it starts only R-07's `git config` (F012-FR-007).
- **Placement.** Advisor follows Repository and precedes Help in Tab order; the Dashboard gains one summary line, the count of `missing` recommendations by priority.
- **Cockpit actions.** Each is a command run through the hand-over (F012-FR-008 to FR-012):
  - plan: the person types the identifiers and `--output`;
  - apply: the person types the plan path and the digest. The cockpit shows the digest of the plan it just wrote but does not fill it in, because the digest is the person's confirmation (F012-FR-009);
  - ask: the person chooses the agent.
- **Help and completion (A2, A3).** The catalog gains four entries: `advise`, `advise capabilities`, `advise plan` and `advise apply`.
  - `--agent` and `--ask` complete catalog identifiers, and `--kind` completes the five kinds.
  - `--select`, `--output`, `--plan` and `--confirm-plan` complete nothing.
  - The top-level usage line and the general help gain `advise` after `watch`.

## R-14: Threats and controls

| Threat | Control |
|---|---|
| A hostile repository's files steer a template (prompt or command injection) | Templates take only closed-table values (F016-FR-019); no project text is copied; a test runs every rule over fixtures full of hostile names and compares the templates byte for byte |
| A plan edited after review | Canonical bytes and the digest (R-08); `--confirm-plan` must match |
| Swapping a target for a link between plan and apply | Per-component `Lstat`, again just before the `link`, `os.Root`, `link` that fails on an existing target; the residual window is accepted (R-09) |
| A plan file not made by `advise plan`, or made for another project | The plan names its project, and apply re-plans every target it writes from the built-in rules (R-09 point 6) |
| Credentials in remote URLs | Only the hosting leaves the parser (R-07); SC-011 |
| A created hook or MCP entry runs code | The plan shows the exact command and the warning (F016-FR-020); the GitHub entry is a remote endpoint with a variable reference, never a package fetch; the agents' own trust steps still apply (R-01) |
| Oversized or deep files exhaust memory | Per-file and total limits; a bounded frontmatter reader (R-04, R-02) |
| Terminal control sequences in names | Inert quoting in text and in the cockpit (R-11) |
| `--ask` gives an agent more authority | 002's invocation, unchanged; a fixed instruction; nothing parsed from its output (F016-FR-017) |
