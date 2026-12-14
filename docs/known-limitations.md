# Known limitations

**English** · [Español](known-limitations.es.md)

- **Platforms:** only macOS (APFS) and Linux (local ext4) are production filesystems for Git Management. On Windows, Git Management arrives natively in v0.9.0; until then `ai-dev init` refuses there (`platform_unsupported`) and you use WSL2, with the project on the Linux filesystem. Use under WSL2 has no evidence of its own: it relies on the Linux/ext4 evidence.
- **Guide templates (007, 020):** guaranteed only for POSIX shells (sh, dash, bash and zsh, with the tested options) and PowerShell (Windows PowerShell 5.1 and PowerShell 7). fish and `cmd.exe` are not covered.
- **Native Windows (020):**
  - *Evidence:* from GitHub's `windows-latest` (Windows Server 2025) and `windows-11-arm` runners, where the console is driven through a pseudo-console. Windows 10 22H2 desktop, the classic console host and Windows Terminal used by hand, and the mouse in the cockpit, have no evidence of their own.
  - *Unsigned binary:* `ai-dev.exe` is not Authenticode-signed; SmartScreen or an antivirus may warn or block it the first time. The checksum and the signed provenance attestation are the verification.
  - *Durability window (R-03):* a replacement is written, flushed and renamed atomically, but Windows offers no unprivileged way to flush the rename itself, so after a power loss right after a write the previous complete content may come back. A partial file never appears.
  - *Volumes:* only local NTFS on fixed disks; ReFS and Dev Drive are refused (`filesystem_unsupported`) until there is evidence for them.
  - *Watching:* while `ai-dev watch` runs, Windows does not let the watched project be renamed or deleted.
  - *Locks between users and environments:* the Human Gates lock lives in `%LOCALAPPDATA%`, so two Windows users, or native ai-dev and ai-dev in WSL2 on the same `/mnt/c` project, do not exclude each other.
  - *Agent launchers:* only the launchers of npm 7 and later are recognized; an older one, a project-local `node_modules\.bin` launcher and any other batch file are refused (`unsafe_launcher`). Install agents globally, or use their native executable.
  - *After `ai-dev update`:* the replaced build stays as `.ai-dev.old-<random>.exe` beside `ai-dev.exe` until ai-dev next starts. If the update or `install.ps1` is killed between its two renames, no `ai-dev.exe` is left; rename the `.ai-dev.old-*.exe` back to `ai-dev.exe`, or run `install.ps1` again.
- **Linux evidence:** obtained on loop-mounted ext4 inside a VM, not on a native Linux host.
- **Minimum Git version (2.45), resolved:** the `git-minimum` CI job builds Git 2.45.0 on the runner, from the official tarball with its SHA-256 pinned, and runs the real-Git suites with it (VER-01, T132). It passed for the first time (job 136054532762), so the minimum version is verified with real Git.
- **Residual recovery window (REC-06):** if the process dies after creating the commit and before installing the index, recovery uses Git's own commands (`git read-tree HEAD` or deleting `.git/index.lock`).
- **Orphaned claims (REC-07):** an authorization whose claim was orphaned by a crash before the intent is not reassigned; a new one must be issued.
- **Mouse in the cockpit (018):** while `ai-dev tui` reports the mouse, most terminals select text only with `Shift` held.
- **Self-update without `gh` (019):** without the GitHub CLI, `ai-dev update` verifies the archive against the release's `SHA256SUMS`, fetched over HTTPS from the same release, but not the signed provenance, as `scripts/install.sh` does.
- **SIGKILL during `ai-dev update` (019):** a staged `.ai-dev.update-*` file may stay next to the installed ai-dev; the next update removes it once it is an hour old. The installed file is never left partial.
- **Installed by a package manager (019):** ai-dev does not detect one; `ai-dev update` replaces the file in place like any other, so prefer the package manager's own update there.
- **SIGKILL:** cannot be deferred; it is recovered through the crash path.
- **`-` instruction in Codex CLI (002, amendment 1):** if the instruction is exactly `-`, Codex CLI reads the prompt from stdin instead of receiving `-`.
- **Power loss (DUR-01):** not simulated at the block level (T134, closed as declined by the maintainer). The order of fsync and directory syncs is covered by failure injection at each step and by SIGKILL at each durable step.
- **Project Initializer (017):** the real-toolchain verification (SC-002: each language's default stack builds, tests and lints right after creation) is the maintainer's, recorded in the feature's tasks; the test suites use fake generators only. The catalog pins the versions it was verified with, so it can lag behind new releases, and `spring init` fails for a Spring Boot version start.spring.io no longer lists.
- **Out of scope by design:**
  - agent authentication;
  - automatic selection, retries or chaining of agents (007's autonomous mode is deferred);
  - background orchestration;
  - remote Git operations (push, fetch);
  - commits beyond the initial one;
  - on Windows (020): `cmd.exe` templates, Authenticode signing, winget and Scoop packages, and 32-bit Windows;
  - in the cockpit (012, 018): an execution history kept between sessions (the command log lasts one session), autonomous sessions, Git status, diff, push or merge, configurable themes and keys, and Neovim integration.
