# Command reference

**English** · [Español](commands.es.md)

Every command accepts `--format text|json`. Text is for humans; JSON is stable and meant for automation.

| Command | What it does | Does it change anything? |
|---|---|---|
| `ai-dev doctor` | Diagnoses whether the environment and the repository are ready | No |
| `ai-dev agents` | Lists the supported agents and their local availability | No |
| `ai-dev agent run <agent-id> [instruction]` | Runs an agent with an instruction (argument or stdin) | Whatever the agent does, under its own sandbox |
| `ai-dev agent select <role>` | Says which agent a role maps to | No |
| `ai-dev workflow state <feature-id>` | Reports a feature's current state | No |
| `ai-dev workflow transition <feature-id> <target>` | Evaluates whether a transition is valid | No |
| `ai-dev workflow next <feature-id>` | Recommends the next SDD step | No |
| `ai-dev workflow guide [--shell posix\|powershell] <feature-id>` | Guides the next human action: SDD step, the role's agent, its availability and command templates to complete, for POSIX shells or PowerShell (the default on Windows) | No |
| `ai-dev workflow approve --approver ID [--reason T] <feature-id> <target>` | Records a human approval and applies the transition | Yes: `workflow-state.json` |
| `ai-dev workflow abandon --approver ID --reason T <feature-id> abandoned` | Records a human abandonment | Yes: `workflow-state.json` |
| `ai-dev init [--project-dir PATH]` | Interactive Git wizard (requires a TTY) | Only after the plan digest is confirmed |
| `ai-dev init inspect` | Inspects the project and its repository | No |
| `ai-dev init plan … --output FILE` | Produces a deterministic plan and writes it outside the project | Only the plan file |
| `ai-dev init apply --plan FILE --confirm-plan sha256:… --authorization-id UUID …` | Issues or consumes an authorization and applies the plan | Yes: repository and configuration |
| `ai-dev init reconcile --plan FILE --authorization-id UUID` | Reconciliation report for an interrupted attempt | No |
| `ai-dev git commit validate (--message T \| --file F)` | Validates a Conventional Commits message | No |
| `ai-dev update [--check]` (or `--update`) | Updates ai-dev to the latest release, verified as the install script verifies it; `--check` only reports ([019](features/019-self-update.md)) | Yes: the installed ai-dev file; `--check`: nothing but the update-check cache |
| `ai-dev version` (or `--version`) | Says which build is running: version, commit, Go and platform | No |
| `ai-dev help` (or `--help`, `-h`) | Lists every command with its description | No |
| `ai-dev <command> --help` (or `-h`, or `ai-dev help <command>`) | Help for one command or group: usage, arguments, options and their values, what it changes and exit codes | No |
| `ai-dev completion bash\|zsh\|powershell` | Writes a static completion script | No |
| `ai-dev setup` | Interactive wizard (requires a TTY): chooses the project's agents and assigns one to each role | Only after confirmation: `.ai-dev/agents.json` |
| `ai-dev setup show` | Shows the detected agents and the current role assignment, and where it comes from | No |
| `ai-dev setup apply --agent A… --role ROLE=AGENT… [--replace]` | Writes the same configuration without prompting | Yes: `.ai-dev/agents.json` |
| `ai-dev tui` | Interactive terminal cockpit (requires a TTY): feature state, environment, agents and repository, and launching the actions | Nothing by itself; each action runs its own command after it is confirmed |
| `ai-dev open [--line N] [--column N] -- <path>` | Opens a project file at a line in Neovim: the parent Neovim inside one of its terminals, otherwise in the foreground | Nothing in the project |
| `ai-dev watch [--feature ID]… [--once]` | Reports each change to the project as it happens: features' state, artifacts and next step, agents and environment (NDJSON with `--format json`) | No |
| `ai-dev advise [--kind K] [--agent ID] [--ask ID]` | Recommends hooks, subagents, skills, MCP servers and instruction files for the project's agents, with the evidence for each | No; `--ask` runs the agent, under its own sandbox |
| `ai-dev advise capabilities [--agent ID] [--kind K]` | Shows which extension kinds each catalog agent supports, where it reads them and the official source | No |
| `ai-dev advise plan --select ID… --output FILE` | Writes a plan of the chosen recommendations, with the full content of every file, outside the project | Only the plan file |
| `ai-dev advise apply --plan FILE --confirm-plan sha256:…` | Writes the confirmed plan's files into the project, atomically per file | Yes: the plan's files, nothing staged |
| `ai-dev new [--project-dir PATH]` | Interactive assistant (requires a TTY): creates a project from a chosen stack, with its harness, then offers `init` and `setup` | Only after the plan digest is typed: the new project directory |
| `ai-dev new options` | Lists the stack catalog: languages, versions, frameworks, build tools, rules, generators and pinned tools | No |
| `ai-dev new plan --lang … --version … --build … --output FILE` | Writes the plan of a new project outside it | Only the plan file |
| `ai-dev new apply --plan FILE --confirm-plan sha256:…` | Creates the project of the confirmed plan, with one rename onto an absent or empty target | Yes: the new project directory |

**New-version notice.** After a command run in a terminal with text output, ai-dev may add one line on standard error saying that a newer release exists. It looks up the latest release at most once a day, never changes the command's output or exit code, and never appears in JSON output, pipes, CI runs or `version`, `help`, `completion` and `update`. `AI_DEV_NO_UPDATE_CHECK=1` turns it off ([019](features/019-self-update.md#new-version-notice)).

**Batch launchers on Windows.** ai-dev never passes your instruction through `cmd.exe`. An agent installed through npm (a `.cmd` launcher) is started through `node` directly; any other `.cmd` or `.bat` launcher is refused with `unsafe_launcher`, exit 1, before anything starts, and `agents` and `setup` show the agent as unavailable with the note `unsafe_launcher` (`doctor` names it when no agent is available). Stack generators and advisor tools may run a batch file only when every argument ai-dev passes is inert to `cmd.exe` ([020](features/020-windows-native.md#what-is-different-on-windows)).

`--help` and `-h` are recognized only right after the command: `ai-dev agent run claude-code --help` sends `--help` as the instruction, without showing the help.

**Completion.** The scripts are static: completing runs no program and reads no file's contents. They work in bash 3.2 or later (the macOS one), zsh 5, Windows PowerShell 5.1 and PowerShell 7. In zsh they can also be installed as `_ai-dev` in an `fpath` directory. ai-dev never modifies shell startup files:

```sh
# bash (~/.bashrc); eval also works in bash 3.2, where source <(...) reads nothing
eval "$(ai-dev completion bash)"
# zsh (~/.zshrc, after compinit)
eval "$(ai-dev completion zsh)"
```

```powershell
# PowerShell ($PROFILE)
ai-dev completion powershell | Out-String | Invoke-Expression
```

**Exit codes (uniform):**

| Code | Meaning |
|---|---|
| `0` | Positive result: ready, agent success, valid transition, `applied` or `already_applied` |
| `1` | Negative domain result: not ready, refusal, agent failure, indeterminate state |
| `2` | Incorrect usage or internal failure before evaluation |
