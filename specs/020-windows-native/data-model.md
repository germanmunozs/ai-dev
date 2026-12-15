# Data Model: Native Windows Support

**Feature**: `020` | **Plan**: [plan.md](plan.md) | **Research**: [research.md](research.md)

Feature 020 adds no persistent format. Every record, cache and configuration file keeps its existing schema on Windows; what changes is how each is stored and checked. The entities below are the values the Windows code computes and the states it moves through.

## Supported Windows Environment

| Field | Values | Rule |
|---|---|---|
| `GOOS/GOARCH` | `windows/amd64`, `windows/arm64` | anything else: `platform_unsupported` (FR-001, FR-003) |
| Console | a handle on which `GetConsoleMode` succeeds | otherwise "not a terminal", as on POSIX (R-12) |
| Volume | `NTFS` and `DRIVE_FIXED` | otherwise `filesystem_unsupported` (R-07) |

## Volume Facts

Observed from a handle to a directory, never from a path string (R-07).

| Field | Source |
|---|---|
| `FileSystem` | `GetVolumeInformationByHandleW` |
| `DriveType` | `GetDriveTypeW` on the volume root from `GetVolumePathNameW` |
| `Remote` | path is UNC, `\\wsl$`, `\\wsl.localhost`, or `DriveType` is `DRIVE_REMOTE` |

Accepted only when `FileSystem == "NTFS"`, `DriveType == DRIVE_FIXED` and not `Remote`.

## Owner-Only Directory

The Windows form of a `0o700` directory owned by the person (R-06).

| Field | Rule |
|---|---|
| Owner | the current user's SID; Administrators or SYSTEM are accepted for an existing directory |
| DACL | protected (no inherited entries); allows only the current user, SYSTEM and Administrators |
| Created with | SDDL `D:P(A;OICI;FA;;;<user SID>)(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)` |

Validation fails with the reason the caller already uses for a foreign or too-open directory. Used for: `%LOCALAPPDATA%\ai-dev\state` and below; `%APPDATA%\ai-dev` if a per-person configuration is added.

## Path Name Rules

Applied wherever ai-dev creates a name or accepts one from input or a project (R-08).

| Rule | Refused examples |
|---|---|
| Reserved device names, with or without extension | `CON`, `nul.txt`, `COM1`, `LPT9.md` |
| Trailing dot or space | `spec.`, `plan ` |
| Stream separator | `spec.md:hidden` |
| Characters NTFS rejects | `< > : " \| ? *`, U+0000–U+001F |
| Reparse point where a symlink is refused | junction, symbolic link, mount point, any other tag |

Two paths are the same file when their final paths (`GetFinalPathNameByHandleW`) are equal ignoring case.

## Batch Launcher

A program found for an agent or tool whose extension is `.cmd` or `.bat` (R-10).

| Field | Rule |
|---|---|
| `Level` | `instruction` (`agent run`: the person's instruction) or `ai-dev-argv` (generators and advisor tools: arguments from ai-dev's catalog) |
| `Path` | absolute, as found by `PATH` + `PATHEXT` |
| `Template` | `cmd-shim-v1` or `cmd-shim-v2` when the content matches a pinned template exactly; otherwise none |
| `Script` | from the template; must resolve, after cleaning, inside the shim's directory tree, and be a regular file |
| `Interpreter` | `node.exe` beside the shim, otherwise `node` found by `PATH` + `PATHEXT`; must not itself be a batch file |

Inert set: `A–Z a–z 0–9 . _ : / \ = @ + - ,` (no `%`, `!`, `^`, `"`, `&`, `|`, `<`, `>`, `(`, `)`, space or control character).

Resolution:

```text
found program ──► extension .cmd/.bat? ── no ──► start it directly
                         │ yes
                         ▼
               Level = ai-dev-argv? ── yes ──► every argument in the inert set? ── yes ──► start the batch file
                         │ no (instruction)                      │ no
                         │                                       └──► refuse: unsafe_launcher
                         ▼
               matches a pinned template? ── no ──► refuse: unsafe_launcher
                         │ yes
                         ▼
        script inside the shim's tree, interpreter is an .exe? ── no ──► refuse: unsafe_launcher
                         │ yes
                         ▼
               start Interpreter with [Script, …arguments]
```

## Process Tree

A child started with `ProcessGroup` (R-11).

```text
created (suspended, own process group)
   └─► assigned to Job (KILL_ON_JOB_CLOSE) ── failure ──► terminate process, report launch failure
          └─► resumed ──► running
                 ├─ exits ──────────────────────────────► Wait: close Job (kills leftovers) ──► done
                 └─ cancel ──► CTRL_BREAK to group ──► grace (5 s; 2 s on console close)
                                   ├─ exits ───────────► Wait: close Job ──► done (Canceled)
                                   └─ still running ───► TerminateJobObject ──► done (Canceled)
```

## Guide Shell

`ai-dev workflow guide --shell posix|powershell` (R-13, Amendment A3).

| Field | Rule |
|---|---|
| `shell` | `posix` or `powershell`; default `powershell` on Windows, `posix` elsewhere |
| JSON | `posix`: unchanged `ai-dev.workflow-guide/v1`; `powershell`: `ai-dev.workflow-guide/v2`, the v1 fields plus `"shell": "powershell"` |
| Inert value (PowerShell) | single-quoted; `'`, U+2018, U+2019, U+201A, U+201B doubled |
| Not renderable | control characters; `"` in a native-program argument: the template is withheld, as POSIX quoting does |

## Windows Release Archive

`ai-dev_vX.Y.Z_windows_<arch>.zip`, `<arch>` ∈ {`amd64`, `arm64`} (R-18).

| Entry | Rule |
|---|---|
| `ai-dev.exe` | regular file; reports `vX.Y.Z` |
| `LICENSE`, `README.md`, `CHANGELOG.md` | as in the other archives |
| Archive | entries sorted, timestamps at the commit time (UTC), listed in `SHA256SUMS`, attested |

## Executable Replacement (Windows)

Extends 019's update outcome; the states between the two renames are internal (R-17).

```text
verified staged file .ai-dev.update-<r>.exe
   └─► rename ai-dev.exe → .ai-dev.old-<r>.exe ── failure ──► remove staged ──► failed (nothing changed)
          └─► rename staged → ai-dev.exe ── failure ──► rename old back ──► remove staged ──► failed
                 └─► updated; the old file stays until a later start removes it
```

A later start of ai-dev removes `.ai-dev.old-*.exe` and `.ai-dev.update-*.exe` files in its own directory that are not in use; failures are silent.

## Windows Evidence Report

Produced by `windows-evidence.yml`, one per runner (R-19).

| Field | Content |
|---|---|
| `runner` | image name and version, architecture |
| `commit` | the tested commit |
| `toolchain` | Go, Git for Windows, PowerShell 5.1 and 7, Neovim versions |
| `scenarios[]` | quickstart scenario id, command, exit code, outcome, pass/fail, captured output (escaped) |
