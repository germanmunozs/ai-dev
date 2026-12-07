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
4. [Documentation](#documentation)
5. [License](#license)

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
| 008 Git Management | `ai-dev init …`, `ai-dev git commit validate` | Implemented, independently reviewed, with evidence on macOS/APFS, Linux/ext4 (VM) and Git 2.45.0 in CI |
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

Each feature has its specification, plan, contracts, data model and tasks in [`specs/`](specs/).

## Installation and requirements

- **Go 1.27.4**, only to build from source (see [`go.mod`](go.mod)); installing from a release does not need it. The only third-party dependencies are the cockpit's (012), pinned under the [dependency policy](docs/development.md#third-party-dependencies).
- **Platforms:** macOS and Linux. Operations with durable state fail closed (`platform_unsupported`) on native Windows (including PowerShell), iOS and Android.
- **Windows:** use ai-dev inside **WSL2**, with a Linux distribution and that distribution's Git. The project and `HOME` must be on the Linux filesystem (for example `~/projects/…`, which is ext4). A project under `/mnt/c/…` is mounted as `9p` (drvfs) and Git Management refuses it (`filesystem_unsupported`), because it is not a local production filesystem.
- **Git ≥ 2.45** for Git Management (it uses `init --ref-format` and `config --end-of-options`).
  - Verified Git installations: Apple (Xcode or Command Line Tools), `/usr` and Debian/Ubuntu (`/usr/lib/git-core`), `/usr/local` and Homebrew. With any other layout, inspection is refused (`attributes_incompatible`), because ai-dev cannot exactly evaluate the configuration compiled into that Git.
- Optional, depending on what you use: `specify` (Spec Kit) and at least one supported coding agent (see [002](docs/features/002-coding-agent-execution.md#002--coding-agent-execution)).

### Install from a release (no Go or Git needed)

[`scripts/install.sh`](scripts/install.sh) downloads the binary from a GitHub release and needs only `curl`, `tar` and `sha256sum` or `shasum`, which macOS and Linux provide:

```sh
curl -fsSLO https://raw.githubusercontent.com/germanmunozs/ai-dev/main/scripts/install.sh
less install.sh                          # read it before running it
sh install.sh                            # latest release, into ~/.local/bin
sh install.sh --version v0.6.0           # a specific release
sh install.sh --prefix /opt/ai-dev/bin   # another destination
sh install.sh --uninstall                # removes the binary, only if it is ai-dev
```

- It detects the system (macOS or Linux) and the architecture (amd64 or arm64), and downloads that platform's archive along with `SHA256SUMS`.
- It installs nothing if the checksum does not match. If the GitHub CLI (`gh`) is installed, it also verifies the signed provenance attestation; without `gh`, it warns that only the checksum was verified.
- It checks that the downloaded binary reports the requested version, and installs it with an atomic replacement.
- It accepts only `vX.Y.Z` releases; pre-releases are refused.
- It does not edit shell startup files, configuration or credentials: if the destination is not on your `PATH`, it tells you what to add.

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
- [Security model](docs/security-model.md) and [known limitations](docs/known-limitations.md).
- [Development and quality](docs/development.md): checks, third-party dependencies, development builds and the engineering process.
- [Contributing](CONTRIBUTING.md), [security policy](SECURITY.md) and [changelog](CHANGELOG.md).
- Each feature's specification, plan, contracts, data model and tasks are in [`specs/`](specs/).

## License

ai-dev is distributed under the [Apache License 2.0](LICENSE).

To contribute, see [CONTRIBUTING.md](CONTRIBUTING.md). Vulnerabilities are reported privately, as [SECURITY.md](SECURITY.md) describes.
