# Quickstart: validate native Windows support

The owner has no Windows machine, so every check here runs on GitHub's Windows runners. The "manual" steps of earlier features become scenarios of the `windows-evidence` workflow, whose report the owner reads instead of running them.

## Prerequisites

- The CI of [plan.md](plan.md#quality-gates) on the pull request.
- For the evidence report: GitHub → Actions → `windows-evidence` → *Run workflow* on the branch or tag; or `gh workflow run windows-evidence.yml --ref <branch>`, then `gh run download <run-id>` to get one report per runner (`windows-latest`, `windows-11-arm`).

## Automated gates

The `windows` job runs the whole suite on both runners. The feature's own evidence is in:

- `internal/winfs`: owner-only directories (DACL created and validated), volume checks (NTFS fixed accepted; a `subst`ed path, a UNC path and a mapped drive refused), reparse-point detection (junction, symbolic link), reserved names, sharing-tolerant replace under concurrent readers (R-03–R-08).
- `internal/system`: Job Object launch, suspended start, CTRL_BREAK cancellation, leftovers killed on `Wait`, console-close grace (R-11), and the batch-launcher resolution against pinned `cmd-shim` fixtures and hostile batch files (R-10, SC-002).
- `internal/gatestore`, `internal/configstore`, `internal/update`: their existing concurrency, crash and fault suites on NTFS (SC-003).
- `internal/report` and `internal/app`: the paste corpus in `powershell.exe` 5.1 and `pwsh` 7 (SC-004); `--shell`; `completion powershell`.
- `internal/app` (ConPTY harness): cockpit, setup and new-project wizards, notice.
- `internal/fswatch`, `internal/watch`, `internal/editor`: ReadDirectoryChangesW backend; named-pipe endpoint ownership with a pipe created by another user denied; Neovim tests with both pinned versions.
- `cmd/ai-dev`: the built `ai-dev.exe` contract tests; update of a copy of itself from a local release stand-in, including interruption at each step (SC-003); `install.ps1` against the same stand-in in both PowerShells (SC-005).

## Evidence scenarios (`windows-evidence`, per runner)

Each scenario records its command, exit code and output in the report. "As on Linux" means the same outcome, reason code and exit code as the `ubuntu-latest` run of the same scenario in the same workflow.

1. **Install.** `install.ps1` from the commit's archive served locally: checksum verified, the attestation note, `ai-dev.exe version --format json` reports the build; `-Uninstall` removes it. Both PowerShells.
2. **Doctor and agents.** `ai-dev doctor`, `ai-dev agents`, `ai-dev setup show` with a fake agent installed as `.exe`, one as an npm `.cmd` shim, one as an unrecognized `.cmd`: the last is reported with `unsafe_launcher`.
3. **Agent run.** `ai-dev agent run` with each hostile instruction of the corpus through the npm-shim agent: the fake agent records its arguments byte for byte; a sentinel program proves nothing else ran. The unrecognized `.cmd`: refused, nothing started.
4. **Interrupt.** `ai-dev agent run` with a fake agent that starts a grandchild; CTRL_BREAK to ai-dev: exit 1, `execution_failed`, no process of the tree remains.
5. **Workflow.** `workflow state`, `next`, `guide` (both shells, pasted into the matching shell and executed), `approve`, `abandon`, and two concurrent `approve`: as on Linux.
6. **Cockpit.** `ai-dev tui` in a pseudo-console at 80×24 and 120×36: screen text captured in the report; `q` exits 0.
7. **Watch and open.** `ai-dev watch` sees a spec created and a record changed; `ai-dev open` against a Neovim started with `--listen \\.\pipe\…`.
8. **New project and advisor.** `ai-dev new plan` and `new apply` for a stack whose generator is a fake `.exe`; `ai-dev advise plan` and `advise apply`.
9. **Update.** From the previous build to the commit's build through a local release stand-in; `ai-dev.exe` reports the new version; the next start leaves no `.ai-dev.old-*.exe`.
10. **Refusals.** A project under `\\localhost\C$\…` (UNC) and on a `subst` drive of a network path: `filesystem_unsupported`. Git Management's state on a network share: not a local filesystem. (Until v0.9.0, this scenario also checked that `ai-dev init` refused with `platform_unsupported`, naming v0.9.0 and WSL2.)
11. **Git Management** (from v0.9.0): the 008 quickstart, with Git for Windows.

## Reading the report (owner)

The workflow fails if any scenario fails; the report lists each scenario's result, so the owner's check is to confirm both runners are green and to read scenarios 3, 6 and 9, whose output is the closest thing to using ai-dev by hand. The owner records that check in `tasks.md`, as for 019's manual check.

## What remains without evidence

Windows 10 22H2 desktop, the classic console host and Windows Terminal under interactive use (the CI drives the console through a pseudo-console), and SmartScreen and antivirus behavior with the unsigned binary: listed in `docs/known-limitations.md` until someone with such a machine runs scenarios 1–6 by hand.
