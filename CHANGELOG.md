# Changelog

**English** · [Español](CHANGELOG.es.md)

All notable changes to ai-dev are recorded in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/). While the major version is 0, any minor version may change the CLI interface or the JSON formats.

[`CHANGELOG.es.md`](CHANGELOG.es.md) is the Spanish translation of this file and is kept in step with it. When a version is published, the `[Unreleased]` section of both becomes `[X.Y.Z] - YYYY-MM-DD`. The release workflow uses this file's section as the release notes and fails if it is missing.

## [Unreleased]

### Changed

- `scripts/install-dev.sh` marks development builds as `v0.9.1-dev+<commit>` instead of `v0.8.1-dev+<commit>`.

### Fixed

- `scripts/install.ps1` no longer leaves its temporary directory behind when a file in it is in use for a moment, for example by a virus scanner: it retries for about five seconds, and if it still cannot remove the directory it names it on standard error. The exit code does not change.

## [0.9.0] - 2026-12-23

### Added

- Git Management (008) on native Windows (020): `ai-dev init` and its subcommands (`inspect`, `plan`, `apply`, `reconcile`) work on Windows 10 22H2 or later, Windows 11 and Windows Server 2022 or later, amd64 and arm64, with Git for Windows 2.45 or later, on local NTFS volumes of fixed disks, with the same plans, authorizations, audit records, reason codes, JSON and exit codes as on macOS and Linux. The state lives in `%LOCALAPPDATA%\ai-dev\state\git`. ai-dev identifies Git for Windows' `cmd\git.exe` launcher without running it, runs the real Git beside it after verifying it by digest, and refuses any other Git build. Ownership is checked by SID, as Git for Windows' `safe.directory` does, and `core.longpaths` is honoured. The cockpit's Repository panel works on Windows.

### Changed

- `scripts/install-dev.sh` marks development builds as `v0.8.1-dev+<commit>` instead of `v0.7.1-dev+<commit>`.
- `golang.org/x/sys` v0.51.0.
- Bubble Tea v2.3.0 (#144), which brings the indirect dependency `bits-and-blooms/bitset`.
- Git Management (008), on every platform: an effective `core.autocrlf` of `true` or `input` no longer refuses every initial commit with `attributes_incompatible`. The commit is planned when every included file is a regular file without a CR byte, since Git then commits exactly the file's bytes, and still refused otherwise. The value is the last one Git reads, as Git takes it. Git for Windows' installer sets `core.autocrlf=true` system-wide.
- Git Management (008): a plan file that names a Windows drive path (`C:/…`) now decodes on macOS and Linux and is refused later, by the runner or as a state-root mismatch, instead of at decoding.

### Fixed

- Native Windows (020): a replace of a record could leave its name absent for tens of milliseconds on NTFS, measured on GitHub's runners. A reader could then take a Human Gates record for an absent one, so `workflow state`, the cockpit and `watch` showed Draft for one read. Readers now wait for the writer's lock and look again.

## [0.8.0] - 2026-12-15

### Added

- Native Windows (020): every command of 001–019 runs on Windows 10 22H2 or later, Windows 11 and Windows Server 2022 or later, amd64 and arm64, from Windows PowerShell 5.1 or PowerShell 7, with the same outcomes, reason codes, JSON and exit codes as on macOS and Linux. State lives in `%LOCALAPPDATA%\ai-dev\state`, and operations that keep state work only on local NTFS volumes of fixed disks (`filesystem_unsupported` elsewhere). Git Management (008) keeps refusing on native Windows with `platform_unsupported`, now naming v0.9.0 and WSL2; `ai-dev git commit validate` works.
- `scripts/install.ps1`: installs a release on Windows as `install.sh` does (checksum, the signed attestation when `gh` is installed, the binary's version), into `%LOCALAPPDATA%\Programs\ai-dev` by default, without administrator rights and changing nothing outside the prefix.
- Release archives for Windows: `ai-dev_vX.Y.Z_windows_amd64.zip` and `ai-dev_vX.Y.Z_windows_arm64.zip`, in `SHA256SUMS` and the provenance attestation; `ai-dev update` uses them on Windows.
- `ai-dev workflow guide --shell posix|powershell`: PowerShell templates, safe to paste in Windows PowerShell 5.1 and PowerShell 7, the default on Windows. With `--shell powershell` the JSON is `ai-dev.workflow-guide/v2`; with `--shell posix`, the default elsewhere, it is unchanged.
- `ai-dev completion powershell`.

### Changed

- `golang.org/x/sys` is a direct dependency (v0.50.0), for the Windows system calls; Bubble Tea v2.2.0 and `charmbracelet/x/ansi` v0.12.0.
- Builds use Go 1.27.5.
- `scripts/install-dev.sh` marks development builds as `v0.7.1-dev+<commit>` instead of `v0.6.1-dev+<commit>`.

### Security

- On Windows, ai-dev never passes an instruction through `cmd.exe`: an agent's npm launcher is bypassed by starting `node` with its script, and any other batch launcher is refused with the new reason `unsafe_launcher`; stack generators and advisor tools may run a batch file only with arguments `cmd.exe` gives no meaning to.
- Go 1.27.5 fixes GO-2026-7038, GO-2026-7049, GO-2026-7051 and GO-2026-7052 in the standard library's `encoding/json` and `net/http`, which govulncheck reported for Go 1.27.4.

### Fixed

- Human Gates (006): a recorded decision whose `decided_at` is not an exact RFC 3339 date-time (for example a one-digit hour, `T4:32:07Z`, which Go's parser accepts) or is the zero time (`0001-01-01T00:00:00Z`) now makes the history invalid, like any other malformed entry; before, it was read as a decision. ai-dev itself never writes such values. Found by fuzzing on the new Windows CI.

## [0.7.0] - 2026-12-07

### Added

- `ai-dev update` (or `ai-dev --update`) replaces ai-dev with the latest release, verified as `scripts/install.sh` verifies it (checksum, the signed attestation when `gh` is installed, the new binary's version), with an atomic rename that leaves the old build on any failure or interrupt; `ai-dev update --check` only reports. After a command in a terminal, and in the cockpit's bottom line, ai-dev says when a newer release exists, looking it up at most once a day; `AI_DEV_NO_UPDATE_CHECK=1` turns that off. It is the first network use of ai-dev itself, limited to the project's public releases on GitHub (019).

### Changed

- `scripts/install-dev.sh` marks development builds as `v0.6.1-dev+<commit>` instead of `v0.5.3-dev+<commit>`.

## [0.6.0] - 2026-12-06

### Added

- `ai-dev new`: the Python and Django projects get a `.gitignore` with the `tests-lint-format` component, the one `uv init --vcs git` writes (Django also ignores `db.sqlite3`), since the generator runs without Git and wrote none, which left the `__pycache__` files untracked.
- `ai-dev new`: Java projects with Maven and no framework get a `.gitignore` of `target/` with the `tests-lint-format` component, since the Maven quickstart archetype writes none; `gradle init` and `spring init` write their own.

### Changed

- `ai-dev tui` shows numbered panels (Status, Features, Environment - Agents, Repository, Advisor, a detail panel and a command log) instead of tabs; `0`–`6` jump to a panel, `[`/`]` change sub-tab, and the mouse focuses, selects and scrolls but never confirms. Below 100×30 one panel is shown at a time (018).
- `scripts/install-dev.sh` marks development builds as `v0.5.3-dev+<commit>` instead of `v0.5.2-dev+<commit>`.

### Fixed

- `ai-dev new`: `make lint` and `make format` failed with `Task 'aiDevLint' not found` in the Java and Kotlin projects created with Gradle and no framework, since `gradle init` puts the code in the `app` subproject and the harness's init script configured only the root project. It now configures every project that applies the Java or Kotlin plugin, and finds Checkstyle's configuration from the root.
- `ai-dev new`: when the chosen Python version is not installed and the plan runs `uv add` (Python with `tests-lint-format`, and Django), the `language_version_missing` notice now says that `new apply` needs it and names `uv python install <version>`; before, it said that only the project's own commands would need it, and creation then failed with `generator_failed`.

## [0.5.2] - 2026-12-02

### Changed

- `scripts/install-dev.sh` marks development builds as `v0.5.2-dev+<commit>` instead of `v0.5.1-dev+<commit>`.
- The cockpit's dependencies are updated to Bubble Tea v2.1.2, Lip Gloss v2.1.1 and `charmbracelet/x/ansi` v0.11.10, patch releases with fixes only, each published at least 14 days before.

### Fixed

- `ai-dev watch` stops with `project_gone` as soon as it notices that the project directory was renamed or deleted while it updated the directories it observes; before, the notification could be lost and the removal was seen only at the next heartbeat, up to 15 seconds later.

## [0.5.1] - 2026-12-02

### Changed

- `scripts/install-dev.sh` marks development builds as `v0.5.1-dev+<commit>` instead of `v0.4.1-dev+<commit>`.
- `.gitignore` ignores the `ai-dev` binary that the README's `go build -o ai-dev ./cmd/ai-dev` leaves at the repository root.
- The README is short: what ai-dev is, its status, installation, a quick start and a map of the documentation. The rest moved unchanged to `docs/`: the command reference, the architecture and persistence, one file per feature, the security model, the known limitations and development. A test keeps each document and its Spanish translation in step, and every relative link and heading anchor resolving.
- `SECURITY.md` names the 0.5.x series as the supported one; it still said 0.1.x.
- The README's status table lists Feature 013 (Agent Catalog Expansion), which was missing from it.

### Fixed

- `ai-dev agent run` no longer ignores interrupts while it waits for a standard input that never ends, such as a pipe left open by the process that started it, even when the instruction is given as an argument: SIGINT or SIGTERM now ends the wait with `execution_failed` and the reason `instruction read interrupted`.
- `ai-dev agent run` and `ai-dev advise --ask` handle SIGTERM, and SIGHUP when the terminal closes, like SIGINT: the agent is stopped before ai-dev exits and the outcome is `execution_failed`. Before, ai-dev exited at once and left the agent running.
- `ai-dev workflow approve` and `ai-dev workflow abandon` say why a `persistence_failed` happened: a warning on standard error, `ai-dev: warning: human gate not persisted: <reason>`, names the step that failed and its error. Before, nothing said whether the lock, the read, the temporary file or the rename had failed.
- `scripts/install.sh`: Ctrl-C or SIGTERM now stops the script, after removing its download folder; before, it went on to the next step. A failed install no longer leaves `.ai-dev.new` in the destination, and `--help` also works under `curl … | sh`.
- `ai-dev watch` on Linux could keep running after the project directory was deleted. Linux reports no deletion of a directory a process still works in, so `watch` now checks the project's identity whenever any of its entries changes, and at each heartbeat.

## [0.5.0] - 2026-12-01

### Added

- **017 Project Initializer:** `ai-dev new [--project-dir PATH]` creates a project from a stack chosen step by step, through each ecosystem's official generator, and adds a harness from built-in templates. Nothing is written until the plan's digest is typed.
  - The stack catalog `stack-catalog/1` (`ai-dev new options`) offers Java and Kotlin (none or Spring Boot 4.2.0, Gradle; Maven for Java), Go, Python (none or Django 6.1.3, uv) and TypeScript and JavaScript (Vite's vanilla template or React, create-vite 9.4.0, npm). Each entry records its official source, the version verified and the date. Each step offers only options compatible with the earlier ones, and an incompatible combination is refused with the rule it breaks.
  - Four harness components, chosen per project: tests, linting and formatting; a `Makefile` and a GitHub Actions workflow with actions pinned to commits; the agent harness from 016's rules and templates; and Spec Kit with a base constitution that passes `ai-dev doctor`. `make lint` runs a linter, never a format check. Manifests are edited only with the ecosystems' own commands, shown in the plan, and no build file is edited.
  - `ai-dev new plan … --output FILE` writes a canonical plan outside the target and its Git work tree; `ai-dev new apply --plan FILE --confirm-plan sha256:DIGEST` plans the choices again, runs the generators in a hidden staging folder next to the target, verifies their output, adds the harness without replacing any generated file, and moves the result onto the absent or empty target with one rename. On any other outcome nothing reaches the target. macOS and Linux only.
  - The plan states, per step, network use, third-party code and automatic acceptance. Only two are admitted: npm's download prompt for the pinned create-vite, and Spec Kit's not-empty confirmation in its own staging folder. A notice says when the chosen language version does not seem installed.
  - After creating the project, the assistant offers `ai-dev init` and `ai-dev setup`, each run only on acceptance. `ai-dev new` itself creates no repository, writes no agent configuration and records no Workflow state.
  - The JSON contracts are `ai-dev.new-options/v1`, `ai-dev.new-plan/v1` and `ai-dev.new-result/v1`. No new dependency.

### Changed

- The top-level usage, the general help and shell completion list `new`.
- `system.Spec` gains `Env`, entries added to or replacing the parent's environment, and `ProcessGroup`, which starts the process in its own group, signals the group on cancellation and kills what it leaves when it ends (Unix only); their zero values keep today's behaviour.
- `scripts/install-dev.sh` marks development builds as `v0.4.1-dev+<commit>` instead of `v0.3.1-dev+<commit>`.

## [0.4.0] - 2026-11-28

### Added

- **015 Project Event Watch:** `ai-dev watch [--format text|json] [--feature ID]… [--debounce D] [--heartbeat D] [--environment-interval D] [--once]` observes the project and reports each change as it happens, read-only.
  - The first event is a snapshot whose objects are exactly the JSON of `workflow state`, `workflow next`, `setup show` and `doctor`. Then one event for each result that changes: feature state, artifacts and next step, features added and removed, agent configuration, environment checks, and heartbeats.
  - Events are NDJSON in the versioned contract `ai-dev.watch/v1`. A state change carries the recorded Human Gate decision only when a new history entry leads to that state, and never a gate outcome.
  - At most 1,000 events wait for a client that does not read; beyond that `resync_required` and a new snapshot follow.
  - It uses kqueue on macOS and inotify on Linux, through the standard library, with no new dependency; other platforms report `watch_unavailable`. `--once` prints the snapshot alone on any platform.
- **016 Agent Extension Advisor:** `ai-dev advise [--format text|json] [--kind KIND] [--agent ID] [--ask ID]` recommends hooks, subagents, skills, MCP servers and instruction files for the project's agents, read-only, with the evidence for each.
  - `ai-dev advise capabilities` shows the capability matrix of the eight catalog agents and five kinds, with the project location, format, official source and verified version of each entry.
  - Eight rules (`advise-rules/1`) with closed-table templates: they copy no project text and add no option that relaxes an agent's permissions. Third-party MCP servers cite their official source and are never fetched unpinned or auto-accepted. Of a Git remote only the hosting is derived; its URL is never shown or stored.
  - `ai-dev advise plan --select ID… --output FILE` writes a canonical plan outside the project, under the location rules of `init plan --output`; `ai-dev advise apply --plan FILE --confirm-plan sha256:DIGEST` writes the confirmed plan's files atomically per file, inside the project, without following links, never in `.git`, and stages nothing. Changed targets are `stale`, and an interrupted apply is `partially_applied` with exit 2. A plan records its project directory and applies nowhere else, and apply writes a target only if the built-in rules plan exactly that target for the project again.
  - `--ask ID` then runs that agent, as `agent run` does, with a fixed instruction that holds no project text and asks it to change, install or run nothing.
  - The JSON contracts are `ai-dev.advise/v1`, `ai-dev.advise-capabilities/v1`, `ai-dev.advise-plan/v1` and `ai-dev.advise-apply/v1`. No new dependency.
  - The cockpit gains an Advisor area, between Repository and Help, with plan, apply and ask actions under the usual review and confirmation; the digest is typed, never filled in.

### Changed

- The top-level usage, the general help and shell completion list `watch`, and then `advise`.
- `init plan --output` (008) also refuses a destination inside the project or a Git directory typed in another letter case on a case-insensitive filesystem, such as APFS. The check now compares directory identity as well as the path.
- `scripts/install-dev.sh` marks development builds as `v0.3.1-dev+<commit>` instead of `v0.2.2-dev+<commit>`.
- The help of `setup apply --role` lists the roles and the agents once each (`[values: ROLE: …; AGENT: …]`) instead of all 40 `ROLE=AGENT` pairs. Shell completion still offers every pair.

## [0.3.0] - 2026-11-25

### Added

- **014 Neovim Integration:**
  - `ai-dev open [--format text|json] [--line N] [--column N] -- <path>` opens a project file at a line in Neovim: in the parent Neovim when run in one of its terminals (`$NVIM`), otherwise in the foreground. It refuses absolute paths, paths outside the project and anything that is not a regular file, and a `$NVIM` that is not a local socket of the user answering as Neovim 0.11.7 or later, with no fallback. Its JSON report is `ai-dev.open/v1`.
  - The cockpit's feature actions add "Open spec", "Open plan", "Open tasks" and "Open file…", which run `ai-dev open` after the usual review and confirmation; the existing actions are unchanged.
  - A Neovim plugin in `nvim/`, installable with lazy.nvim, with an optional LazyVim preset under `<leader>i`. It shows features, environment and agents from ai-dev's JSON, asks an agent about a file or a selection with a reference (path, line range and SHA-256) and the text only when chosen, and runs next, approve, abandon and the cockpit in a Neovim terminal, each after a preview and an explicit confirmation. It requires Neovim 0.11.7 or later and ai-dev v0.3.0 or later.

### Changed

- The top-level usage, the general help and shell completion list `open`.
- `scripts/install-dev.sh` marks development builds as `v0.2.2-dev+<commit>` instead of `v0.2.1-dev+<commit>`.

## [0.2.1] - 2026-11-23

### Changed

- `scripts/install-dev.sh` marks development builds as `v0.2.1-dev+<commit>` instead of `v0.1.2-dev+<commit>`.
- Lip Gloss updated from v2.0.6 to v2.1.0 (published 2026-11-09, under the 14-day rule).

## [0.2.0] - 2026-11-23

### Added

- **013 Agent Catalog Expansion:** six more coding agents can be detected, configured for a role and run with `ai-dev agent run`: Factory Droid (`factory-droid`), Gemini CLI (`gemini-cli`), Kiro CLI (`kiro-cli`), Mistral Vibe (`mistral-vibe`), OpenCode (`opencode`) and Qwen Code (`qwen-code`). Each one met published admission criteria with evidence. ai-dev invokes each in its own non-interactive mode, with the instruction never readable as an option and with no option that relaxes its approvals, permissions or sandbox. The admission record, with every candidate evaluated, is in `specs/013-agent-catalog/research.md`.

### Changed

- `ai-dev doctor` has eight checks: `claude-code-tool` and `codex-cli-tool` are replaced by `coding-agent-tool`, which passes when any supported agent is installed and names them (`Coding agent: claude-code, gemini-cli`). Programs that read the doctor JSON report by check identifier must use the new identifier.
- `ai-dev agents`, `setup show`, the setup assistant, help, shell completion and the cockpit list the eight agents.
- `scripts/install-dev.sh` marks development builds as `v0.1.2-dev+<commit>` instead of `v0.1.0-dev+<commit>`.

## [0.1.1] - 2026-11-22

### Changed

- The public documentation (README, CHANGELOG, CONTRIBUTING and SECURITY) is in English and Spanish. English stays in the usual files and Spanish moves to `*.es.md`.

### Fixed

- `scripts/install.sh` failed on macOS under a UTF-8 locale (`arch…: unbound variable`): macOS `sh` read the `…` character as part of the variable name.
- Release binaries reported `modified` in `ai-dev version` because the archives already written to `dist/` counted as uncommitted changes; `dist/` is now ignored.

## [0.1.0] - 2026-11-22

First release.

### Added

- **001 Environment Doctor:** `ai-dev doctor` runs nine checks to tell whether the environment (Git, Spec Kit, Claude Code and Codex CLI) and the repository (Spec Kit, constitution and integrations) are ready.
- **002 Coding Agent Execution:** `ai-dev agents` lists the supported agents and `ai-dev agent run` runs one (Claude Code or Codex CLI) with an explicit instruction, without raising permissions or bypassing its sandbox.
- **003 Agent Role Selection:** `ai-dev agent select` chooses the right agent for each role in the SDD process.
- **004 Workflow State:** `ai-dev workflow state` and `ai-dev workflow transition` evaluate a feature's lifecycle state and whether a transition is valid, without changing anything.
- **005 SDD Workflow:** `ai-dev workflow next` recommends the next SDD activity (read-only).
- **006 Human Gates:** `ai-dev workflow approve` and `ai-dev workflow abandon` record explicit human decisions in `workflow-state.json`, with an atomic write and locking.
- **007 Workflow Orchestration (guided mode):** `ai-dev workflow guide` shows the next step with command templates that are safe to paste into a shell. Autonomous mode is deferred.
- **008 Git Management:** `ai-dev init` inspects, plans, applies and reconciles the supervised initialization of a Git repository, with explicit authorization, a durable audit trail and crash recovery; `ai-dev git commit validate` validates Conventional Commits messages.
- **009 CLI Help and Version:** `ai-dev help`, `ai-dev --help` and `-h` list the commands; `ai-dev version` and `--version` report the version, commit, Go version and platform, as text or JSON (`ai-dev.version/v1`).
- **010 Command Help and Shell Completion:** `ai-dev <command> --help`, `-h` and `ai-dev help <command>` show the help for one command or group (usage, arguments, options, what it changes and exit codes); `ai-dev completion bash|zsh` writes a static completion script.
- **011 Agent Detection and Role Configuration:** `ai-dev setup` (wizard), `ai-dev setup show` and `ai-dev setup apply` detect the catalog's agents, choose which ones the project works with and assign one to each role in `.ai-dev/agents.json`; `agent select` and `workflow guide` use that assignment and report its origin (`source`).
- **012 Terminal Cockpit:** `ai-dev tui` opens a keyboard-driven terminal cockpit. It shows each feature's state with the text of `workflow state` and `workflow guide`, plus that of `doctor`, `setup show` and `init inspect`, and launches the existing actions (`agent run`, `workflow approve`, `workflow abandon`, `setup`, `init`, `git commit validate`) by handing the terminal to the command, always after the exact command is reviewed and confirmed. All untrusted text is shown sanitized and the terminal is restored on every exit.
- First third-party dependencies: Bubble Tea v2.1.1 and Lip Gloss v2.0.6, pinned under the 14-day rule and checked by govulncheck.
- `scripts/install.sh` installs ai-dev from a GitHub release without Go or Git: it verifies `SHA256SUMS` and, when `gh` is installed, the provenance attestation, and accepts only `vX.Y.Z` releases.
- `scripts/install-dev.sh` builds and installs a development version (`v0.1.0-dev+<commit>`) for manual testing, and creates a sandbox project with fake agents.
- Releases with archives for macOS and Linux (amd64 and arm64), `SHA256SUMS` and a signed SLSA provenance attestation for each archive.

[Unreleased]: https://github.com/germanmunozs/ai-dev/compare/v0.8.0...dev
[0.8.0]: https://github.com/germanmunozs/ai-dev/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/germanmunozs/ai-dev/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/germanmunozs/ai-dev/compare/v0.5.2...v0.6.0
[0.5.2]: https://github.com/germanmunozs/ai-dev/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/germanmunozs/ai-dev/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/germanmunozs/ai-dev/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/germanmunozs/ai-dev/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/germanmunozs/ai-dev/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/germanmunozs/ai-dev/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/germanmunozs/ai-dev/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/germanmunozs/ai-dev/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/germanmunozs/ai-dev/releases/tag/v0.1.0
