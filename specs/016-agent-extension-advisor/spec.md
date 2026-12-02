# Feature Specification: Agent Extension Advisor

**Feature Branch**: `feature/016-agent-extension-advisor`

**Feature ID**: `016`

**Created**: 2026-11-27

**Status**: Implemented, released in v0.4.0. History: approved for planning. Derived from the owner's draft "Feature Specification: Agent Extension Advisor" (dated 2026-11-25, with sessions of 2026-11-25 and 2026-11-26), after a review against the repository on 2026-11-27. The owner asked for this capability on 2026-11-25 ("quiero que además de usar agentes para desarrollar, el sistema también sea capaz de darme consejos, por ejemplo, qué hooks puedo crear, qué subagentes puedo crear también, skills que me puedan servir o también crear, qué MCP puedo ocupar o crear") and authorized drafting this specification on 2026-11-27 ("si, apruebo las once, abre la rama y escribe la especificación"). The owner approved it as written, including Required Amendments A1–A3, the same day ("si, apruebo"). This is a declared, unauthenticated assertion. The owner's manual check (T051) is pending.

**Input**: ai-dev runs coding agents and guides the SDD lifecycle, but it says nothing about how the agents themselves are equipped for the project. Modern coding agents can be extended with hooks (commands the agent runs at fixed points of its work), subagents (specialised agent definitions the main agent delegates to), skills (packaged instructions and resources the agent loads when relevant), MCP servers (external tools and data the agent can call) and project instruction files. Which of these a project needs depends on its languages, tests, CI, hosting, process and constitution, and on which agents the team uses, since not every agent supports every kind. Today a developer must know all of this by heart. This feature makes ai-dev inspect the project, recommend the extensions that would help, explain why, and, only on explicit human confirmation, create the ones the developer chooses.

## Clarifications

### Session 2026-11-25

- **Authority record.** German Munoz, repository owner, chose the options below on 2026-11-25, from proposals presented with alternatives. This is a declared, unauthenticated assertion.
- Q: How are recommendations produced? → A: **Deterministic rules, plus an optional agent.** By default recommendations come only from a published, versioned rule set evaluated against what ai-dev observes in the project. On request, a catalog agent can additionally be asked for suggestions; its output is shown as the agent's opinion, never as evidence, and never becomes a recommendation or a plan entry by itself.
- Q: How far does "create" go? → A: **Recommend, plus plan and apply.** ai-dev can write a deterministic plan of the files it would create for the recommendations the developer selects, show it with its digest, and write it into the project only after the developer confirms that digest.
- Q: Which agents does the first version cover? → A: **The whole catalog.** Every agent of the Feature 013 catalog, through a verified capability matrix that says, per agent and per extension kind, whether ai-dev supports advising on and creating it, with evidence.

### Session 2026-11-26

- **Authority record.** German Munoz, repository owner, chose the options below on 2026-11-26, from proposals presented with alternatives. This is a declared, unauthenticated assertion.
- Q: May apply add entries to an extension file that already exists, or only create new files? → A: **Add only.** Apply may add new entries to an existing extension file that has not changed since planning, and never modifies or removes an existing entry (F016-FR-023).
- Q: A project initializer ("like Spring Initializr") was requested for this same feature. Inside 016 or separate? → A: **A separate feature** (Project Initializer), which reuses this feature's plan and apply pattern and its agent-harness templates. No requirement of 016 changes on that account.

### Session 2026-11-27

- **Authority record.** German Munoz, repository owner, accepted the eleven decisions below on 2026-11-27 ("si, apruebo las once, abre la rama y escribe la especificación"), after the review findings were presented with a proposal for each. This is a declared, unauthenticated assertion.
- **Review findings that shaped this specification.**
  - The draft named the Project Initializer "Feature 015"; Feature 015 is Project Event Watch.
  - Adding a command changes the top-level usage line and the general help, as Feature 015 did through amendments to 009 and 010. The draft's amendment table left 009 unchanged and did not mention 014 or 015.
  - Feature 008's apply is more than a digest check: it issues and consumes durable Git authorizations, audits refusals and classifies recovery states. The draft's "plan/apply pattern of Feature 008" would have imported all of that.
  - Writing several files cannot be made all-or-nothing against an interruption between two writes; the draft's own edge case ("never a partial state left silently") already recognised it.
  - Feature 002 streams the agent's output to the terminal as it is produced, which cannot coexist with a JSON report, and the cockpit (012) shows outside text only as inert text.
  - Remote URLs can carry credentials (`https://token@host/...`); Feature 008 redacts them.
  - Whether a constitution "requires cross-agent review" is free text; a deterministic report needs a fixed test.
  - Some agents keep their configuration in formats that ai-dev may not be able to parse strictly without a new dependency. Which formats each agent uses is for the capability research to establish.
  - A server definition such as `npx -y package` downloads unpinned code every time the agent starts it, and `-y` accepts automatically.
  - Feature 011 reports `configuration_invalid` with exit 1; the draft's exit 0 "for a produced report" left that case open.
  - An agent hook that guards files can only intercept the agent's own file-editing tools, not shell commands the agent runs.
- Q: Is the Project Initializer numbered? → A: **No.** It is "a separate feature", numbered when it is specified.
- Q: Which specifications are amended? → A: **012** (Advisor area), **010** (usage line and catalog) and **009** (general help and usage). 001–008, 011, 013, 014 and 015 are unchanged.
- Q: What does plan and apply take from Feature 008? → A: **Only** the plan's location rules of `ai-dev init plan --output`, the confirmation `--confirm-plan sha256:DIGEST`, and the refusals `output_exists` and `unsafe_output_path`. There are no authorization records and no audit store.
- Q: What does an interrupted apply leave? → A: **Each file is written atomically.** An interrupted apply is reported on the next apply as `partially_applied`, with the files written and not written; that apply completes the rest only when every remaining target is still in its planned state, and is refused as `stale` otherwise.
- Q: How does `--ask` combine with JSON and the cockpit? → A: **`--ask` works only with `--format text`**; with `--format json` it is a usage error (exit 2). The cockpit runs `--ask` through its terminal hand-over, as it runs `agent run`.
- Q: What is taken from a Git remote? → A: **Only its hosting**, one of `github`, `gitlab`, `bitbucket` or `other`. The URL is never shown, stored or written to a plan.
- Q: How is "the constitution requires cross-agent review" detected? → A: **A literal, case-insensitive match of `cross-agent review`** in `.specify/memory/constitution.md`; the evidence names the file and the line.
- Q: What if an agent's configuration format cannot be parsed strictly? → A: **Its inventory status is `unknown`**, and adding entries to such a file is refused. The specification requires no new dependency.
- Q: What may a third-party MCP server template contain? → A: **A definition with an official source and a verified version**, never an unpinned package fetch or an option that accepts automatically (such as `npx -y`).
- Q: What does `advise` do with an invalid project configuration? → A: **It reports `configuration_invalid` with exit 1**, as Feature 011 does. `--agent ID` still works, because it does not depend on the configuration.
- Q: What does the protection hook promise? → A: **It is a guard over the agent's file-editing tools, not a guarantee.** Its rationale says it does not cover shell commands the agent runs.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See which extensions would help this project, and why (Priority: P1)

A developer runs `ai-dev advise` in a Go project that uses Spec Kit, has a constitution requiring cross-agent review, is hosted on GitHub and is configured (011) to use Claude Code and Codex CLI. ai-dev lists, for example: a hook that formats Go files after the agent edits them; a hook that stops the agent from editing ai-dev's own human-authority files; a review subagent, because the constitution requires cross-agent review and no review subagent is defined; a skill that validates commit messages with `ai-dev git commit validate`; and the GitHub MCP server, because the remote is hosted on GitHub. Each recommendation names the evidence that triggered it, its priority, the agents it applies to and whether something equivalent already exists.

**Why this priority**: This is the capability the owner asked for, and it is read-only. Alone, it already turns tacit knowledge into an explained, repeatable list.

**Independent Test**: In fixture projects with known signals and known existing extensions, run `ai-dev advise` in text and JSON. The recommendations are exactly those the published rules produce for those signals, each with its evidence, in a stable order, and running it twice with no change gives identical reports. No file is written and no process is started other than the read-only Git configuration read.

**Acceptance Scenarios**:

1. **Given** a project with a Go module and no agent hooks, **When** the developer runs `ai-dev advise`, **Then** a formatting hook is recommended for every targeted agent whose capability matrix supports hooks, with the Go module named as evidence.
2. **Given** the same project with that hook already defined for Claude Code, **When** the developer runs `ai-dev advise`, **Then** the recommendation for Claude Code is reported as `present`, not as `missing`, and it is still recommended for any other targeted agent that supports hooks and lacks it.
3. **Given** any project, **When** `ai-dev advise --format json` runs twice with no change, **Then** both reports are byte-identical.
4. **Given** a filter such as `--kind hook` or `--agent codex-cli`, **When** the developer runs `ai-dev advise`, **Then** only recommendations of that kind, or for that agent, are reported.
5. **Given** a project where no rule applies, **When** the developer runs `ai-dev advise`, **Then** the report says there are no recommendations and exits 0.
6. **Given** a project whose remote URL carries a credential, **When** the developer runs `ai-dev advise` in text or JSON, **Then** the report names only the hosting (for example `github`) and contains no part of the URL.
7. **Given** a project whose configuration (011) is invalid, **When** the developer runs `ai-dev advise`, **Then** it reports `configuration_invalid` with its reasons and no recommendation, and exits 1; **When** the developer runs `ai-dev advise --agent claude-code`, **Then** recommendations for Claude Code are reported.

---

### User Story 2 - Know what each agent can be extended with (Priority: P1)

A team uses Gemini CLI for implementation and Claude Code for review. The developer runs `ai-dev advise capabilities` and sees, for every catalog agent, which extension kinds ai-dev can advise on and create for it, and for which kinds support is unverified or absent. Recommendations never propose a kind of extension to an agent that does not support it.

**Why this priority**: With eight agents (013) and five extension kinds, recommending an extension to the wrong agent would be the most common and most confusing error. The matrix is what makes catalog-wide advice trustworthy.

**Independent Test**: For every catalog agent and every extension kind, the capability report states `supported`, `unsupported` or `unverified`, and every `supported` entry cites its evidence. A test over the whole rule set shows that no recommendation targets an agent and kind that are not `supported`.

**Acceptance Scenarios**:

1. **Given** any environment, **When** the developer runs `ai-dev advise capabilities`, **Then** every catalog agent appears in catalog order (013) with a status for each extension kind.
2. **Given** an agent whose support for a kind is `unverified`, **When** a rule for that kind applies, **Then** the agent is not offered that recommendation, and the report says that support for that kind is unverified for that agent.

---

### User Story 3 - Create the chosen extensions under human control (Priority: P2)

The developer picks two recommendations by their identifiers and runs `ai-dev advise plan --select … --output FILE`. ai-dev writes a plan, outside the project, listing every file it would create or every entry it would add, with their exact content, and a digest. The developer reviews it and runs `ai-dev advise apply --plan FILE --confirm-plan sha256:…`. ai-dev writes exactly that content and nothing else. The result is ordinary, uncommitted changes in the working tree, for the developer to review and commit.

**Why this priority**: The owner asked to also create extensions. Creation is valuable but writes into the project and, for hooks and MCP servers, configures what agents will execute, so it comes after read-only advice and requires the developer to confirm the exact plan.

**Independent Test**: In a fixture project, plan two recommendations, apply with the matching digest and check that the files written are byte-for-byte those in the plan. Apply with a wrong digest, with a modified plan, and after changing a target file since planning: each is refused and nothing is written.

**Acceptance Scenarios**:

1. **Given** a plan for a subagent and a skill, **When** the developer applies it with the plan's digest, **Then** exactly the planned files are created, no other file changes, and ai-dev does not stage or commit anything.
2. **Given** a plan, **When** the developer applies it with a digest that does not match, **Then** the apply is refused and nothing is written.
3. **Given** a plan that creates a file, **When** that file has been created by someone else since planning, **Then** the apply is refused as `stale` and nothing is written.
4. **Given** a plan, **When** the developer applies it twice, **Then** the second apply reports `already_applied` and writes nothing.
5. **Given** a planned hook or MCP server entry, **When** the developer reads the plan, **Then** it shows the exact command or server definition the agent will execute, and a warning that it will run with the developer's permissions.
6. **Given** an apply interrupted after writing some of the planned files, **When** the developer applies the same plan again, **Then** ai-dev reports `partially_applied` with the files written and not written, and writes the rest only if each of them is still in its planned state; otherwise it refuses as `stale` and writes nothing.
7. **Given** `--output` inside the project, its worktree or a Git directory, or naming a file that exists, **When** the developer runs `ai-dev advise plan`, **Then** it is refused with `unsafe_output_path` or `output_exists` and no file is created.

---

### User Story 4 - Ask an agent for further ideas (Priority: P3)

After reading the deterministic recommendations, the developer runs `ai-dev advise --ask claude-code` to also ask Claude Code for ideas specific to the codebase. ai-dev runs the agent as Feature 002 does, with a built-in instruction that asks for suggestions only, and shows its answer after the deterministic report, in a section labelled as the agent's opinion.

**Why this priority**: Useful for ideas no rule covers, but non-deterministic and dependent on an installed, signed-in agent. The rules already deliver the core value.

**Independent Test**: With a fake agent that records its arguments and prints fixed text, run `ai-dev advise --ask <id>`. The fake receives exactly the published invocation with the built-in instruction; its output appears, as 002 streams it, in a separate, labelled section; the deterministic part of the report is identical to a run without `--ask`.

**Acceptance Scenarios**:

1. **Given** an available catalog agent, **When** the developer runs `ai-dev advise --ask <id>`, **Then** ai-dev runs it once with the built-in advisory instruction, under the agent's own permissions and sandbox, and shows its output labelled as the agent's opinion.
2. **Given** an agent that is not installed or that fails, **When** the developer asks for its ideas, **Then** the deterministic recommendations are still reported, and the agent part reports the failure as 002 does.
3. **Given** agent output that proposes an extension, **When** the developer runs `ai-dev advise plan`, **Then** that proposal cannot be selected, because only rule recommendations have identifiers.
4. **Given** `--ask` with `--format json`, **When** the developer runs `ai-dev advise`, **Then** it is a usage error (exit 2) and no agent is started.

---

### User Story 5 - See the advice in the cockpit (Priority: P3)

In `ai-dev tui`, a new Advisor area shows exactly what `ai-dev advise` reports, and offers planning and applying selected recommendations, and asking an agent, as confirmed actions, like every other cockpit action.

**Why this priority**: Convenience over the commands; it adds no new capability.

**Independent Test**: Open the cockpit on a fixture project. The Advisor area shows the same recommendations as `ai-dev advise`; choosing apply shows the exact command and runs it only after confirmation.

**Acceptance Scenarios**:

1. **Given** the cockpit, **When** the developer opens the Advisor area, **Then** it lists the same recommendations, in the same order, as `ai-dev advise`.
2. **Given** a selected recommendation, **When** the developer chooses to create it, **Then** the cockpit runs the plan and apply commands only after confirmation, as 012 requires for every action.
3. **Given** the Advisor area, **When** the developer chooses to ask an agent, **Then** the cockpit runs `ai-dev advise --ask <id>` through its terminal hand-over, as it runs `agent run`, after confirmation.

---

### Edge Cases

- An existing extension file is malformed, oversized, a symbolic link, or outside the project: it is reported as an unreadable extension with its reason; the inventory never follows the link, never reads beyond the size limit, and recommendations that depend on it report status `unknown`.
- An existing extension file is in a format ai-dev cannot parse strictly: its status is `unknown` with that reason, and no plan may add entries to it.
- An existing extension already does something unsafe, such as a hook that approves every tool call or a permission setting that disables the agent's sandbox: ai-dev reports it as a finding but never modifies it.
- No project configuration (011): recommendations target the agents of the built-in role assignment (003), Claude Code and Codex CLI, and the report says so.
- The project configuration is invalid (011 `configuration_invalid`): `ai-dev advise` reports that with exit 1 and does not guess which agents to target; `--agent ID` still reports for that agent.
- The same extension is recommended by two rules: it appears once, with the evidence of both.
- The project directory is not a Git repository: advice still works without a hosting signal; plan and apply work, and the report notes that the changes cannot be reviewed through Git.
- A remote URL embeds a user name, password or token: only the hosting is derived; no part of the URL appears in any output or plan.
- The constitution is missing, or does not contain `cross-agent review`: the review subagent rule does not apply.
- The plan file is placed inside the project, its worktree or a Git directory, or names an existing file: refused with `unsafe_output_path` or `output_exists`, and nothing is created.
- A target path in the plan is a symbolic link, inside `.git`, or outside the project at apply time: refused and nothing written.
- An agent's extension format changes after its capability matrix entry was verified: the matrix records the agent version verified; a newer version is still advised under the recorded format, and the report shows the version it was verified for.
- Recommendations would include secrets (an MCP server that needs a token): the plan contains a reference to an environment variable the developer must set, never a value.
- Interrupted apply: each file is either written completely or not at all; the next apply of the same plan reports `partially_applied`, `already_applied` or `stale`, never a partial state left silently.

## Requirements *(mandatory)*

### Functional Requirements

**Extension kinds and capability matrix**

- **F016-FR-001**: ai-dev MUST recognise five extension kinds: `hook`, `subagent`, `skill`, `mcp-server` and `instructions` (a project instruction file such as `CLAUDE.md` or `AGENTS.md`).
- **F016-FR-002**: ai-dev MUST contain a built-in capability matrix that states, for every catalog agent (013) and every extension kind, one of `supported`, `unsupported` or `unverified`. A `supported` entry MUST record where that agent reads that kind of extension in a project, the format, the official source that documents it, the agent version verified and the date. Verification MUST NOT run any real agent with an instruction; reading documentation and the agent's help output is allowed, as in F013-FR-004.
- **F016-FR-003**: `ai-dev advise capabilities` MUST report the matrix, every catalog agent in catalog order with a status per kind, in text and JSON.
- **F016-FR-004**: No recommendation and no plan entry MAY target an agent for a kind that is not `supported` for it.

**Project signals and inventory**

- **F016-FR-005**: ai-dev MUST derive project signals only by reading files in the project directory and Git's configuration of the project's remotes: at least the presence of language and build manifests, test and lint configuration, CI configuration, Spec Kit and its constitution, the hosting of the Git remotes, and the project agent configuration of 011. It MUST NOT run project code, build tools, package managers, tests, agents or hooks to obtain a signal. From a remote, ai-dev MUST derive only its hosting, one of `github`, `gitlab`, `bitbucket` or `other`; the remote's URL, or any part of it, MUST NOT appear in any report, plan or error.
- **F016-FR-006**: ai-dev MUST inventory the extensions that already exist for each catalog agent in the locations its matrix entry names, and report each one as present, as unreadable with the reason, or as `unknown` when its format cannot be parsed strictly.
- **F016-FR-007**: Every file read for signals or inventory MUST be treated as untrusted input: a size limit per file and in total, strict parsing for structured formats, no following of symbolic links, no reading outside the project directory, and text shown inert, as 012 requires.
- **F016-FR-008**: The inventory MUST report existing extensions that relax an agent's approvals, permissions, trust or sandbox (for example a hook that approves every tool call) as findings. ai-dev MUST NOT modify or remove them.

**Rules and recommendations**

- **F016-FR-009**: Recommendations MUST come from a built-in, versioned rule set. Each rule MUST have a stable identifier, the signals that trigger it, the extension kind, whether it recommends adopting an existing extension or creating a new one, a rationale, a priority (`high`, `medium`, `low`) and, when it can be created, the template ai-dev would write.
- **F016-FR-010**: The initial rule set MUST include at least rules for:
  - formatting or linting after the agent edits files of a detected language;
  - running the project's tests before the agent finishes;
  - guarding ai-dev's human-authority files (`workflow-state.json`, `.ai-dev/agents.json`, `.ai-dev/config.json`) against edits by the agent's file-editing tools. Its rationale MUST state that the hook is a guard, not a guarantee, and does not cover shell commands the agent runs;
  - a review subagent when `.specify/memory/constitution.md` contains `cross-agent review` (matched literally, ignoring case), with the file and line as evidence;
  - a skill that validates commit messages with `ai-dev git commit validate`;
  - Spec Kit skills when Spec Kit is present and they are missing for a targeted agent;
  - the MCP server of the detected Git hosting;
  - a project instruction file when none exists.

  The plan fixes the full rule set.
- **F016-FR-011**: No rule MAY recommend, and no template MAY contain, anything that relaxes an agent's approvals, permissions, trust or sandbox, approves tool calls automatically, or disables a safety check, in line with 002 FR-015, FR-016 and F013-FR-007.
- **F016-FR-012**: Each recommendation MUST report its identifier (derived from the rule and the target agent, stable across runs), kind, action (`adopt` or `create`), target agents, priority, status per target agent (`missing`, `present` or `unknown`), the evidence that triggered it (the signals and the files they came from) and its rationale. Recommendations for MCP servers maintained by third parties MUST carry a warning that the server runs with the developer's permissions and must be trusted before it is added.
- **F016-FR-013**: Recommendations MUST target the agents of the project configuration (011) when it is valid, and the agents of the built-in assignment (003) when there is none. When it is invalid, `ai-dev advise` MUST report `configuration_invalid` with its reasons, no recommendation and exit 1, as 011 does. `--agent ID` MUST restrict the report to one catalog agent, configured or not, and MUST work whatever the state of the configuration; it never runs that agent (running one is `--ask`, F016-FR-016).
- **F016-FR-014**: The report MUST be deterministic: the same files and configuration produce the same recommendations in the same order (priority, then kind, then identifier), in text and JSON. `--kind` MUST filter by kind.
- **F016-FR-015**: `ai-dev advise` MUST NOT write any file, start any process other than the read-only Git configuration read of F016-FR-005, or access the network, unless `--ask` is given (F016-FR-016).

**Optional agent suggestions**

- **F016-FR-016**: `ai-dev advise --ask ID` MUST run that catalog agent once, exactly as 002 runs it (same invocation, streaming, outcomes, interruption and secret handling), with a built-in, fixed instruction that asks only for suggestions of extensions and states that nothing is to be changed. The developer MUST NOT be able to add text to that instruction through this command; a free instruction remains `ai-dev agent run`. `--ask` MUST be accepted only with `--format text`; with `--format json` it MUST be a usage error (exit 2) that starts no agent.
- **F016-FR-017**: The agent's output MUST be shown as 002 shows it, after the deterministic report, in a separate section labelled as the agent's opinion. It MUST NOT change the deterministic recommendations, MUST NOT be parsed into recommendations, and MUST NOT be selectable in a plan. ai-dev MUST NOT claim that the agent changed nothing: whether it does depends on the agent's own permissions, as 002 states.

**Plan and apply**

- **F016-FR-018**: `ai-dev advise plan --select ID… --output FILE` MUST write a deterministic plan containing, for each selected recommendation, every file to create, or every entry to add to an existing extension file, with its exact content and target path, the digest of each existing target as observed at planning time, and the plan's own digest. The plan file MUST be written under the location rules of `ai-dev init plan --output` (008): outside the physical project root, its worktree and every relevant Git directory. A location that breaks them MUST be refused with `unsafe_output_path`, and an existing file with `output_exists`, both with exit 2 and without creating a destination or temporary file. Only recommendations whose action is `create`, or `adopt` with a configuration entry, and whose status is `missing` MAY be selected.
- **F016-FR-019**: Template content MUST come only from the built-in templates, parameterised only with values from closed sets that ai-dev itself determined (for example a formatter chosen from the detected language). No text read from project files MAY be copied into a command, hook or server definition.
- **F016-FR-020**: Hooks and MCP server entries in a plan MUST show the exact command or definition the agent will execute, and the plan's text rendering MUST warn that they run with the developer's permissions whenever the agent triggers them. Secrets MUST appear only as references to environment variables, never as values. A template for an MCP server maintained by a third party MUST cite an official source and the version verified, and MUST NOT fetch an unpinned package or include an option that accepts or approves automatically (for example `npx -y`).
- **F016-FR-021**: `ai-dev advise apply --plan FILE --confirm-plan sha256:DIGEST` MUST write the plan only when the digest matches the plan, every target is still in the state recorded at planning time, and every target is a regular path inside the project, outside `.git`, and not a symbolic link. Otherwise it MUST refuse with the reason and write nothing. Apply MUST NOT issue, store or consume any authorization record and MUST NOT keep an audit store; the digest is the confirmation.
- **F016-FR-022**: Apply MUST write each planned file atomically, so that each target holds either its previous content or its planned content. A re-apply of a plan already applied MUST report `already_applied` and write nothing. A re-apply of a plan of which only some targets hold their planned content MUST report `partially_applied` with the targets written and not written, and MUST write the rest only when every remaining target is still in its planned state; otherwise it MUST refuse as `stale` and write nothing.
- **F016-FR-023**: Apply MAY create files that do not exist and MAY add new entries to an extension file that already exists, only when that file is unchanged since planning (F016-FR-021) and its format can be parsed strictly and rewritten preserving every existing entry and its meaning. Apply MUST NOT modify or remove any existing entry; when an addition would collide with an existing entry (for example the same server name), or the file's format cannot be parsed strictly, planning MUST refuse that recommendation with the reason (Clarifications 2026-11-26 and 2026-11-27).
- **F016-FR-024**: Apply MUST NOT stage, commit, install packages, start or install MCP servers, run hooks, or change anything outside the planned targets. The interactive cockpit action requires confirmation as 012 does; the command requires the digest.

**Reports, help and cockpit**

- **F016-FR-025**: Every `advise` command MUST support `--format text|json`, with a stable JSON schema published as a contract, and the uniform exit codes:

  | Code | When |
  |---|---|
  | 0 | a produced report, or a successful apply, including `already_applied` and a completed `partially_applied` |
  | 1 | a domain refusal, `configuration_invalid`, or an agent failure under `--ask` |
  | 2 | usage errors, including `--ask` with `--format json`, `unsafe_output_path` and `output_exists` |
- **F016-FR-026**: Help and shell completion (010) MUST include the `advise` commands and derive agent identifiers and extension kinds from the catalog and the kinds of F016-FR-001. The top-level usage line and the general help (009) MUST list `advise`; the usage line becomes `Usage: ai-dev <doctor|agents|agent|workflow|init|git|setup|tui|open|watch|advise|version|help|completion> [options]`.
- **F016-FR-027**: The cockpit (012) MUST gain an Advisor area that shows exactly what `ai-dev advise` reports, and plan and apply actions that run the commands of F016-FR-018 and F016-FR-021 under the cockpit's confirmation rules. Asking an agent MUST run `ai-dev advise --ask ID` through the cockpit's terminal hand-over, as `agent run` does.

**Boundaries**

- **F016-FR-028**: The advisor MUST NOT grant, record or imply Workflow or Human Gate authority, MUST NOT read or write Workflow State, agent configuration (011) or Git Management state except to read the 011 configuration for F016-FR-013, and its writes MUST be limited to the targets of an applied plan and the plan file of F016-FR-018.

### Required Amendments

**Approved and applied (2026-11-27)** with this specification. Each amended specification records the decision in a Clarifications session dated 2026-11-27. Until Feature 016 is implemented, the amended features behave as before.

| # | Specification | Change |
|---|---|---|
| A1 | 012 Terminal Cockpit | F012-FR-004 and F012-FR-008: a new Advisor area with plan and apply actions, and asking an agent through the terminal hand-over (F016-FR-027). |
| A2 | 010 Command Help and Shell Completion | F010-FR-010: the top-level usage line gains `advise`; the `advise` commands and their options join the catalog, help and completion (F016-FR-026). |
| A3 | 009 CLI Help and Version | F009-FR-003 and F009-FR-005: the general help and the top-level usage list `advise` (F016-FR-026). |
| — | 001–008, 011, 013, 014, 015 | No requirement changes. 002 is reused unchanged for `--ask`; 008's plan location rules and refusals are reused unchanged; 011 is only read; 013's catalog order is reused. |

### Key Entities

- **Extension Kind**: one of `hook`, `subagent`, `skill`, `mcp-server`, `instructions`.
- **Capability Matrix Entry**: for one agent and one kind, the status, the project location and format the agent reads, the official source, the agent version verified and the date.
- **Project Signal**: a fact ai-dev observed in the project, with the file it came from (for example "Go module at `go.mod`", "Git remote hosted on `github`").
- **Existing Extension**: an extension found in the project for one agent, with its kind, location and status (readable, unreadable with reason, `unknown` format, unsafe finding).
- **Rule**: an identifier, triggering signals, kind, action, rationale, priority and optional template.
- **Recommendation**: the result of a rule for its target agents, with status per agent, evidence and rationale.
- **Agent Suggestion**: the output of an optional agent run, shown as 002 shows it and labelled as opinion, with its 002 outcome.
- **Extension Plan**: the selected recommendations, the exact changes per target, each target's observed state, and the plan digest.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In this repository, `ai-dev advise` produces at least five recommendations with evidence, without any manual input beyond the command.
- **SC-002**: 100% of catalog agents have a capability matrix entry for each of the five kinds, and every `supported` entry cites an official source and a verified version.
- **SC-003**: A test over the whole rule set and matrix shows 0 recommendations that target an agent for a kind it does not support.
- **SC-004**: A test over every template shows 0 options, settings or hooks that relax approvals, permissions, trust or sandboxing, approve tool calls automatically, or fetch an unpinned package.
- **SC-005**: For 100% of fixture projects, two consecutive runs of `ai-dev advise --format json` without changes produce byte-identical output.
- **SC-006**: `ai-dev advise` without `--ask` writes 0 files and starts 0 processes other than the read-only Git configuration read, verified by the test suites.
- **SC-007**: For every refusal case of plan and apply (wrong digest, modified plan, stale target, symbolic link, path outside the project or inside `.git`, unsafe or existing plan output), 0 bytes are written to the project.
- **SC-008**: A developer can go from no extensions to a created, reviewed hook or subagent with three commands: `advise`, `advise plan`, `advise apply`.
- **SC-009**: 0 real coding-agent processes are started by the test suites and by the capability research.
- **SC-010**: The regression suites of Features 001–015 pass with only the expectations the Required Amendments name updated.
- **SC-011**: For fixture remotes whose URLs embed a user name, password or token, 0 reports, plans or errors contain any part of the URL.

## Assumptions

- "Official source" has the same meaning as in 013: the agent vendor's documentation or the agent's own help output. Community lists of hooks, skills or MCP servers are leads, not evidence.
- Recommending an MCP server maintained by a third party (for example the GitHub MCP server) means recommending a configuration entry that points to it. ai-dev never downloads, installs, starts or vouches for it.
- Building a new MCP server is advisory only in this feature: a `create` recommendation for an MCP server explains what it would expose and why, but no plan entry scaffolds server code. An ai-dev MCP server that exposes `workflow state`, `next` and `guide` read-only is a candidate for a separate feature.
- Extensions installed globally for the user (outside the project) are out of scope for both inventory and creation in this version; ai-dev only reads and writes project-level locations, so the result can be reviewed and versioned with the project.
- Agent extension formats change over time. The matrix fixes the version verified; keeping it current is ordinary maintenance through the same verification rules, without a new feature.
- Which configuration format each agent uses, and whether ai-dev can parse it strictly without a new dependency, is established by the capability research during planning; the specification does not require a new dependency.
- Project Event Watch (015) does not report changes to extension files; extending it is out of scope.
- The notch companion app (NEO) and other clients consume the JSON report; no requirement here depends on them.
- Target release: v0.4.0, with Feature 015.
