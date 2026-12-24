# 020 · Native Windows

**English** · [Español](020-windows-native.es.md)

Feature 020 runs ai-dev natively on Windows, from Windows PowerShell 5.1 or PowerShell 7, with the same commands, outcomes, reason codes, JSON and exit codes as on macOS and Linux. Git Management (008) joins them in v0.9.0 ([below](#git-management)).

## Supported Windows

- **Versions:** Windows 10 22H2 or later, Windows 11, Windows Server 2022 or later; amd64 and arm64. 32-bit Windows and Windows on ARM before Windows 11 are not supported.
- **Shells:** Windows PowerShell 5.1 and PowerShell 7, in the console host or Windows Terminal. `cmd.exe` is not a supported shell for the guide's templates.
- **Volumes:** operations that keep state (Human Gates, the agents configuration, the update cache, plan outputs, `new` and `advise apply`) work only on local NTFS volumes of fixed disks. A network share, a mapped network drive, a `subst` drive of a network path, `\\wsl$`, a removable drive, FAT, exFAT, ReFS and Dev Drive are refused with `filesystem_unsupported`.
- **Git:** Git for Windows 2.45 or later, for `ai-dev doctor`'s repository checks and, from v0.9.0, Git Management.
- **Evidence:** every pull request runs the whole suite on GitHub's `windows-latest` (Windows Server 2025, amd64) and `windows-11-arm` runners, and the [`windows-evidence`](../../.github/workflows/windows-evidence.yml) workflow runs the end-to-end scenarios of [`quickstart.md`](../../specs/020-windows-native/quickstart.md) there. Windows 10 desktop, the classic console host and Windows Terminal used by hand have no evidence of their own ([known limitations](../known-limitations.md)).

## Install

[`scripts/install.ps1`](../../scripts/install.ps1) is `install.sh` for Windows. Download it, read it, then run it without changing the machine's execution policy:

```powershell
Invoke-WebRequest -UseBasicParsing -OutFile install.ps1 https://raw.githubusercontent.com/germanmunozs/ai-dev/main/scripts/install.ps1
notepad install.ps1                                                # read it before running it
powershell -ExecutionPolicy Bypass -File install.ps1               # latest release, into %LOCALAPPDATA%\Programs\ai-dev
powershell -ExecutionPolicy Bypass -File install.ps1 -Version v0.8.0
powershell -ExecutionPolicy Bypass -File install.ps1 -Prefix D:\tools\ai-dev
powershell -ExecutionPolicy Bypass -File install.ps1 -Uninstall    # removes ai-dev.exe, only if it is ai-dev
```

- It downloads `ai-dev_vX.Y.Z_windows_<arch>.zip` and `SHA256SUMS`, installs nothing if the checksum does not match, and verifies the signed provenance attestation when the GitHub CLI (`gh`) is installed; without `gh`, it says that only the checksum was verified.
- It checks that `ai-dev.exe` reports the requested version, and replaces an installed one even while it runs.
- It accepts only `vX.Y.Z` releases, needs no administrator rights, and changes nothing outside the prefix: not the `PATH`, a profile or the registry. When the prefix is not on your `PATH`, it prints the command that adds it for your user.
- Exit codes: 0 installed or uninstalled, 1 failed, 2 usage.

`ai-dev update` works on Windows as on macOS and Linux ([019](019-self-update.md)). Windows does not let a running program be deleted, so the update renames the installed `ai-dev.exe` aside as `.ai-dev.old-<random>.exe`, puts the new one in its place, and puts the old one back if that fails. The next ai-dev start removes the old file. If the update is killed between the two renames, no `ai-dev.exe` is left: rename the `.ai-dev.old-*.exe` beside it back to `ai-dev.exe`, or run `install.ps1` again.

## What is different on Windows

- **Paths** are shown with `\`. Names Windows reserves or alters (`CON`, `NUL`, `COM1`, `LPT1`, a trailing dot or space, `name:stream`) are refused wherever ai-dev creates or accepts a name, and paths are compared as Windows compares them (without regard to case, short names resolved).
- **Junctions and other reparse points** are refused wherever a symbolic link is.
- **State** lives in `%LOCALAPPDATA%\ai-dev\state`, in directories only you, SYSTEM and Administrators can open.
- **Agents installed through npm** (`claude.cmd`, `codex.cmd`, `gemini.cmd`, `opencode.cmd`) run without `cmd.exe`: ai-dev recognizes npm's launcher and starts `node` with the agent's script directly, so your instruction is never parsed by `cmd.exe`. Any other `.cmd` or `.bat` launcher is refused with `unsafe_launcher`; install the agent's native executable instead. `agents` and `setup` show such an agent as unavailable, with the note `unsafe_launcher`, and `doctor` names it when no agent is available.
- **The guide's templates** are PowerShell by default (`workflow guide --shell powershell`), literal `& 'ai-dev' '…'` lines that paste safely in Windows PowerShell 5.1 and PowerShell 7; `--shell posix` gives the POSIX ones, for Git Bash or WSL.
- **Completion:** `ai-dev completion powershell | Out-String | Invoke-Expression`, in your profile if you want it every session.
- **Interrupts:** Ctrl-C and Ctrl-Break interrupt as on POSIX; the processes ai-dev starts run in a Job Object, so cancelling an agent or a generator ends the process tree it started directly. A generator's tree also ends when the generator ends; what an interactive agent leaves running after a normal exit keeps running, as on POSIX.
- **Neovim:** `ai-dev open` speaks to the parent Neovim over its named pipe (`\\.\pipe\…`), only when the pipe and the Neovim process behind it are yours.
- **Watching:** `ai-dev watch` uses the Windows change notifications. While it runs, Windows does not let the watched project be renamed or deleted.

## Git Management

From v0.9.0, `ai-dev init` and its subcommands work on native Windows as on macOS and Linux ([008](008-git-management.md)): the same plans, digests, authorizations, audit records, reason codes, JSON and exit codes. What is particular to Windows:

- **Git:** Git for Windows 2.45 or later. `ai-dev` identifies the `git.exe` on `PATH` (Git for Windows' `cmd\git.exe` launcher), never runs the launcher, and runs the real Git beside it (`mingw64`, `ucrt64` or `clangarm64`), whose files it verifies by digest. Any other Git build is refused.
- **Where it works:** the project and `%LOCALAPPDATA%` on local NTFS volumes of fixed disks; a network share, a mapped drive or a `subst` drive of a network path is `filesystem_unsupported`. The state lives in `%LOCALAPPDATA%\ai-dev\state\git`, readable only by you.
- **Ownership:** the project and its `.git` must belong to you or, when your token has the Administrators group enabled, to Administrators, as Git for Windows' `safe.directory` check requires; otherwise `dubious_ownership`.
- **Configuration:** the configuration Git for Windows reads (its `etc\gitconfig`, your global `.gitconfig`, and `%APPDATA%\Git` or `$HOME\.config\git` depending on the Git version) is evaluated without running anything it names. `core.longpaths` is honoured, so long paths work when you have enabled it.
- **Line endings:** Git for Windows' installer sets `core.autocrlf=true`. An initial commit is then planned only when every included file is a regular file without a CR byte ([008](008-git-management.md#optional-initial-commit)).

The cockpit's Repository panel shows the inspection, as on macOS and Linux. Before v0.9.0, every `ai-dev init` command refused on native Windows with `platform_unsupported`, naming v0.9.0 and WSL2.

## Going back

- **To an earlier release:** `powershell -ExecutionPolicy Bypass -File install.ps1 -Version vX.Y.Z` (Windows archives exist from v0.8.0).
- **To WSL2:** ai-dev under WSL2 is unchanged. Keep the project on the Linux filesystem (`~/projects/…`); a project under `/mnt/c/…` is refused by Git Management there. Do not use native ai-dev and ai-dev in WSL2 on the same project at once: their locks do not see each other.

The specification, plan, research, contracts and tasks are in [`specs/020-windows-native/`](../../specs/020-windows-native/).
