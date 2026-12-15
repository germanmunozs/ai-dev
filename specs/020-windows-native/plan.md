# Implementation Plan: Native Windows Support

**Branch**: `feature/020-windows-native` | **Date**: 2026-12-08 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/020-windows-native/spec.md`

**Approval**: The owner approved this plan, with its research, data model, contract and quickstart, on 2026-12-08 ("si, apruebo el plan, haz commit y ejecuta /speckit-tasks"). This is a declared, unauthenticated assertion.

## Summary

Make ai-dev a native Windows program with every feature of 001–019, in two releases: v0.8.0 without Git Management on Windows, v0.9.0 with it. The POSIX code stays as it is; each package that has a `*_posix.go` or `*_unix.go` file gains a `*_windows.go` file beside it, and one new Windows-only leaf package, `internal/winfs`, holds the primitives four packages share (owner-only directories, volume checks, reparse-point and name rules, sharing-tolerant replace). Agents installed as npm `.cmd` shims are started through their interpreter, never through `cmd.exe`. The guide gains PowerShell templates, the completion a PowerShell script, the release `.zip` archives and `install.ps1`, and `update` a Windows replacement. All evidence comes from GitHub's `windows-latest` and `windows-11-arm` runners; the phase 0 baseline (PR #124) is the starting point.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)

**Primary Dependencies**: standard library; `golang.org/x/sys` v0.47.0 promoted from indirect to direct, for `windows` only (R-01); no new module. Bubble Tea v2 and Lip Gloss v2 already support the Windows console.

**Storage**: no new format. Per-person state under `%LOCALAPPDATA%\ai-dev\state` with an owner-only DACL (R-06); project files as today.

**Testing**: `go test ./...` on macOS, Linux and both Windows runners; race detector on macOS, Linux and Windows amd64; ConPTY harness for terminal tests (R-12); PowerShell 5.1 and 7 paste tests (R-13); Go-built test fixtures instead of shell scripts (R-20); `windows-evidence` workflow for end-to-end scenarios ([quickstart.md](quickstart.md)).

**Target Platform**: macOS and Linux unchanged; Windows 10 22H2+, Windows 11, Windows Server 2022+, amd64 and arm64, NTFS on fixed disks.

**Project Type**: CLI

**Performance Goals**: none new; the 1-second notice bound of 019 and the cockpit's responsiveness hold on Windows.

**Constraints**: no `cmd.exe` parsing of values ai-dev did not write (FR-008); macOS and Linux behavior and outputs byte-identical (FR-023); no administrator rights for anything (FR-018); a test skips on Windows only for a reason in the skip list below (R-19).

**Scale/Scope**: roughly 2,500–3,500 lines of Windows code and tests for v0.8.0 (largest: `internal/winfs`, `internal/system`, the ConPTY harness, `install.ps1`), plus Git Management for v0.9.0 sized by its addendum (R-21).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status |
|---|---|
| I. Specification First | PASS: spec approved by the owner on 2026-12-08, Amendments A2–A6 applied to the specs of 002, 007, 010, 014 and 019 (`429c01b`). Git Management's Windows design is deferred to a research addendum that the owner approves before phase 7 starts (R-21) |
| II. Architecture Before Framework | PASS: the design follows the spec's guarantees; each Windows mechanism is chosen as the equivalent of the POSIX mechanism a guarantee rests on (flock → LockFileEx, process group → Job Object, 0o700 → DACL), recorded in research |
| III. Simplicity and YAGNI | PASS with one tracked item: per-package `*_windows.go` files, no cross-platform abstraction layer; one shared Windows-only package (Complexity Tracking) |
| IV. Testable by Design | PASS: every requirement has a CI test on Windows runners; the owner's manual checks become scenarios of an evidence workflow ([quickstart.md](quickstart.md)); what stays without evidence is listed |
| V. Security by Design | PASS: threats and mitigations below; the batch-launcher rule (FR-008) is the main new security decision and is the owner's (spec, 2026-12-08); the independent review covers it |
| VI. Observability by Design | PASS: no new runtime telemetry; every Windows refusal has a reason code; the evidence report records each scenario's command, output and exit code |
| VII. Reproducibility | PASS: Windows CI from version-controlled workflows with pinned actions and SHA-256-pinned tools (Neovim, PortableGit); reproducible `.zip` archives (R-18) |
| VIII. AI-Assisted Engineering | PASS: implemented by Claude Code; an independent review of each phase's security-relevant code (R-10, R-11, R-06, R-17) before its PR is merged, recorded in tasks.md with findings and resolution |
| IX. Human Authority | PASS: the owner approves this plan, the R-21 addendum, each phase PR and each release; nothing here changes who decides what in ai-dev itself |

### Threats (Constitution V)

| Threat | Mitigation |
|---|---|
| Instruction injected into `cmd.exe` through an npm `.cmd` shim (BatBadBut) | batch files are never started; exact `cmd-shim` templates are bypassed to their interpreter; anything else is `unsafe_launcher` (R-10). Hostile corpus with a sentinel (SC-002) |
| A generator or tool argument reaching `cmd.exe` through `npm.cmd`, `gradle.bat` or `mvn.cmd` | only ai-dev's catalog arguments, from validated metadata, and only when every argument is in the inert set (R-10, second level); a test keeps the catalog inside it |
| A malicious `.cmd` that imitates a shim to redirect to another script | the script must resolve inside the shim's own directory tree and be a regular file; the interpreter must be an `.exe` found as Windows finds programs (R-10) |
| Agent leaves processes running after cancel or after ai-dev exits | suspended start into a Job Object with kill-on-close (R-11) |
| Another local user reads or plants per-person state | protected owner-only DACL, owner validated before use (R-06) |
| Junction or symlink redirects a write out of the project or state root | `os.Root` handle-relative operations; every reparse point refused where a symlink is (R-03, R-08) |
| Name aliasing (`CON`, trailing dot, case, 8.3, ADS) makes two names one file or hides data | name rules and final-path comparison (R-08) |
| A foreign or remote Neovim endpoint receives the person's file paths | local named pipe only, owner SID and server process user checked, identification-level impersonation (R-16) |
| A network or WSL path gives weaker locking and rename semantics | volume checks from the handle (R-07) |
| Tampered Windows archive | the same checksum, attestation and version checks as 019; `install.ps1` mirrors `install.sh` (R-17, R-18) |
| Interrupted update leaves no working `ai-dev.exe` | rename-old, rename-new, rename-back on failure (R-17) |
| Antivirus holding a file breaks an atomic write | bounded retry, previous content kept (R-04) |

Residual risks, documented in `docs/known-limitations.md`: the rename of an atomic write may not survive a power loss on Windows (previous content returns; R-03); the binary is not Authenticode-signed (owner's decision); Windows 10 desktop and the classic console host have no evidence of their own.

Post-design re-check: PASS. One complexity item tracked below.

## Design

### Architecture

```text
internal/winfs              (new, Windows only; empty elsewhere)
  dacl.go       MkdirOwnerOnly, ValidateOwnerOnly                     R-06
  volume.go     CheckVolume(handle) → NTFS + fixed, else filesystem_unsupported  R-07
  names.go      ValidName, SameFile (final path, case-insensitive)    R-08
  reparse.go    IsReparsePoint(handle)                                R-08
  replace.go    OpenShared, RenameRetry (≤ 2 s on sharing errors)     R-04

per package, beside the existing POSIX files:
  internal/system      procgroup_windows.go (Job Object, suspended start, CTRL_BREAK)  R-11
                       launcher_windows.go  (batch-launcher resolution)                R-10
  internal/app         terminal_windows.go (GetConsoleMode)                            R-12
  internal/gatestore   lock_windows.go, commit_windows.go (LockFileEx, no dir sync)    R-03, R-05
  internal/configstore write_windows.go                                                R-03, R-06
  internal/update      install_windows.go (zip, rename-swap, cleanup), cache via winfs R-17, R-04
  internal/fswatch     rdcw_windows.go (ReadDirectoryChangesW)                         R-15
  internal/editor      endpoint_windows.go, dial_windows.go (named pipe)               R-16
  internal/gitprocess  locate.go (PATHEXT)                                             R-09
  internal/gitmanager  statepaths.go (windows → %LOCALAPPDATA%)                        R-06
  internal/report      PowerShell quoting and templates                                R-13
  internal/app         completion (powershell), workflow guide --shell                 R-13, R-14
  internal/adviseapply, internal/stackapply   *_windows.go (same rules, launcher rule) FR-016
  (v0.9.0) internal/gitstore, internal/gitmanager, internal/gitprocess  *_windows.go   R-21

scripts/install.ps1         (new)                                                       R-18
.github/workflows/ci.yml    windows job grows per phase; static analysis GOOS=windows   R-19
.github/workflows/release.yml  windows zips                                             R-18
.github/workflows/windows-evidence.yml  (new, workflow_dispatch)                        R-19
```

The `*_other.go` files keep failing closed for every other platform; their build tags exclude `windows` as each package gains its Windows file.

### Key decisions

| Decision | Requirement | Research |
|---|---|---|
| `x/sys/windows` as the only new direct dependency | Constitution III, dependency policy | R-01 |
| `*_windows.go` per package + one shared leaf package | Constitution III | R-02 |
| Keep `os.Root`; no directory sync on Windows | FR-006 | R-03 |
| Share-delete reads, bounded rename retry | FR-006 | R-04 |
| LockFileEx | FR-007 | R-05 |
| Owner-only DACL, `%LOCALAPPDATA%` | FR-004 | R-06 |
| NTFS on fixed disks only | FR-003 | R-07 |
| Reparse points as symlinks; Windows name rules | FR-005 | R-08 |
| PATHEXT in LocateGit | FR-010 | R-09 |
| npm shims bypassed to their interpreter; else `unsafe_launcher` | FR-008 | R-10 |
| Suspended start into a Job Object; CTRL_BREAK | FR-009 | R-11 |
| GetConsoleMode; ConPTY test harness | FR-011 | R-12 |
| PowerShell single-quote literals; v2 schema only for PowerShell | FR-012, FR-023 | R-13 |
| Native argument completer | FR-013 | R-14 |
| ReadDirectoryChangesW | FR-014 | R-15 |
| Named pipe with owner and server checks | FR-015 | R-16 |
| Rename-old / rename-new swap | FR-019 | R-17 |
| Reproducible zips, `install.ps1` | FR-017, FR-018 | R-18 |
| Windows CI as required checks; evidence workflow | FR-022 | R-19 |
| Git Management by a measured addendum | FR-020, FR-021 | R-21 |

### Delivery phases

One pull request per phase into `dev`, as for 019. The phase numbers here replace the provisional ones of the owner's plan of 2026-12-08: distribution moves before Git Management, because v0.8.0 ships without it.

| Phase | Content | Ends with |
|---|---|---|
| 0 | LF attributes, tests compile for Windows, non-gating Windows job, spec | done (PR #124) |
| 1 | Foundations: `x/sys` direct; `internal/winfs`; test-harness fixes of R-20 (`.exe`, Go fixtures, skip list and its sourcecheck, ACL-based unreadable fixtures); baseline bugs (LocateGit PATHEXT, watch path cleaning, update state dir and cache, guide side-effect investigation); Job Object launcher; terminal detection | the `windows` job green on both runners and made a required check |
| 2 | Core features: gate store and config store on Windows (002–006, 011), the batch-launcher rule in `agent run`, `doctor`, `agents`, `setup`, PowerShell guide templates and paste tests, `completion powershell` | US2 passes on Windows |
| 3 | Cockpit and wizards: ConPTY harness, 012/018 PTY suites, setup and new-project wizards, notice | US3 passes on Windows |
| 4 | Watch (RDCW backend), Neovim (named pipes, plugin, CI Neovim), advise apply, new apply | US4 passes on Windows |
| 5 | Distribution: release zips, `install.ps1` + PSScriptAnalyzer, update on Windows, `windows-evidence.yml` | US1 and US5 pass; first evidence report |
| 6 | Docs (README, docs/*, EN and ES), known limitations, Git Management's v0.9.0 message, CHANGELOG; owner reads the evidence report; independent review; release v0.8.0 | v0.8.0 published |
| 7 | Git Management: R-21 addendum (owner approval), `gitstore`/`gitmanager`/`gitprocess` on Windows, `git-minimum-windows`, the 008 fault, crash and interruption matrices on NTFS | US6 passes on Windows |
| 8 | Docs, evidence report with scenario 11, independent review, release v0.9.0 | v0.9.0 published |

### Windows skip list

A test may skip on Windows only with one of these reasons (R-19); a sourcecheck test rejects any other skip.

| Reason | Example |
|---|---|
| The file name cannot exist on NTFS | control characters, `*`, `?`, `:` and `"` in fixture names |
| The test asserts POSIX shell behavior | the POSIX paste corpus in sh, dash, bash and zsh (PowerShell has its own) |
| The test asserts a POSIX-only mechanism directly | `flock`, `kill(2)` on a pid, FIFOs, file modes as permissions (each has a Windows counterpart test) |
| The test asserts exact terminal bytes | escape sequences that ConPTY rewrites (the rendered-text assertion runs instead) |
| The race detector on arm64 | `windows/arm64` has no race detector; `windows/amd64` runs it |
| Not yet on Windows (`not-yet: Txxx`, added in phase 1) | a test of a story a later phase brings to Windows; the reason names that task, which must still be open in tasks.md, and which removes the skip. None may remain at v0.9.0 (T094) |
| A missing optional tool (`tool-missing:`, added in phase 4) | npm or PowerShell absent on a developer's machine; in CI the same test fails instead |

### Changes outside the new code

- `internal/*/…_other.go` build tags: exclude `windows` where a Windows file is added.
- Existing tests: binary helper adds `.exe`; shell-script fixtures replaced by Go programs (`internal/testutil/fakeagent`, `…/sentinel`, `…/fakenvim`); `chmod 000` fixtures through a helper with a Windows deny-ACL implementation.
- `go.mod`: `golang.org/x/sys` moves to the direct `require` block (no version change).
- `docs/commands(.es).md` (`--shell`, `completion powershell`, `unsafe_launcher`), `docs/security-model(.es).md` (batch launchers, DACLs, named pipes, Job Objects), `docs/known-limitations(.es).md` (R-03 window, unsigned binary, unevidenced Windows variants; WSL2 no longer the only way), `docs/architecture(.es).md` (Windows files and `internal/winfs`), `docs/development(.es).md` (Windows CI, evidence workflow, `x/sys` direct), new `docs/features/020-windows-native(.es).md`, README(.es) (platforms, `install.ps1`, status row), CHANGELOG(.es) `[Unreleased]`, `SECURITY(.es).md` (supported platforms).

### Rollback and recovery

Required by the constitution before each release is authorized.

- **macOS and Linux users**: every POSIX file is unchanged and FR-023 is a CI gate (SC-006), so v0.8.0 adds no new risk for them beyond an ordinary release; the way back is `sh install.sh --version v0.7.x`.
- **A Windows defect in v0.8.0**: Windows users installed with `install.ps1`, which installs any listed release: `install.ps1 -Version vX.Y.Z` reinstalls an earlier Windows release once one exists; for v0.8.0 itself, WSL2 remains the documented fallback. A serious defect: mark the release as a pre-release, as in 019, so `/releases/latest` and `update` stop offering it; publish a patch.
- **A defective Windows `update`**: `install.ps1` does not run the installed binary, so it is an independent way forward.
- **A defective batch-launcher rule** (an agent refused that should run): the refusal is fail-closed and changes nothing; the person runs the agent directly, or ai-dev from WSL2, until a patch release.
- **Git Management in v0.9.0**: until it ships, v0.8.0 refuses; if v0.9.0's Windows Git Management proves defective, a patch release can restore the v0.8.0 refusal on Windows alone without touching macOS and Linux.
- **Phase PRs**: each phase is one PR into `dev`; reverting a phase's merge commit restores the previous state, because no phase changes a stored format.

## Quality Gates

| Gate | How | Pass condition |
|---|---|---|
| Format | `gofmt -l .` on every runner | no output |
| Vet | `go vet ./...` on every runner | exit 0 |
| Build | cross-builds (existing step) and native build on each runner | exit 0 |
| Tests | `go test -count=1 ./...` on macOS, Linux, `windows-latest`, `windows-11-arm` | exit 0, skips only from the skip list |
| Race | `go test -race` on macOS, Linux, `windows-latest` | exit 0 |
| Fuzz | existing targets on Linux and `windows-latest`; new `FuzzWindowsName`, `FuzzPowerShellQuote`, `FuzzCmdShim` | no failure in 20 s each |
| Static analysis | staticcheck for linux, darwin and windows; govulncheck | exit 0; no reachable vulnerability |
| Scripts | shellcheck (existing); PSScriptAnalyzer on `install.ps1` with errors and warnings gated | no finding |
| Dependencies | `git diff main -- go.mod go.sum` | only `golang.org/x/sys` moved to the direct block |
| macOS/Linux unchanged | existing suites; `workflow guide --format json` golden files; release archives for darwin and linux rebuilt from the same commit compared with the current workflow's | pass; byte-identical (SC-006) |
| Paste safety | PowerShell corpus in 5.1 and 7 | 100% (SC-004) |
| Batch launchers | hostile corpus with sentinel | 0 extra commands (SC-002) |
| Interruption | agent run, update, atomic writes at each step | 0 leftovers (SC-003) |
| Evidence | `windows-evidence` on both runners | every scenario passes; owner's reading recorded in tasks.md |
| Review | independent review of each phase's security-relevant code | findings resolved, recorded in tasks.md |

## Project Structure

### Documentation (this feature)

```text
specs/020-windows-native/
├── spec.md
├── plan.md                 # this file
├── research.md             # R-01 … R-21 (R-21: addendum before phase 7)
├── data-model.md           # environment, volume, DACL, names, launcher, process tree, shell, archive, swap, report
├── quickstart.md           # CI evidence and the windows-evidence scenarios
├── contracts/
│   └── windows-cli.md      # unsafe_launcher, --shell, completion powershell, reason codes, install.ps1, assets
├── checklists/
│   └── requirements.md
└── tasks.md                # /speckit-tasks
```

### Source Code (repository root)

```text
internal/winfs/                         # new, Windows only
internal/system/        procgroup_windows.go  launcher_windows.go  (+ tests)
internal/app/           terminal_windows.go  completion.go  workflowguide.go  ptyharness_{posix,windows}_test.go
internal/gatestore/     lock_windows.go  commit_windows.go
internal/configstore/   write_windows.go
internal/update/        install_windows.go  cache.go
internal/fswatch/       rdcw_windows.go
internal/editor/        endpoint_windows.go  dial_windows.go
internal/gitprocess/    locate.go
internal/gitmanager/    statepaths.go
internal/report/        PowerShell quoting and templates
internal/adviseapply/, internal/stackapply/   apply_windows.go
internal/testutil/      fakeagent/  sentinel/  fakenvim/  (Go fixtures)
scripts/install.ps1
.github/workflows/      ci.yml  release.yml  windows-evidence.yml
(v0.9.0) internal/gitstore/, internal/gitmanager/, internal/gitprocess/  *_windows.go
```

**Structure Decision**: Windows code sits beside the POSIX code it mirrors, in the package that owns the guarantee, as the repository already does for darwin and linux. The only new package is `internal/winfs`, because four packages need the same security-relevant primitives.

## Complexity Tracking

| Item | Why needed | Simpler alternative rejected because |
|---|---|---|
| New package `internal/winfs` | owner-only DACLs, volume checks, reparse and name rules, and sharing-tolerant replace are needed identically by `configstore`, `gatestore`, `update` and (v0.9.0) `gitstore` | one copy per package would mean four reviews of the same security-sensitive code and four places for them to drift |
