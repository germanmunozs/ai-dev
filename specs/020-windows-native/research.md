# Research: Native Windows Support

**Feature**: `020` | **Date**: 2026-12-08 | **Plan**: [plan.md](plan.md)

Each entry records a decision, why, and what else was considered. "Baseline" refers to the first Windows CI run of PR #124 (run 48109055412, `windows-latest` and `windows-11-arm`, Git 2.56.1.windows.1, NTFS on a fixed drive), whose 45 failing tests in 9 packages were identical on amd64 and arm64.

## R-01 Dependency: `golang.org/x/sys/windows`

- **Decision**: promote `golang.org/x/sys` (v0.47.0, already in `go.sum` through Bubble Tea) to a direct dependency, used only in `*_windows.go` files. No other module.
- **Rationale**: the standard library's `syscall` lacks `LockFileEx`, security descriptors from SDDL, `GetSecurityInfo`, Job Objects, `GetVolumeInformationByHandleW`, `GetNamedPipeServerProcessId`, `ReadDirectoryChangesW` wrappers and the pseudo-console API for tests. The module is BSD-licensed, maintained by the Go project, already compiled into every ai-dev binary, and satisfies the 14-day rule at its current version.
- **Alternatives**: hand-written `syscall.NewLazyDLL` bindings (more unsafe code to review, no benefit); a third-party Windows library (new module, new review).

## R-02 Where Windows code lives

- **Decision**: follow the repository's pattern: `*_windows.go` files beside the existing `*_posix.go`/`*_unix.go` files in each package; the build tags of the `*_other.go` files narrow to exclude Windows. Primitives shared by several packages (owner-only directories, owner checks, volume checks, sharing-tolerant replace) go in one new Windows-only package, `internal/winfs`, with an empty non-Windows file so the package builds everywhere.
- **Rationale**: four packages (`configstore`, `gatestore`, `update`, later `gitstore`) need the same ACL and volume logic; one tested copy is simpler than four. It is a leaf package of functions, not a layer: nothing calls it on macOS or Linux.
- **Alternatives**: an `internal/platform` abstraction over every OS (rewrites tested POSIX code for no requirement, Constitution III); duplicating the helpers per package (four copies of security-sensitive code).

## R-03 Atomic replacement and durability (FR-006)

- **Decision**: keep the existing `os.Root` code paths, which Go implements on Windows with handle-relative opens that do not follow reparse points out of the root. On Windows: the temporary file is flushed with `FlushFileBuffers` (`File.Sync`), renamed over the target with `Root.Rename` (replace semantics), and the directory "sync" is a no-op, because Windows cannot flush a directory handle opened for reading and NTFS journals the rename itself.
- **Rationale**: NTFS's metadata journal makes the rename atomic across a crash (old or new name, never a partial file), and the data is flushed before the rename, so FR-006 holds. What a POSIX directory `fsync` adds, durability of the rename itself at the moment it is reported, has no unprivileged Windows equivalent (flushing the volume needs administrator rights); after a power loss the previous complete content may reappear. This is documented as a known limitation, the same class as REC-06.
- **Alternatives**: `MoveFileEx(MOVEFILE_WRITE_THROUGH)` by path (gives up `os.Root`'s traversal protection, which matters more than the residual durability window); flushing the volume (needs elevation, refused by FR-018's principle).

## R-04 Files held open by other programs (FR-006, baseline `TestCacheConcurrent`)

- **Decision**: (1) every ai-dev reader of a file that ai-dev replaces opens it with `FILE_SHARE_READ|FILE_SHARE_WRITE|FILE_SHARE_DELETE` through a `winfs` open helper (`os.Open` omits `FILE_SHARE_DELETE`); (2) every replacing rename retries on `ERROR_ACCESS_DENIED` and `ERROR_SHARING_VIOLATION` with backoff for at most 2 s, then fails with the operation's existing failure reason, leaving the previous content.
- **Rationale**: the baseline shows concurrent `update-check.json` writers and readers failing with "Access is denied", which is how Windows reports a rename over a file another handle holds without delete sharing. Antivirus and search indexers open files the same way, outside ai-dev's control, so the retry is needed even after (1).
- **Alternatives**: retry only (ai-dev's own readers would keep blocking its writers); lock files around reads (adds a lock to read-only commands, which F005/F007 require to have no side effects).
- **Amendment (2026-12-23, after T117; measured on GitHub's runners)**: a replace with POSIX semantics is not always atomic for opens by name. During a few of the slower replaces (50–184 ms against a 0.2–0.7 ms median), the replaced name is absent for 25–36 ms. This happened on both `windows-11-arm` and `windows-latest`, with one serialized writer as well as with eight, and no reader ever saw a partial version; it is what made `TestConcurrentReplaceAndSharedRead` flaky. Every such replace already runs under its directory's lock, so (3) a reader of a record that ai-dev replaces does not take absence at face value while a writer can be in flight:
  - Git authorizations are read holding the record directory's lock, as `replace` holds it (`records.readReplaceable`).
  - A missing workflow record makes the reader wait until the feature directory's gate lock is free, then look again (`winfs.WaitDirectoryUnlocked`, `workflow.ResolveRecord`). The wait happens only when that lock file exists, it creates nothing, and it holds the lock, shared, only for an instant. The gate store's commit, which holds the lock, resolves with `ResolveRecordLocked` and does not wait. The gate writer retries a held lock for 50 ms, so that instant cannot turn into a false conflict.
  - macOS and Linux are unchanged: `rename(2)` replaces atomically.

## R-05 Exclusive operations (FR-007)

- **Decision**: `LockFileEx(LOCKFILE_EXCLUSIVE_LOCK|LOCKFILE_FAIL_IMMEDIATELY)` on the same lock file the POSIX code `flock`s; `ERROR_LOCK_VIOLATION` maps to the existing "held" classification.
- **Rationale**: the lock belongs to the handle and is released by the system when the process dies, which is `flock`'s contract that the gate store relies on.
- **Alternatives**: a lock directory or `O_EXCL` file (stale after a crash, which needs a recovery rule the POSIX design avoided).

## R-06 Owner-only state, configuration and caches (FR-004, baseline `TestCacheSaveAndLoad`)

- **Decision**: per-person directories are created with an explicit, protected DACL from SDDL `D:P(A;OICI;FA;;;<current user SID>)(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)` and owner set to the current user; files inherit it. Before use, an existing directory's owner must be the current user or Administrators/SYSTEM, and its DACL must grant nothing to other principals; otherwise the operation refuses with the reason the POSIX code uses for a foreign or too-open directory. Mode bits (`0o600`, `0o700`) are not checked on Windows, where Go only reports the read-only attribute.
- **Rationale**: the baseline shows the cache as `-rw-rw-rw-`: Go's mode bits do not express Windows access. The ACL is the Windows equivalent of `0o700` owned by the user.
- **Locations**: state `%LOCALAPPDATA%\ai-dev\state` (Git state root `…\state\git`, update cache beside it, as on macOS and Linux); per-person configuration, if one is added, `%APPDATA%\ai-dev`. Both must be absolute paths on a local volume, read from the environment the way `HOME` is today (no `SHGetKnownFolderPath` fallback, so tests control them).
- **Alternatives**: rely on the default inherited ACL of the profile directory (usually owner-only, but administrator-configurable, so not verifiable).

## R-07 Volumes (FR-003)

- **Decision**: from a handle to the directory: `GetVolumeInformationByHandleW` must report `NTFS`, and `GetDriveTypeW` on the volume's root must report `DRIVE_FIXED`; UNC paths, mapped network drives, `\\wsl$`/`\\wsl.localhost`, removable drives, FAT, exFAT, ReFS and Dev Drive refuse with `filesystem_unsupported`. The baseline confirms the runners' work and temporary volumes are NTFS on fixed drives.
- **Rationale**: these are the only volumes with the locking, rename and ACL semantics R-03–R-06 rely on and with CI evidence. ReFS/Dev Drive can be added with evidence later.

## R-08 Paths and reparse points (FR-005)

- **Decision**: every check that refuses a symbolic link also refuses any reparse point, by `FILE_ATTRIBUTE_REPARSE_POINT` from the handle, not by `fs.FileMode` alone (since Go 1.23, junctions are no longer `ModeSymlink` and other reparse points are `ModeIrregular`, so mode checks alone would treat a junction differently from a symlink). Paths ai-dev compares are compared case-insensitively after `filepath.Clean`; names that Windows reserves or alters (`CON`, `PRN`, `AUX`, `NUL`, `COM1`–`COM9`, `LPT1`–`LPT9`, any extension; trailing dot or space; `:` for alternate data streams) are refused wherever ai-dev creates or accepts a name; short (8.3) names are resolved with `GetFinalPathNameByHandleW` before a comparison.
- **Tests**: junctions (`mklink /J`, no privilege needed) and symbolic links (the runners run elevated) in every existing symlink test that runs on Windows.

## R-09 Finding programs (FR-010, baseline `TestLocateGit`)

- **Decision**: `gitprocess.LocateGit` searches each absolute `PATH` entry for `git` with each extension of `PATHEXT` in order, as `exec.LookPath` does, and on Windows skips the POSIX execute-bit test. Elsewhere ai-dev already uses `exec.LookPath`, which honours `PATHEXT`; the plan only adds tests.
- **Rationale**: the baseline shows `LocateGit` finds nothing on Windows because it looks only for `git` without extension and requires an execute bit Windows does not report.

## R-10 Batch launchers (FR-008, Amendment A2)

- **Decision**: when the program found for an agent has the extension `.cmd` or `.bat`, `agent run` never starts it. ai-dev reads the file (at most 64 KiB) and matches it exactly against the shim templates that npm's `cmd-shim` writes (the current template and the previous one, pinned as fixtures). From a match it takes the script path, which must resolve inside the shim's own directory tree, and the interpreter: `node.exe` beside the shim if present, otherwise `node` found by FR-010. It then starts the interpreter directly with `[script, …agent arguments]`, so the instruction travels through `CreateProcess`'s documented quoting, never `cmd.exe`. Any other batch file, or a shim whose interpreter is not `node`, refuses with the new reason `unsafe_launcher`, naming the batch file and suggesting the agent's native executable. `.ps1` shims are not used.
- **Rationale**: Windows runs a batch file through `cmd.exe /c`, whose parsing no quoting scheme from `CreateProcess` can make safe for arbitrary text ("BatBadBut", CVE-2024-24576 class). Go's `os/exec` does not add `cmd.exe` escaping. The npm shim is a fixed template, so recognizing it exactly and bypassing it is safe, and it is how Claude Code, Codex CLI, Gemini CLI and OpenCode are installed through npm. Agents that ship a native `.exe` are unaffected.
- **Alternatives**: escaping for `cmd.exe` (no complete escaping exists for `%` and delayed expansion); passing the instruction through a file or standard input (changes each agent's documented interface, which ai-dev does not own); refusing every batch launcher (would make most npm-installed agents unusable).
- **Reporting**: `doctor`, `agents` and `setup` report an agent with a refused launcher as installed, with the `unsafe_launcher` note, and `setup` does not offer it for a role.
- **Second level, arguments ai-dev wrote** (after `/speckit-analyze`, C1): stack generators of 017 and advisor tools of 016 are started with arguments from ai-dev's catalog, whose placeholders are filled from metadata validated by the regular expressions of `internal/stack/metadata.go` (for example `name` is `^[a-z][a-z0-9-]{0,62}$`). On Windows their programs are often batch files that are not `cmd-shim` templates: `npm.cmd`, `gradle.bat`/`gradlew.bat`, `mvn.cmd`. Such a batch file may be started only when every argument consists solely of `A–Z a–z 0–9 . _ : / \ = @ + - ,`: no `%`, `!`, `^`, `"`, `&`, `|`, `<`, `>`, `(`, `)`, space or control character, so `cmd.exe` has nothing to expand, escape or split on. `=` and `,` are delimiters only for `%1`-style parameters, and these launchers forward `%*`. Otherwise `unsafe_launcher`. A probe of `stack.Builtin()` on 2026-12-08 found every argument of its 16 generator steps inside this set. The person's instruction never uses this level.
- **Alternative considered for the second level**: recognizing the templates of `npm.cmd`, `gradle.bat` and `mvn.cmd` as level one does for `cmd-shim`. Rejected: they are tool-specific and change between versions, while the inert-set rule does not depend on them.

## R-11 Child processes and interrupts (FR-009)

- **Decision**: on Windows, a child started with `ProcessGroup` is created with `CREATE_NEW_PROCESS_GROUP|CREATE_SUSPENDED`, assigned to a new Job Object with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`, then resumed (its threads are found with `CreateToolhelp32Snapshot` and resumed with `ResumeThread`), so no grandchild can start outside the job. Cancellation sends `CTRL_BREAK_EVENT` to the child's process group (the Windows "interrupt"), waits the existing 5-second grace period, then terminates the job; `Wait` closes the job handle, which kills whatever is left, as `killGroup` does on POSIX. ai-dev's own handlers already receive Ctrl-C and Ctrl-Break as `os.Interrupt` and console close, logoff and shutdown as `SIGTERM` from Go's runtime, so the existing interrupt paths apply unchanged.
- **Rationale**: `Process.Signal(os.Interrupt)` returns an error on Windows, so today the cancel path fails there. Job Objects are the only documented way to own a process tree; the suspended start closes the window between `CreateProcess` and job assignment.
- **Alternatives**: assign after start (a fast child can escape); `taskkill /T` (walks parent ids, which can be reused); attach ai-dev itself to a job (would also kill an editor or shell the person started from the cockpit after ai-dev exits).
- **Console close**: Windows gives a process about 5 s after `CTRL_CLOSE_EVENT`; the cancel path must finish first, so on close the grace period before terminating the job is 2 s.

## R-12 Terminal detection (FR-011)

- **Decision**: `isTerminal` on Windows is `GetConsoleMode` succeeding on the handle. Bubble Tea v2 already supports the Windows console (VT input and output, mouse) through `charmbracelet/x/windows`; the cockpit code needs no Windows branch.
- **Tests**: the PTY tests of `internal/app` move behind a small harness interface with a POSIX implementation (today's code) and a ConPTY implementation (`CreatePseudoConsole` and `CreateProcess` with `PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE`, test-only). ConPTY translates output, so assertions compare the rendered text, not raw escape sequences; the few tests that assert exact byte sequences stay POSIX-only, listed in the plan's skip list.

## R-13 PowerShell guide templates (FR-012, Amendment A3)

- **Decision**: a PowerShell quoting function beside the POSIX one: every value is a single-quoted literal in which each `'` and each of the four characters PowerShell also treats as single quotes (U+2018, U+2019, U+201A, U+201B) is doubled. Values ai-dev cannot render inertly refuse the template exactly as the POSIX quoting does: control characters, and `"` in an argument to a native program, because Windows PowerShell 5.1 (and 7 in its `Legacy` argument mode) re-quotes native arguments incorrectly when they contain `"`. `--shell powershell` templates invoke `ai-dev` with `&` and literal arguments only: no variables, subexpressions, pipelines or here-strings.
- **Tests**: the paste corpus of 007 rendered for PowerShell and executed by `powershell.exe` 5.1 and `pwsh` 7 on the Windows runners and by `pwsh` on Linux, through a program that prints its arguments, compared byte for byte (SC-004).
- **Default**: `--shell` defaults to `powershell` on Windows and `posix` elsewhere. The POSIX report, text and JSON, stays byte-identical (`ai-dev.workflow-guide/v1`); a PowerShell report is `ai-dev.workflow-guide/v2` with a `shell` field, so no v1 consumer receives PowerShell templates unknowingly. The repository has no rule for additive fields, so a new schema id is the conservative choice.

## R-14 PowerShell completion (FR-013, Amendment A4)

- **Decision**: `ai-dev completion powershell` prints a script that registers `Register-ArgumentCompleter -Native -CommandName ai-dev,ai-dev.exe` and completes from the same catalog bash and zsh use, with no command execution at completion time beyond what the bash and zsh scripts do.

## R-15 Watching (FR-014, baseline `internal/watch`)

- **Decision**: a `fswatch` backend on `ReadDirectoryChangesW` (overlapped I/O, one handle per watched directory, as the kqueue backend has one per path), mapping a lost-notifications result (`ERROR_NOTIFY_ENUM_DIR`, or a zero-length buffer) to the existing `Overflow` change, after which everything is re-read, and handle exhaustion to `open_file_limit` and other failures to `watch_failed`, as the other backends do. The baseline failures in `internal/watch` come from test fixtures that use POSIX paths (`/p`) and from the loop comparing `filepath.Dir(path)` with an uncleaned project path; the project path is cleaned once at configuration time and the fixtures use `filepath.Join`.

## R-16 Neovim (FR-015, Amendment A5)

- **Decision**: on Windows, `$NVIM` must be a local named pipe path `\\.\pipe\<name>`. ai-dev opens it with `CreateFile` (`SECURITY_IDENTIFICATION` impersonation level, so the server cannot act as the person), checks with `GetSecurityInfo` that the pipe's owner is the current user's SID, and with `GetNamedPipeServerProcessId` that the server process belongs to the current user; only then does it speak msgpack-RPC on that handle. Anything else refuses with the existing reasons (`not_local_socket`, `not_owned`).
- **CI**: Neovim for Windows from its release `.zip`, pinned by SHA-256 as on macOS and Linux, on `windows-latest`; on `windows-11-arm` only if an arm64 release asset exists for both pinned versions, otherwise the amd64 job is the evidence and the plan records it.

## R-17 Self-update on Windows (FR-019, Amendment A6)

- **Decision**: the archive is a `.zip` holding `ai-dev.exe`, read with `archive/zip` under the existing size limits. The staged binary is verified as on POSIX, then: rename the running `ai-dev.exe` to `.ai-dev.old-<random>.exe` in the same directory (Windows allows renaming, not deleting, a running image); rename the staged file to `ai-dev.exe`; on failure of the second rename, rename the old file back. Every later ai-dev start removes `.ai-dev.old-*.exe` files in its own directory that are not in use, silently. The `platform_unsupported` refusal stays for Windows on other architectures.
- **Rationale**: it keeps 019's invariant: at every instant a complete, verified `ai-dev.exe` exists at the installed path, except between the two renames, where the failure path restores it.

## R-18 Release archives and `install.ps1` (FR-017, FR-018)

- **Decision**: `release.yml` builds `windows/amd64` and `windows/arm64` with the same flags and packs `ai-dev.exe`, `LICENSE`, `README.md` and `CHANGELOG.md` into `ai-dev_vX.Y.Z_windows_<arch>.zip` reproducibly (files sorted, timestamps set to the commit time, `TZ=UTC`, `zip -X -9`), listed in `SHA256SUMS` and attested with the others. `scripts/install.ps1` runs on Windows PowerShell 5.1 and PowerShell 7, enables TLS 1.2 on 5.1, verifies with `Get-FileHash`, uses `gh attestation verify` when `gh` exists, checks `ai-dev.exe version --format json`, installs into `%LOCALAPPDATA%\Programs\ai-dev` by default with the R-17 replacement, and prints the `PATH` line to add. It is checked by PSScriptAnalyzer in CI and tested from Go against a local release stand-in, like `install.sh`.
- **Documentation**: the download-then-read-then-run instructions of `install.sh`, with `powershell -ExecutionPolicy Bypass -File install.ps1` (no change to the machine's execution policy).

## R-19 CI on Windows (FR-022)

- **Decision**: the `windows` job of phase 0 becomes a required check at the end of phase 1 and grows with each phase: race detector on `windows-latest` (amd64; the race detector does not support windows/arm64), fuzz targets, staticcheck with `GOOS=windows` in `static-analysis`, PSScriptAnalyzer, PowerShell paste tests on both PowerShells, Neovim tests, and from phase 7 a `git-minimum-windows` job with PortableGit 2.45.0 pinned by SHA-256. A `workflow_dispatch` workflow, `windows-evidence.yml`, runs the end-to-end scenarios of [quickstart.md](quickstart.md) on both runners against binaries built from the commit and uploads one report per runner.
- **Skips**: a test may skip on Windows only with a reason that names why the situation cannot exist there (for example, a file name NTFS cannot store), listed in the plan; a sourcecheck test enforces that every `runtime.GOOS == "windows"` skip has a reason string from that list.

## R-20 Test harness findings from the baseline

- **Built binaries** need the `.exe` suffix on Windows (every `cmd/ai-dev` failure with exit -1): one helper adds it.
- **Shell-script fixtures** (fake agents, sentinels, `nvim` stand-ins) become small Go programs under `internal/testutil`, built once per test binary, so the same fixtures run on every platform.
- **Hostile file names** containing control characters, `*`, `?`, `:` or `"` cannot exist on NTFS; those cases skip on Windows under R-19's rule, and Windows-specific hostile names (reserved names, trailing dots, ADS) are added.
- **Unreadable fixtures** made with `chmod 000` use a deny ACL on Windows.
- **POSIX paste tests** (`internal/report`) require zsh and dash on Linux and macOS as today and skip on Windows, where R-13's PowerShell tests apply.
- **Side-effect digests**: the change of `specs\f`'s modification time seen in `TestRunWorkflowGuideHasNoSideEffects` is most likely NTFS updating a directory's timestamp in its parent's index lazily, after the digest was taken; phase 1 confirms it by reading timestamps through a handle and by checking that no file was opened for writing. If ai-dev wrote anything, it is a defect fixed in phase 1, not a test change.

## R-21 Git Management on Windows (FR-021, release v0.9.0)

- **Decision**: decided in a research addendum at the start of phase 7, with evidence from the runners, because each item must be measured on real Git for Windows: (1) the verified layouts (the installer's and winget's `C:\Program Files\Git`, and PortableGit), and how `git --exec-path`, the system configuration and attributes are found in each; (2) every configuration source Git for Windows reads, determined with `git config --list --show-origin --show-scope` and `GIT_TRACE2` on the runners, including whether the ProgramData configuration still exists in 2.45–2.56; (3) the effect of Git for Windows' defaults (`core.autocrlf`, `core.symlinks`, `core.fscache`, `core.longpaths`) on the inspection and the plan; (4) ownership (`safe.directory` and Windows owner SIDs); (5) the fault, crash and interruption matrices on NTFS. Until then FR-020 applies: the existing `platform_unsupported` refusal, with the message naming v0.9.0 and WSL2.
- **Rationale**: 008's guarantees depend on exact evaluation; designing them from documentation alone would contradict 008's own evidence rule.
