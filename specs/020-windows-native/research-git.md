# Research addendum: Git Management on Windows (R-21)

**Feature**: 020 · **Task**: T088 · **Covers**: FR-021 · **Date**: 2026-12-16
**Status**: proposed, pending the owner's approval. T089 does not start until the owner approves it.

This addendum resolves R-21 of [research.md](research.md) with measurements, as 008's evidence rule requires. It decides what Git Management (008) must model, or refuse, to keep every 008 guarantee on native Windows. It does not relax any 008 requirement; where Windows cannot be evaluated exactly, the answer is a refusal with `attributes_incompatible` (FR-021), or with the reason 008 already uses for the same condition.

## Evidence

Measured by [`windows-git-probe.yml`](../../.github/workflows/windows-git-probe.yml), which runs [`scripts/windows-git-probe.ps1`](../../scripts/windows-git-probe.ps1). Run 49912425668, every job green, four reports:

| Runner | Git | Architecture | Exec path |
|---|---|---|---|
| `windows-latest` (Windows Server 2025, `win25-vs2026 20261207`) | runner's Git for Windows 2.56.1.windows.2 (installer) | x64 native | `C:/Program Files/Git/ucrt64/libexec/git-core` |
| `windows-latest` | PortableGit 2.45.0.windows.1, SHA-256 `e9caf1ca…4949f60` | x64 native | `<dir>/mingw64/libexec/git-core` |
| `windows-11-arm` (Windows 11 26200, `win11-vs2026-arm64 20261213`) | runner's Git for Windows 2.56.1.windows.2 (installer) | arm64 native | `C:/Program Files/Git/clangarm64/libexec/git-core` |
| `windows-11-arm` | PortableGit 2.45.0.windows.1 (no arm64 build exists) | x64 emulated | `<dir>/mingw64/libexec/git-core` |

Earlier runs of the same probe while it was written: 49910388184, 49910822787, 49911106361, 49911636818 and 49912142408. Each failed in, or lacked, a probe case that a later run fixed or added; their measurements agree with the final run where they overlap. The reports are the run's artifacts (`gh run download 49912425668`).

The same commit and tree object IDs came out of all four reports under 008's controlled environment (section 6 of each report): `6a69f920…` (blob), `8ffa7889…` (tree), `84324c0f…` (commit). The emulated x64 Git on arm64 behaved like the native builds in every section.

## G-01 Layouts (R-21 item 1)

**Measured.** Every Git for Windows installation has one root with the same shape:

- `<root>\cmd\git.exe` and `<root>\bin\git.exe`: the same small launcher (43–45 KB, identical content, different files). The installer puts `cmd` on `PATH`, and the runner also puts `bin` there. Each launcher runs the real Git with `MSYSTEM`, `PATH` and others set.
- `<root>\<msys>\bin\git.exe`: the real Git (4–5 MB). `<msys>` is `mingw64` (2.45.0 x64), `ucrt64` (2.56.1 x64) or `clangarm64` (2.56.1 arm64).
- `<root>\<msys>\libexec\git-core\git.exe`: a separate file with the same content as `<msys>\bin\git.exe` (not a hard link), like Debian's two copies that 008 already accepts by content.
- `git --exec-path` reports `<root>/<msys>/libexec/git-core` with forward slashes and a drive letter, at whatever location the root is (PortableGit computes it at run time).
- The installation's own configuration is `<root>\etc\gitconfig` and its attributes `<root>\etc\gitattributes`. `<root>\<msys>\etc\gitconfig`, `<root>\<msys>\etc\gitattributes`, `<root>\<msys>\share\git-core\gitconfig` and `%ProgramData%\Git\config` were planted with sentinels and **not read** by 2.45.0 or 2.56.1.
- Under 008's controlled environment (nothing inherited: no `PATH`, no `SystemRoot`), the real Git ran every 008 row the probe tried: version, exec path, init, config read and write, status, hash-object, update-index on a private index, write-tree, commit-tree and update-ref, on both architectures and both versions.

**Decisions.**

1. **Verified layout:** a Windows toolchain is accepted only when its exec path is `<root>/<msys>/libexec/git-core` with `<msys>` one of `mingw64`, `ucrt64`, `clangarm64`, and `<root>\<msys>\bin\git.exe` has the same content as `<exec path>\git.exe`. Its layout is `ConfigFiles: <root>\etc\gitconfig`, `AttributeFiles: <root>\etc\gitattributes`, `MustBeAbsent: <root>\<msys>\etc\gitconfig, <root>\<msys>\etc\gitattributes, %ProgramData%\Git\config`. The must-be-absent files are not read by the measured versions; requiring them absent costs nothing on a normal installation and keeps an unmeasured version from reading a file 008 did not evaluate. Any other layout is refused (`git_capability_missing`, as today for an unknown layout).
2. **Invocation:** `PATH` finds `cmd\git.exe` or `bin\git.exe`, the launchers. On Windows ai-dev runs the real Git, `<root>\<msys>\bin\git.exe`, directly in the controlled environment, never the launcher: the launcher adds environment the controlled environment exists to exclude, and the measurements show the real Git needs none of it. Launcher mode on Windows is the identification of `cmd\git.exe` or `bin\git.exe` in a verified root, by path and by its content differing from the real Git; nothing is frozen beyond the identity, as there is no `DEVELOPER_DIR`. Direct mode is `<msys>\bin\git.exe` itself.
3. **Identity:** device and inode become the volume serial number and the 128-bit file ID (`FILE_ID_INFO`), the identity `internal/winfs` already uses for the gate store's locks; digests are unchanged.
4. **Versions:** the minimum stays 2.45.0. Git for Windows publishes no arm64 build before 2.48.1; on `windows-11-arm` the x64 2.45.0 runs emulated and behaves identically. **Owner decision Q1** below.

## G-02 Configuration, attribute and ignore sources (R-21 item 2)

**Measured** with a sentinel key in every candidate file, read back with `git config --get-regexp --show-origin --show-scope`, and attribute and ignore sentinels read with `check-attr` and `check-ignore`:

| Scope | File, in Git's order | 2.45.0 | 2.56.1 |
|---|---|---|---|
| system | `<root>\etc\gitconfig` (skipped with `GIT_CONFIG_NOSYSTEM=1`) | read | read |
| global, XDG | `$XDG_CONFIG_HOME\git\config` when `XDG_CONFIG_HOME` is set | read | read |
| global, XDG | otherwise `%APPDATA%\Git\config` when it exists | **not read** | read, and `$HOME\.config\git\config` is then ignored with a warning |
| global, XDG | otherwise `$HOME\.config\git\config` | read | read |
| global | `$HOME\.gitconfig` | read | read |
| local | `<git dir>\config` | read | read |

- The same rule applies to attributes (`git\attributes`) and ignores (`git\ignore`) in the same XDG directory: 2.56.1 reads `%APPDATA%\Git\attributes` and `%APPDATA%\Git\ignore` and ignores `$HOME\.config\git\…`; 2.45.0 reads only `$HOME\.config\git\…`.
- Git for Windows' 2.46.0 release notes introduce `%APPDATA%\Git\config` "unless `.config/git/config` exists"; 2.56.1 measured the opposite precedence when both exist. The behavior therefore depends on the version, and possibly changed between 2.46 and 2.56.
- `HOME`, when unset, is `%HOMEDRIVE%%HOMEPATH%` when that names an existing directory, otherwise `%USERPROFILE%` (both versions).
- System attributes are `<root>\etc\gitattributes` (skipped with `GIT_ATTR_NOSYSTEM=1`; `GIT_CONFIG_NOSYSTEM` does not skip them). The installer's and PortableGit's file only sets `diff=astextplain` on document types.
- `GIT_TRACE2` reports the effective `core.*`, `init.*` and `safe.*` values with their scope, but not the files Git opened, so the sentinels are the evidence for the file list.

**Decisions.**

1. `EvaluateConfig` gains the Windows order above. `HOME` is resolved as Git for Windows resolves it (`HOME`, else `HOMEDRIVE`+`HOMEPATH` if a directory, else `USERPROFILE`), and it must be an absolute Windows path on a local volume; the POSIX "starts with `/`" check becomes "absolute for the platform".
2. When `XDG_CONFIG_HOME` is unset and **both** `%APPDATA%\Git\<name>` and `$HOME\.config\git\<name>` exist, for any of `config`, `attributes`, `ignore`, the inspection refuses with `attributes_incompatible`: which one Git reads depends on the version, so it cannot be evaluated exactly without a per-version table that would need evidence for every release. When only one exists, the version decides: 2.45 reads only the `$HOME` one; 2.46 and later read either. The boundary 2.46 comes from the release notes; T090 measures 2.45.0 and the runner's current Git, and the addendum asks for 2.46.0 to be measured as well (**Q2**).
3. The XDG-directory defaults that 008 replays (`core.excludesfile`, `core.attributesfile` when the file exists and the key is unset) use the directory chosen by decision 2.
4. `includeIf "gitdir:"` and `gitdir/i:` compare paths in Git's form (`C:/…`, forward slashes). Their case behavior on Windows was not measured; until a test proves it, a conditional include whose condition is `gitdir:` (not `gitdir/i:`) on Windows is refused with `attributes_incompatible`. `onbranch:` is unchanged.

## G-03 Git for Windows' defaults (R-21 item 3)

**Measured** in the system configuration that both distributions ship: `core.autocrlf=true`, `core.fscache=true`, `core.symlinks` (`true` from the runner's installer, `false` from PortableGit), `filter.lfs.{clean,smudge,process}` with `filter.lfs.required=true`, `credential.helper=manager`, `diff.astextplain.textconv`, `http.sslBackend=schannel`, `init.defaultBranch=master`, `pull.rebase=false`; PortableGit adds `color.*`, `help.format`, `rebase.autosquash`. The runner's installer also sets `safe.directory=*`.

- `git init` writes `core.filemode=false` and `core.ignorecase=true` into the new repository's configuration on NTFS, and `core.symlinks=false` unless the system configuration sets it to `true`. Under 008's controlled environment (no system configuration) it writes all three.
- With `core.autocrlf=true`, a CRLF file is stored with LF (`hash-object` with filters gives the LF blob), and Git warns that LF files will be checked out as CRLF.
- With `core.symlinks=true` and the privilege to create symbolic links (the runner's elevated administrator), a mode-120000 entry checks out as a real symbolic link; with `false`, as a plain file holding the target.
- `core.fscache` did not change any `status` result.
- **`core.longpaths`**, unset by default: `git status` on a directory whose path exceeds 260 characters prints `warning: could not open directory …: Filename too long` and **exits 0 without listing what is inside it**. With `core.longpaths=true` the same status lists the untracked file, and `add` and `ls-files` work.

**Decisions.**

1. `core.autocrlf`, `core.symlinks`, `core.filemode` and `core.ignorecase` are already replayed and modeled by 008 (the conversion risk of FR-030–032 and the case equivalence of FR-088 used on macOS); no change beyond the inputs.
2. **`core.longpaths` is added to the replayed keys**, so the private environment sees the person's effective value. In addition, any `status` or diff row whose standard error reports a path it could not open is an observation error, never a complete observation: a silently partial status is what 008 must never act on. With `core.longpaths=false` and a path beyond the limit, the inspection therefore refuses rather than plans.
3. `core.fscache` is not replayed: it is a cache and the measured results are identical without it.
4. The LFS filter, `credential.helper`, `textconv` and `safe.directory` need no Windows rule: 008 already treats a filter with `clean` or `process` as external code for any path its attributes reach, empties `credential.helper`, never runs `textconv` and never uses `safe.directory` (FR-019).
5. The local configuration `git init` writes on Windows (`filemode`, `ignorecase`, `symlinks`) is part of the expected result of 008's init on Windows; the init postconditions accept exactly those keys with those values.

## G-04 Ownership (R-21 item 4)

**Measured.** The runner's user is the built-in Administrator (RID 500), elevated; what it creates is owned by `BUILTIN\Administrators`, not by its own SID.

- With no `safe.directory` anywhere, Git accepts a repository owned by the current user's SID or, for this elevated member of Administrators, by `BUILTIN\Administrators`, and refuses one owned by `NT AUTHORITY\LOCAL SERVICE` with `detected dubious ownership` naming both SIDs (2.45.0 and 2.56.1).
- `safe.directory=*` is honored from the system configuration, from `-c` and from `GIT_CONFIG_COUNT` (2.45.0 and 2.56.1); the controlled environment sets none.

**Decisions.**

1. 008's own ownership check (FR-019), which compares UIDs on POSIX, compares the owner SID of the project root and of the Git directory with the current user's SID, and also accepts `BUILTIN\Administrators` when the current token is elevated and has Administrators enabled: the rule Git applies, and the one `internal/winfs` already uses for state directories (R-06) and the Neovim pipe (R-16). Any other owner is `dubious_ownership`. It is still reported, never repaired, never resolved through `safe.directory`.
2. A standard, non-elevated user could not be measured: every GitHub runner user is an elevated administrator. T090 adds a test that creates a local standard user on the runner and runs the ownership cases as that user (**Q3**).

## G-05 Faults, interruption and sharing on NTFS (R-21 item 5)

**Measured** (the runners' temporary volume is NTFS with POSIX-style unlink and rename; 8.3 names are not generated there):

- A stale `index.lock` or `refs/heads/main.lock` makes Git exit 128 with `File exists`, as on POSIX.
- A ref file, the index or a tracked file held open by another process without delete sharing (as a scanner or an indexer may hold it): `update-ref`, `add` and `rm` fail in 100–250 ms with exit 128 and leave the ref, the index and the file unchanged. With standard input closed, Git for Windows does **not** ask `Should I try again? (y/n)` and does not wait, with or without `GIT_ASK_YESNO`.
- A `hash-object -w` terminated after 300 ms left no temporary object and `git fsck` reported nothing.

**Decisions.** The matrices of 008 run on Windows with these substitutions:

1. **Crash matrix (T110):** each SIGKILL before and after a durable step becomes `TerminateProcess` of the ai-dev process and its job, at the same steps, with the same recovery assertions.
2. **Interruption matrix:** SIGINT and SIGTERM become `CTRL_BREAK_EVENT` to a process in its own console group, and closing the console; the second interrupt's forced exit is kept (R-11).
3. **I/O fault matrix:** EIO, ENOSPC and EDQUOT are injected through the same store seams (they are Go-level ports); Windows adds a sharing violation and access denied from a handle held without delete sharing, at each rename of the store and on Git's ref and index, using the behavior measured above.
4. **Sharing:** a Git row that fails because a file is held open is an ordinary Git failure for 008 (no retry inside Git, no prompt); ai-dev's own renames keep the 2 s retry of R-04.
5. **Races:** `-race -count=3` on `windows-latest` (amd64; Go has no race detector for windows/arm64).
6. **Git 2.45.0:** the real-Git suites run on PortableGit 2.45.0 (T090) as `git-minimum` does on Linux, and on the runner's Git.

## Questions for the owner

- **Q1, arm64 minimum:** accept on arm64 both x64 Git for Windows 2.45.0 or later (emulated) and native arm64 2.48.1 or later (recommended: both were measured or are the same code), or require native arm64 2.48.1 or later?
- **Q2, `%APPDATA%\Git`:** refuse when both user-wide locations exist (recommended, decision G-02.2), and measure PortableGit 2.46.0 in T090 to confirm where reading `%APPDATA%\Git` begins?
- **Q3, standard user:** add the standard-user ownership test to T090 (recommended), or record standard users as unmeasured in the known limitations?

## What T089 appends

With the addendum approved, T089 appends implementation tasks, each with `*_windows.go` files and tests first, for: the Windows layouts and identity (G-01) in `internal/gitprocess` and `internal/gitmanager/toolchain.go`; the configuration, attribute and ignore order and `HOME` resolution (G-02) in `internal/gitmanager/config.go`, `attributes.go` and `ignore.go`; `core.longpaths` and partial-status detection (G-03) in `internal/gitmanager/inspect.go` and `internal/gitprocess`; ownership by SID (G-04) in `internal/gitmanager/path.go`; and the matrices (G-05) in `internal/gitmanager`, `internal/gitstore` and `internal/app`, besides the files T089 already names.
