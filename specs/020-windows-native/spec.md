# Feature Specification: Native Windows Support

**Feature Branch**: `feature/020-windows-native`

**Feature ID**: `020`

**Created**: 2026-12-08

**Status**: Implemented. Everything except Git Management on native Windows (PRs #124–#134) was released in v0.8.0; Git Management on Windows (US6, task phases 9–10, PRs #138–#142) is released in v0.9.0. The independent reviews (T086, T117, which covers T093) and the owner's checks of the Windows evidence (T085 on 2026-12-15, T094 on 2026-12-23) are recorded in tasks.md. History: approved for planning. The owner approved this specification as written, including Required Amendments A1–A6, on 2026-12-08 ("si, apruebo la spec, haz commit, push y abre el PR"). Phase 0 (LF line endings for every checkout and a non-gating Windows CI baseline) is implemented with it, because it changes no behavior of ai-dev and is needed to measure the rest. This is a declared, unauthenticated assertion.

**Input**: Today ai-dev runs on macOS and Linux only. On Windows a person must use WSL2: every operation with durable state refuses with `platform_unsupported` on native Windows, the release has no Windows archive, and the install script needs a POSIX shell. This feature makes ai-dev a native Windows program, from PowerShell and Windows Terminal, with the same features (001–019) and the same safety guarantees as on macOS and Linux, verified only on GitHub's Windows runners, because the owner has no Windows machine.

## Clarifications

### Session 2026-12-08

- **Authority record.** German Munoz, repository owner, asked on 2026-12-08 for a native Windows version of ai-dev "con todos los features que ya tiene", with the tests run on GitHub because no Windows computer or virtual machine is available, and asked for a plan before any code change. The plan was presented with recommendations and accepted the same day ("De acuerdo con tus recomendaciones, empieza con la Fase 0"). This is a declared, unauthenticated assertion.
- Q: One release with full parity, or two? → A: **Two.** v0.8.0 brings every feature except Git Management (008), which keeps refusing on native Windows with a message that names the release that will bring it and WSL2; v0.9.0 adds Git Management.
- Q: Is the Windows executable code-signed (Authenticode)? → A: **No**, for now. The archives keep the checksum and the signed provenance attestation; the unsigned binary and the SmartScreen warning it may cause are documented as a known limitation.
- Q: Which shells get the workflow guide templates (007)? → A: **PowerShell** (Windows PowerShell 5.1 and PowerShell 7) in addition to the POSIX shells. `cmd.exe` is out of scope.
- Q: Package managers (winget, Scoop)? → A: **Not in this feature**; `install.ps1` and `ai-dev update` are the supported ways.
- **Review notes that shaped this specification.**
  - Coding agents installed through npm are started on Windows through `.cmd` batch files. Windows passes the arguments of a batch file through `cmd.exe`, whose quoting rules differ from every other program's, so an instruction given as an argument could run commands the person never wrote (the "BatBadBut" class of flaws). F002 runs the person's instruction as an argument; on Windows that path needs a requirement of its own (FR-008).
  - Git for Windows reads one more system-wide configuration file than Git on macOS and Linux, and ships defaults that change line endings and symbolic links. Git Management evaluates Git's configuration exactly or refuses; it must model these, or refuse (FR-021).
  - Windows file names are case-insensitive, reserve names such as `CON` and `NUL`, drop trailing dots and spaces, and use reparse points where POSIX uses symbolic links. Every rule that refuses a symbolic link today must refuse a reparse point, and every comparison of paths must follow Windows' rules.
  - A running `.exe` cannot be overwritten on Windows, so the self-update of 019 cannot rename over the installed file as it does on macOS and Linux.
  - The repository had no line-ending attributes, so a Windows checkout would have converted every golden file and fixture to CRLF and failed for reasons unrelated to ai-dev (resolved in phase 0).

### Session 2026-12-08 (after `/speckit-analyze`)

- **Authority record.** German Munoz, repository owner, asked on 2026-12-08 for every remediation of the analysis to be applied as proposed ("si", 2026-12-08, after the remediation proposal). This is a declared, unauthenticated assertion.
- **C1:** FR-008 has two levels. The person's instruction never reaches a batch file; programs ai-dev starts with arguments it wrote itself (generators of 017, advisor tools of 016) may go through a batch file (`npm.cmd`, `gradle.bat`, `mvn.cmd`) only when every argument is in the inert set; SC-002 covers both.
- **H1:** FR-008 no longer suggests standard input, which would still pass the instruction as an argument.
- **M5:** FR-012 states the guide's JSON schema for each shell. **M6:** Windows Terminal is listed among the environments without evidence. **L2:** FR-004's configuration is conditional and on a local volume.
- **H2, M1–M4, L1, L3, L4** change the plan, research, data model, contract, quickstart and tasks only.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Install and run ai-dev from PowerShell (Priority: P1)

A developer on Windows installs ai-dev from a release with a PowerShell script, without WSL2, administrator rights or Go, and runs `ai-dev version`, `ai-dev doctor` and `ai-dev help`.

**Why this priority**: Without a native binary and an installer, no other story is reachable.

**Independent Test**: On a Windows runner, run `install.ps1` against a local stand-in for the release host, then the installed `ai-dev.exe`, and check the version, the doctor report and that nothing outside the destination directory changed.

**Acceptance Scenarios**:

1. **Given** Windows PowerShell 5.1 or PowerShell 7 on amd64 or arm64, **When** the person runs `install.ps1`, **Then** it downloads that platform's archive and `SHA256SUMS`, installs nothing if the checksum differs, verifies the provenance attestation when `gh` is installed (and says when it is not), checks that the binary reports the requested version, installs it into a per-user directory and, if that directory is not on the `PATH`, says what to add, without changing the `PATH` itself.
2. **Given** the installed ai-dev, **When** the person runs `ai-dev doctor`, **Then** it reports the Windows environment (Git for Windows, agents, Spec Kit) with the same checks, outcomes and exit codes as on macOS and Linux.
3. **Given** `install.ps1 -Uninstall`, **Then** it removes the binary only if it is ai-dev.

---

### User Story 2 - Run the SDD workflow with coding agents (Priority: P1)

A developer selects agents (`setup`), runs them (`agent run`), follows the workflow (`workflow state|next|guide`) and records human decisions (`workflow approve|abandon`) on Windows, with the same results as on macOS and Linux.

**Why this priority**: It is the core of ai-dev; everything else supports it.

**Independent Test**: With fake agents installed as `.exe` and as `.cmd` shims, run the regression suites of 002–006 and 011 on the Windows runners, including interruption and concurrent-approval cases.

**Acceptance Scenarios**:

1. **Given** an agent installed by npm as a `.cmd` shim, **When** the person runs `ai-dev agent run <agent> "<instruction>"` with an instruction containing `&`, `|`, `%`, `^`, `"` or a line break, **Then** the agent receives exactly that instruction, and no command other than the agent runs; if ai-dev cannot guarantee that for this agent, it refuses before starting anything, says why and how to proceed.
2. **Given** an agent run in progress, **When** the person presses Ctrl-C or Ctrl-Break, or closes the console window, **Then** the agent and every process it started are stopped before ai-dev exits, and the outcome is `execution_failed`, as on macOS and Linux.
3. **Given** two `workflow approve` for the same feature at the same time, **Then** exactly one decision is recorded and the record is never partial, as on macOS and Linux.
4. **Given** a feature's state, **When** the person runs `ai-dev workflow guide` in PowerShell, **Then** the commands it shows can be pasted into PowerShell and do what the text says, with the same paste-safety guarantees the POSIX templates have.

---

### User Story 3 - Use the terminal cockpit (Priority: P2)

A developer runs `ai-dev tui` in Windows Terminal or the console host, navigates with the keyboard and mouse, and runs actions after confirming them.

**Why this priority**: It is the main interface for many people, but every action it offers is reachable from the CLI.

**Independent Test**: Drive the cockpit and the setup and new-project wizards through a Windows pseudo-console on the runners; check the rendering at 80×24 and 120×36, the keys, the mouse and that a confirmed action runs the exact command it showed.

**Acceptance Scenarios**:

1. **Given** Windows Terminal or the console host, **When** the cockpit opens, **Then** panels, borders, colors, keys and mouse behave as F012 and F018 describe.
2. **Given** standard input or output is not a console, **Then** commands that need a terminal refuse as they do on macOS and Linux.

---

### User Story 4 - Watch, Neovim, advisor and new projects (Priority: P2)

A developer uses `ai-dev watch`, `ai-dev open` with Neovim and its plugin, `ai-dev advise apply` and `ai-dev new apply` on Windows.

**Why this priority**: Each is a convenience on top of the core workflow.

**Independent Test**: Run the regression suites of 014–017 on the Windows runners, with Neovim for Windows for 014.

**Acceptance Scenarios**:

1. **Given** `ai-dev watch` in a project, **When** a spec, plan, task or workflow record changes, **Then** the event is reported as on macOS and Linux.
2. **Given** Neovim running with its server, **When** the person runs `ai-dev open`, **Then** the file opens in that Neovim only if its endpoint is owned by the current user; any other endpoint is refused.

---

### User Story 5 - Update ai-dev in place (Priority: P2)

A developer runs `ai-dev update` on Windows and the running `ai-dev.exe` is replaced by the latest release, verified as on macOS and Linux.

**Why this priority**: It keeps Windows users current; installing again with `install.ps1` is the fallback.

**Independent Test**: Against the local release stand-in, run the 019 update and tampering suites on the Windows runners, including interruption at each step.

**Acceptance Scenarios**:

1. **Given** an older installed release, **When** the person runs `ai-dev update`, **Then** the installed file reports the latest release afterwards, and the next start of ai-dev removes any file left by the replacement.
2. **Given** a failure or Ctrl-C at any step, **Then** the installed ai-dev works and reports the version it had, and no downloaded or staged file remains.

---

### User Story 6 - Initialize Git repositories (Priority: P3, release v0.9.0)

A developer runs `ai-dev init …` and `ai-dev git commit validate` on Windows with Git for Windows, with the guarantees of 008.

**Why this priority**: Git Management has the strictest guarantees; it ships in the second release, and until then it refuses clearly.

**Independent Test**: Run the 008 suites with real Git for Windows (the runners' Git and the minimum version) on NTFS, including the crash, interruption, concurrency and fault matrices.

**Acceptance Scenarios**:

1. **Given** v0.8.0 on native Windows, **When** the person runs `ai-dev init`, **Then** it refuses with `platform_unsupported`, changes nothing, and says that native support arrives in v0.9.0 and that WSL2 works today.
2. **Given** v0.9.0, a project on a local NTFS volume and Git for Windows 2.45 or later in a verified layout, **When** the person plans and applies an initialization, **Then** the result and every guarantee of 008 hold as on macOS and Linux.
3. **Given** a project on a network share, a FAT or exFAT volume, a removable drive, or a Git layout ai-dev cannot evaluate exactly, **Then** the operation refuses with the same reasons as on macOS and Linux (`filesystem_unsupported`, `attributes_incompatible`).

---

### Edge Cases

- Windows 10 before 22H2, 32-bit Windows, Windows on ARM before Windows 11: unsupported; stateful operations refuse with `platform_unsupported` and the release offers no archive for 32-bit.
- The project or the state directory is on a network share (`\\server\share`), a mapped network drive, a FAT/exFAT or removable volume: stateful operations refuse with `filesystem_unsupported`, as for `9p` under WSL2 today.
- A path component that is a junction, symbolic link or other reparse point where 001–019 refuse a symbolic link: refused the same way.
- Two names that differ only in case, a reserved name (`CON`, `NUL`, `COM1`, …), a name ending in a dot or space, or an 8.3 short name standing for a long one: compared and refused under Windows' rules, never silently treated as different files.
- An agent available only as a `.bat` or `.cmd` file for which no safe start exists: refused before anything runs (FR-008).
- The console window is closed during an agent run, a wizard or the cockpit: handled as SIGHUP is today; nothing is half written.
- `ai-dev.exe` is in use by another ai-dev process (the cockpit, `watch`) during an update: the replacement still succeeds; the other process keeps its build until it restarts.
- An antivirus or indexer holds a file open briefly during an atomic replace: the operation retries within a bounded time, then fails with a reason, leaving the previous content.
- The checkout used by CI has `core.autocrlf=true`: every text file remains LF (phase 0).
- WSL2: still supported as before; a Windows `ai-dev.exe` run on a project under `\\wsl$\…` is on a network path and refuses stateful operations.

## Requirements *(mandatory)*

### Functional Requirements

**Platform**

- **FR-001**: ai-dev MUST run natively on Windows 10 22H2 or later, Windows 11 and Windows Server 2022 or later, on amd64 and arm64, from Windows PowerShell 5.1, PowerShell 7, Windows Terminal and the console host.
- **FR-002**: On native Windows, every command of 001–019 MUST give the same outcomes, reason codes, JSON shapes and exit codes as on macOS and Linux, except where this specification states a Windows-specific behavior (paths shown with `\`, PowerShell templates, `install.ps1`) or a deferral (FR-020).
- **FR-003**: Operations with durable state MUST work only on local NTFS volumes of fixed disks, and MUST refuse with `filesystem_unsupported` elsewhere. Platforms other than macOS, Linux and supported Windows MUST keep failing closed with `platform_unsupported`.
- **FR-004**: Per-person state and caches MUST live under the person's local application data, and a per-person configuration, if one is added, under the person's roaming application data, outside any project, on a local volume (FR-003), and MUST be accessible only to that person, the system and administrators.
- **FR-005**: Every rule of 001–019 that refuses a symbolic link MUST also refuse any other reparse point; every comparison of paths MUST follow Windows' rules (case-insensitive, reserved names, trailing dots and spaces, short names).

**Durability and concurrency**

- **FR-006**: Every atomic write of 001–019 MUST, on Windows, leave either the complete previous content or the complete new content after a crash or power loss at any moment, with the data flushed to the disk before it is reported as written.
- **FR-007**: Every exclusive operation of 001–019 (gate records, configuration, plan outputs) MUST, on Windows, exclude a concurrent ai-dev process as it does on macOS and Linux, and release the exclusion when a process dies.

**Agents and processes**

- **FR-008**: ai-dev MUST NEVER pass a person's instruction (002) through `cmd.exe` command-line parsing. An agent installed as a batch file MUST be started through the program the batch file runs, without the batch file, when ai-dev can determine that program exactly; otherwise `agent run` MUST refuse before starting anything, with the reason `unsafe_launcher`, and say how to proceed (install the agent's native executable, or an npm version whose launcher ai-dev recognizes). Any other program ai-dev starts through a batch file (stack generators of 017, advisor tools of 016) MAY be started through it only when every argument consists solely of characters to which `cmd.exe` gives no meaning (`A–Z a–z 0–9 . _ : / \ = @ + - ,`); otherwise ai-dev MUST refuse with `unsafe_launcher` before starting anything.
- **FR-009**: Interrupting ai-dev (Ctrl-C, Ctrl-Break, closing the console, stopping the process) during an agent run, a stack generator (017) or any other child MUST stop that child and every process it started before ai-dev exits, as on macOS and Linux (F002-FR-025).
- **FR-010**: Programs MUST be found by name as Windows finds them (the `PATH` and the executable extensions), and the program found MUST be the one reported by `doctor`, `agents` and `setup`.

**Terminal, guide and completion**

- **FR-011**: The cockpit (012, 018) and the wizards (011, 017) MUST work in Windows Terminal and the console host with the keys, mouse, sizes and confirmation rules of their specifications.
- **FR-012**: `ai-dev workflow guide` MUST offer PowerShell templates, selected with a `--shell posix|powershell` option whose default is `powershell` on Windows and `posix` elsewhere. Pasted into Windows PowerShell 5.1 or PowerShell 7, they MUST meet the paste-safety guarantees of F007 for POSIX shells. `cmd.exe` is not supported. The POSIX report, text and JSON, is unchanged (`ai-dev.workflow-guide/v1`); a PowerShell report is `ai-dev.workflow-guide/v2`, the v1 fields plus a `shell` field.
- **FR-013**: `ai-dev completion powershell` MUST print a completion script for PowerShell covering what the other completions cover (F010).

**Watch, Neovim, advisor, new projects**

- **FR-014**: `ai-dev watch` MUST report on Windows the events it reports on macOS and Linux, with the same limits and failure reasons.
- **FR-015**: `ai-dev open` MUST dial a Neovim endpoint on Windows only when it is a local named pipe owned by the current user, and the Neovim plugin MUST work on Windows.
- **FR-016**: `ai-dev advise apply` and `ai-dev new apply` MUST work on Windows with the guarantees of 016 and 017.

**Distribution and update**

- **FR-017**: Each release MUST include a `.zip` archive for Windows amd64 and Windows arm64 containing `ai-dev.exe`, listed in `SHA256SUMS`, with a signed provenance attestation, built reproducibly like the other archives.
- **FR-018**: `scripts/install.ps1` MUST provide on Windows what `scripts/install.sh` provides on macOS and Linux (version selection, destination, uninstall, checksum, attestation when `gh` exists, version check, atomic installation), MUST NOT require administrator rights, and MUST NOT change the `PATH`, the profile, configuration or credentials.
- **FR-019**: `ai-dev update` MUST work on Windows with the guarantees of 019 (FR-004–FR-012), replacing the running `ai-dev.exe` so that on every failure or interruption the previous build stays installed and working; any file left by a completed replacement MUST be removed on a later start.

**Git Management**

- **FR-020**: In v0.8.0, Git Management (008) MUST keep refusing on native Windows with `platform_unsupported`, changing nothing, and the message MUST name the release that will support it and WSL2.
- **FR-021**: In v0.9.0, Git Management MUST work on native Windows with Git for Windows 2.45 or later in a layout ai-dev verifies, with every guarantee of 008, evaluating every configuration and attribute source Git for Windows reads; any layout or source it cannot evaluate exactly MUST be refused with `attributes_incompatible`.

**Verification and compatibility**

- **FR-022**: The CI MUST run the gates (format, vet, build, tests, race detector where the platform supports it, fuzzing, static analysis) on Windows amd64 and arm64 runners, and, from the end of phase 1, those jobs MUST be required checks. A manually started workflow MUST produce an evidence report of every feature exercised end to end on Windows.
- **FR-023**: Every requirement of 001–019 MUST hold unchanged on macOS and Linux, and WSL2 MUST remain supported.

### Required Amendments

**Approved and applied (2026-12-08)** with this specification. The specifications of Features 002, 007, 010, 014 and 019 record A2–A6 in a Clarifications session dated 2026-12-08; A1 is recorded here only, since it is a rule over every feature. Until each feature's part of Feature 020 ships, ai-dev behaves as before on that feature.

| # | Specification | Change |
|---|---|---|
| A1 | 001–019, every "native Windows refuses" clause | Native Windows is supported under F020-FR-001–FR-003; Git Management until v0.9.0 under F020-FR-020 |
| A2 | 002 Coding Agent Execution | Adds F020-FR-008 (no `cmd.exe` parsing of values ai-dev did not write) and its reason code |
| A3 | 007 Workflow Orchestration | Adds the PowerShell templates and `--shell` (F020-FR-012) |
| A4 | 010 Command Help and Shell Completion | Adds `completion powershell` (F020-FR-013) |
| A5 | 014 Neovim Integration | Adds named-pipe endpoints on Windows (F020-FR-015) |
| A6 | 019 Self-Update | Windows archives and the Windows replacement (F020-FR-017, FR-019); the `platform_unsupported` refusal no longer applies to supported Windows |

### Key Entities

- **Supported Windows Environment**: a Windows version, architecture and console from FR-001, with a local NTFS volume on a fixed disk.
- **Batch Launcher**: a `.cmd` or `.bat` file that starts an agent or a tool; never given an instruction (FR-008).
- **Windows Release Archive**: `ai-dev_vX.Y.Z_windows_<arch>.zip` with `ai-dev.exe`, its checksum and attestation.
- **Windows Evidence Report**: the output of the manually started workflow, per feature and per runner.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The full test suites of 001–019 (and of 008 from v0.9.0) pass on Windows amd64 and arm64 runners, with no test skipped on Windows that runs on macOS or Linux, except the skips listed and justified in the plan.
- **SC-002**: For a corpus of hostile instructions (every `cmd.exe` metacharacter, quotes, `%VAR%`, line breaks, very long values), each started through `.exe` and `.cmd` agents, 0 commands other than the agent run and every instruction reaches the agent byte for byte, or the run is refused before starting; and every generator or tool argument outside the inert set of FR-008 is refused before anything starts.
- **SC-003**: For interruption at each step of an agent run, an update and an atomic write, 0 child processes remain, 0 partial files exist and the previous state is intact, in 100% of runs.
- **SC-004**: Every PowerShell template of the paste corpus produces, in Windows PowerShell 5.1 and PowerShell 7, exactly the arguments the guide states, in 100% of cases.
- **SC-005**: A person on Windows goes from no ai-dev to `ai-dev doctor` with one documented `install.ps1` invocation, without administrator rights.
- **SC-006**: On macOS and Linux, every existing suite passes unchanged and the release archives for those platforms are byte-identical to what the current workflow would build from the same commit.

## Assumptions

- GitHub's `windows-latest` (Windows Server 2025) and `windows-11-arm` runners are representative of the supported Windows versions; Windows 10 22H2 desktop, the console host and Windows Terminal under interactive use (the CI drives the console through a pseudo-console) have no evidence of their own and are documented as such until someone runs the evidence workflow's steps on them.
- The runners' work volume is local NTFS on a fixed disk; the CI checks it, as it checks ext4 on Linux.
- `golang.org/x/sys`, already in the module graph through the cockpit's dependencies, becomes a direct dependency under the dependency policy; no other module is added.
- Agents' own behavior on Windows (their installers, their own use of shells) is theirs; ai-dev guarantees only how it starts them.
- Messages stay in English, like the rest of the CLI; paths in messages use Windows separators on Windows.
- Out of scope: `cmd.exe` templates, Authenticode signing, winget and Scoop, 32-bit Windows, Windows on ARM before Windows 11, ReFS and Dev Drive volumes (they refuse with `filesystem_unsupported` until evidence exists), and changing anything about WSL2.
- Releases: v0.8.0 (everything except Git Management on Windows), then v0.9.0 (Git Management on Windows); the plan confirms the phase split.
