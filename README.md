# ai-dev — AI Dev Orchestrator

**English** · [Español](README.es.md)

`ai-dev` is a Go CLI that supports a Spec-Driven Development (SDD) process with coding agents (Claude Code, Codex CLI, Gemini CLI, OpenCode and others), **without ever taking authority away from the human**. It diagnoses the environment, runs agents explicitly, selects the right agent for each role, tracks each feature's lifecycle state, records human decisions (Human Gates) and manages the supervised initialization of Git repositories.

The principle that runs through the whole design:

> `agent_succeeded` ≠ workflow transition ≠ human approval

An agent finishing successfully, an artifact existing or a transition being valid **never** authorizes anything by itself. Every change to state or to a repository requires an explicit, verifiable human decision.

---

## Contents

1. [Current status](#current-status)
2. [Installation and requirements](#installation-and-requirements)
3. [Quick start](#quick-start)
4. [Using the terminal cockpit](#using-the-terminal-cockpit)
5. [Documentation](#documentation)
6. [License](#license)

## Current status

| Feature | Command(s) | Status |
|---|---|---|
| 001 Environment Doctor | `ai-dev doctor` | Implemented |
| 002 Coding Agent Execution | `ai-dev agents`, `ai-dev agent run` | Implemented |
| 003 Agent Role Selection | `ai-dev agent select` | Implemented |
| 004 Workflow State | `ai-dev workflow state`, `ai-dev workflow transition` | Implemented |
| 005 SDD Workflow | `ai-dev workflow next` | Implemented (read-only) |
| 006 Human Gates | `ai-dev workflow approve`, `ai-dev workflow abandon` | Implemented |
| 007 Workflow Orchestration | `ai-dev workflow guide` | Guided mode implemented (read-only); autonomous mode deferred until it passes its safety gates |
| 008 Git Management | `ai-dev init …`, `ai-dev git commit validate` | Implemented, independently reviewed, with evidence on macOS/APFS, Linux/ext4 (VM), Windows/NTFS (GitHub runners, from v0.9.0) and Git 2.45.0 in CI |
| 009 CLI Help and Version | `ai-dev version`, `ai-dev help` | Implemented |
| 010 Command Help and Shell Completion | `ai-dev <command> --help`, `ai-dev help <command>`, `ai-dev completion` | Implemented |
| 011 Agent Detection and Role Configuration | `ai-dev setup`, `ai-dev setup show`, `ai-dev setup apply` | Implemented |
| 012 Terminal Cockpit | `ai-dev tui` | Implemented |
| 013 Agent Catalog Expansion | `ai-dev agents`, `ai-dev setup` (eight agents) | Implemented |
| 014 Neovim Integration | `ai-dev open`, Neovim plugin in `nvim/` | Implemented |
| 015 Project Event Watch | `ai-dev watch` | Implemented |
| 016 Agent Extension Advisor | `ai-dev advise`, `advise capabilities`, `advise plan`, `advise apply` | Implemented |
| 017 Project Initializer | `ai-dev new`, `new options`, `new plan`, `new apply` | Implemented; the real-toolchain verification (SC-002) is pending |
| 018 TUI Multipanel Layout | `ai-dev tui` (numbered panels, panel keys, mouse, command log) | Implemented |
| 019 Self-Update | `ai-dev update` (verified self-update), new-version notice | Implemented |
| 020 Native Windows | every command on Windows, `install.ps1`, `workflow guide --shell`, `completion powershell` | Implemented; Git Management on native Windows from v0.9.0 |

Each feature has its specification, plan, contracts, data model and tasks in [`specs/`](specs/).

## Installation and requirements

- **Go 1.27.5**, only to build from source (see [`go.mod`](go.mod)); installing from a release does not need it. The only third-party dependencies are the cockpit's (012), pinned under the [dependency policy](docs/development.md#third-party-dependencies).
- **Platforms:** macOS, Linux and Windows (10 22H2 or later, 11, Server 2022 or later), amd64 and arm64. Operations with durable state fail closed (`platform_unsupported`) on other platforms, such as iOS and Android.
- **Windows:** natively, from Windows PowerShell 5.1 or PowerShell 7, on local NTFS volumes ([020](docs/features/020-windows-native.md)). Git Management (008) runs natively from v0.9.0, with Git for Windows; before v0.9.0, `ai-dev init` refuses there. ai-dev also works inside **WSL2**, with a Linux distribution and that distribution's Git. Under WSL2 the project and `HOME` must be on the Linux filesystem (for example `~/projects/…`, which is ext4). A project under `/mnt/c/…` is mounted as `9p` (drvfs) and Git Management refuses it (`filesystem_unsupported`), because it is not a local production filesystem.
- **Git ≥ 2.45** for Git Management (it uses `init --ref-format` and `config --end-of-options`); on Windows, Git for Windows 2.45 or later.
  - Verified Git installations: Apple (Xcode or Command Line Tools), `/usr` and Debian/Ubuntu (`/usr/lib/git-core`), `/usr/local` and Homebrew. With any other layout, inspection is refused (`attributes_incompatible`), because ai-dev cannot exactly evaluate the configuration compiled into that Git.
- Optional, depending on what you use: `specify` (Spec Kit) and at least one supported coding agent (see [002](docs/features/002-coding-agent-execution.md#002--coding-agent-execution)).

### Install from a release (no Go or Git needed)

[`scripts/install.sh`](scripts/install.sh) downloads the binary from a GitHub release and needs only `curl`, `tar` and `sha256sum` or `shasum`, which macOS and Linux provide:

```sh
curl -fsSLO https://raw.githubusercontent.com/germanmunozs/ai-dev/main/scripts/install.sh
less install.sh                          # read it before running it
sh install.sh                            # latest release, into ~/.local/bin
sh install.sh --version v0.8.0           # a specific release
sh install.sh --prefix /opt/ai-dev/bin   # another destination
sh install.sh --uninstall                # removes the binary, only if it is ai-dev
```

- It detects the system (macOS or Linux) and the architecture (amd64 or arm64), and downloads that platform's archive along with `SHA256SUMS`.
- It installs nothing if the checksum does not match. If the GitHub CLI (`gh`) is installed, it also verifies the signed provenance attestation; without `gh`, it warns that only the checksum was verified.
- It checks that the downloaded binary reports the requested version, and installs it with an atomic replacement.
- It accepts only `vX.Y.Z` releases; pre-releases are refused.
- It does not edit shell startup files, configuration or credentials: if the destination is not on your `PATH`, it tells you what to add.

### Install on Windows

[`scripts/install.ps1`](scripts/install.ps1) does the same from Windows PowerShell 5.1 or PowerShell 7, with no administrator rights and without changing the execution policy:

```powershell
Invoke-WebRequest -UseBasicParsing -OutFile install.ps1 https://raw.githubusercontent.com/germanmunozs/ai-dev/main/scripts/install.ps1
notepad install.ps1                                                # read it before running it
powershell -ExecutionPolicy Bypass -File install.ps1               # latest release, into %LOCALAPPDATA%\Programs\ai-dev
powershell -ExecutionPolicy Bypass -File install.ps1 -Version v0.8.0
powershell -ExecutionPolicy Bypass -File install.ps1 -Prefix D:\tools\ai-dev
powershell -ExecutionPolicy Bypass -File install.ps1 -Uninstall    # removes ai-dev.exe, only if it is ai-dev
```

It verifies the checksum, and the attestation when `gh` is installed, as `install.sh` does, and changes nothing outside the prefix (not the `PATH`, a profile or the registry). The binary is not Authenticode-signed, so SmartScreen may warn the first time it runs ([known limitations](docs/known-limitations.md)).

### Update

```sh
ai-dev update --check   # is there a newer release?
ai-dev update           # install it, verified as install.sh verifies it
```

After a command in a terminal, ai-dev also says when a newer release exists, at most once a day; `AI_DEV_NO_UPDATE_CHECK=1` turns that off. It is the only network use of ai-dev itself; see [019](docs/features/019-self-update.md).

### Build from source

```sh
go build -o ai-dev ./cmd/ai-dev
./ai-dev --version
./ai-dev doctor
```

## Quick start

In a project that uses [Spec Kit](https://github.com/github/spec-kit), with at least one supported coding agent installed:

```sh
ai-dev doctor                                # is the environment and the repository ready?
ai-dev setup                                 # choose the project's agents and one per role (needs a terminal)
ai-dev workflow guide 001-my-feature         # the next SDD step, its agent and the commands to complete
ai-dev agent run claude-code "…"             # run an agent explicitly; its success authorizes nothing
ai-dev workflow approve --approver you@example.com 001-my-feature specified   # record your decision
ai-dev tui                                   # or do all of it from the terminal cockpit
```

To start a new project instead, `ai-dev new` creates it from a chosen stack and then offers `ai-dev init` (Git) and `ai-dev setup`. `ai-dev help` lists every command and `ai-dev <command> --help` explains one.

## Using the terminal cockpit

`ai-dev tui` opens the cockpit: the project and each of its features at a glance, and the usual ai-dev actions without typing the commands. It is a view and a launcher, not a decision-maker: every action shows the exact command first and runs only after you confirm it, and the cockpit itself writes no files. It needs an interactive terminal of at least 80×24; from 100×30 every panel is visible at once.

The screenshots come from a sample project with four features, `shop-api`, in a 120×36 terminal with ai-dev v0.7.0.

### Layout and keys

![The cockpit: Status, Features, Environment - Agents, Repository and Advisor on the left; Detail and Command log on the right](docs/images/tui/overview.svg)

- **Left column:** [1] Status, [2] Features, [3] Environment - Agents, [4] Repository and [5] Advisor. **Right column:** [0] Detail, which shows everything about what is focused or selected, and [6] Command log.
- **Focus:** the focused panel has a green border and a `>` before its number. Its full content, and its actions, are in [0] Detail.
- **Bottom line:** the keys of the current mode and, on the right, the version. When a newer release exists, it also says `update vX.Y.Z available: ai-dev update` ([019](docs/features/019-self-update.md)).

| Key | Effect |
|---|---|
| `0`–`6`, `Tab` / `Shift-Tab` | focus a panel, or the next or previous one |
| `j`/`k` or arrows | move the selection (in [0] and [6], scroll) |
| `Enter` | open the item, or choose the action |
| `[` / `]` | switch the sub-tab (Environment, Agents) |
| `/` | filter the list; `Esc` clears it |
| `:` or `Ctrl-P` | the palette, with every panel and action |
| `?` · `r` · `Esc` · `q` | help · evaluate everything again · back · quit |

The mouse focuses, selects and scrolls, but a click never confirms a command.

### [1] Status

The top-left panel summarizes the other five: whether each one is `ready`, and its headline (how many features and in which states, whether the environment is ready, how many advisor recommendations are missing). `evaluated 10:13:08` is the time of the last evaluation; `r` evaluates everything again, and so does the end of every command run from the cockpit.

### [2] Features and [0] Detail

The overview above has `002-shopping-cart` selected. [2] Features lists every feature under `specs/` with its workflow state (`draft`, `specified`, `planned`, `tasked`, `implemented`, `approved` or `abandoned`; see [004](docs/features/004-workflow-state.md)). For the selected feature, [0] Detail shows:

- the next SDD step (`implement`), the role's agent (`codex-cli`), whether it is installed, and where that choice comes from (`project`: the project's `ai-dev setup`);
- the actions for the feature, each marked available or not: run the next step's agent, approve, abandon, and open the spec, plan, tasks or another file in Neovim ([014](docs/features/014-neovim-integration.md));
- the output of `ai-dev workflow guide`: the commands to complete the step by hand, and the reminder that an agent's success is not your approval.

`Enter` on a feature moves to its actions; `j`/`k` choose one and `Enter` starts it.

### Review and confirm an action

![The review of "Run the agent of the next step", with the exact command and the Confirm button focused](docs/images/tui/review.svg)

Every action follows the same steps:

1. **Form:** the cockpit asks for each value the command needs, such as the instruction for the agent here. It never fills in an approver, a target state, a reason or an instruction for you.
2. **Review:** it shows the exact command it will run and what it changes ("starts the agent; whatever the agent does, under its own sandbox"). Nothing has happened yet.
3. **Confirm:** `Tab` focuses Confirm, and only `Enter` on Confirm runs the command, in this same terminal. `Esc` or Back returns without running anything.
4. **Result:** when the command ends, its exit code is shown; `Enter` returns to the cockpit, which evaluates everything again.

### [3] Environment - Agents

![The Environment sub-tab: the ai-dev doctor report, every check passing](docs/images/tui/environment.svg)

**Environment** is the `ai-dev doctor` report ([001](docs/features/001-environment-doctor.md)): Git, Spec Kit and the coding agents installed, then the repository's checks (Git repository, Spec Kit initialization, constitution and each agent's Spec Kit integration). A failing check comes with its explanation and remediation.

![The Agents sub-tab: the installed agents, the ones chosen for the project and the agent of each role](docs/images/tui/agents.svg)

`]` switches to **Agents**, which is `ai-dev setup show` ([011](docs/features/011-agent-detection-and-role-configuration.md)): every supported agent, whether it is installed and chosen for the project, and the agent of each role (specification, planning, implementation, review, remediation). Its action, **Configure agents**, runs `ai-dev setup`.

### [4] Repository

![The Repository panel: the read-only inspection of the project's Git repository](docs/images/tui/repository.svg)

The read-only inspection of the project's Git repository, as `ai-dev init inspect` prints it ([008](docs/features/008-git-management.md)): the repository's state, the current branch and commit, the index and working tree, the configuration and the filesystem. Its actions are **Initialize repository** (`ai-dev init`, for a project without Git) and **Validate a commit message** (`ai-dev git commit validate`).

### [5] Advisor

![The Advisor panel: recommended agent extensions, with their priority, reason and evidence](docs/images/tui/advisor.svg)

The recommendations of `ai-dev advise` ([016](docs/features/016-agent-extension-advisor.md)): extensions for the project's agents (hooks, subagents, skills, MCP servers and instruction files), each with its priority (`[high]`, `[medium]`, `[low]`), what it would do (`create`), whether it is `missing`, `present` or `unknown`, why it is recommended, the evidence for it and its caveats. Its actions are **Plan extensions** (writes a plan file outside the project), **Apply an extension plan** (after its digest is checked) and **Ask an agent for ideas**.

### [6] Command log

![The Command log: two commit-message validations, with the time, the command and the exit code](docs/images/tui/command-log.svg)

Every command run from the cockpit in this session: the time it ended, the command as its review showed it, and its exit code (here a valid commit message, `exit 0`, and `wip`, refused with `exit 1`). It keeps the newest 200 entries, only in memory.

### Palette and help

![The palette: every panel and every action, each with its availability and the reason when it is unavailable](docs/images/tui/palette.svg)

`:` or `Ctrl-P` opens the palette: every panel to jump to and every action, each marked available or not, with the reason when it is not. Type to filter it, and `Enter` to choose. `?` shows the help with every key.

See [012](docs/features/012-terminal-cockpit.md) and [018](docs/features/018-tui-multipanel-layout.md) for the complete behaviour, including the layout below 100×30, terminals without colour or Unicode, and signals.

## Documentation

- [Command reference](docs/commands.md): every command, what it does and what it changes.
- [Architecture](docs/architecture.md): system context, layers and package dependencies, repository layout and persistence.
- Features:
  - [001 · Environment Doctor](docs/features/001-environment-doctor.md)
  - [002 · Coding Agent Execution](docs/features/002-coding-agent-execution.md)
  - [003 · Agent Role Selection](docs/features/003-agent-role-selection.md)
  - [004 · Workflow State](docs/features/004-workflow-state.md)
  - [005 · SDD Workflow](docs/features/005-sdd-workflow.md)
  - [006 · Human Gates](docs/features/006-human-gates.md)
  - [007 · Workflow Orchestration (guided mode)](docs/features/007-workflow-orchestration.md)
  - [008 · Git Management](docs/features/008-git-management.md)
  - [011 · Agent Detection and Role Configuration](docs/features/011-agent-detection-and-role-configuration.md)
  - [012 · Terminal Cockpit](docs/features/012-terminal-cockpit.md)
  - [014 · Neovim Integration](docs/features/014-neovim-integration.md)
  - [015 · Project Event Watch](docs/features/015-project-event-watch.md)
  - [016 · Agent Extension Advisor](docs/features/016-agent-extension-advisor.md)
  - [017 · Project Initializer](docs/features/017-project-initializer.md)
  - [018 · TUI Multipanel Layout](docs/features/018-tui-multipanel-layout.md)
  - [019 · Self-Update and New-Version Notice](docs/features/019-self-update.md)
  - [020 · Native Windows](docs/features/020-windows-native.md)
- [Security model](docs/security-model.md) and [known limitations](docs/known-limitations.md).
- [Development and quality](docs/development.md): checks, third-party dependencies, development builds and the engineering process.
- [Contributing](CONTRIBUTING.md), [security policy](SECURITY.md) and [changelog](CHANGELOG.md).
- Each feature's specification, plan, contracts, data model and tasks are in [`specs/`](specs/).

## License

ai-dev is distributed under the [Apache License 2.0](LICENSE).

To contribute, see [CONTRIBUTING.md](CONTRIBUTING.md). Vulnerabilities are reported privately, as [SECURITY.md](SECURITY.md) describes.
