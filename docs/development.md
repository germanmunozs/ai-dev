# Development and quality

**English** · [Español](development.es.md)

```sh
gofmt -l .                               # must list nothing
go vet ./...
go test ./...
go test -race -timeout 60m ./internal/gitstore ./internal/gitmanager ./internal/app ./cmd/ai-dev
```

The suite combines:
- **Unit tests** for each domain.
- **Fuzzing:** canonical encoding, plan decoding, attributes and Conventional Commits.
- **Integration with real Git**, in isolated temporary directories.
- **A failure matrix** (T110) that injects errors before and after each durable store step.
- **Race tests** (T111) for CAS, locks and the terminal close.
- **Structural tests:** package boundaries, the impossibility of bypassing the `MutationPermit`, and traceability of FR-001–192 and AC-001–032 to existing files and tests.
- **End-to-end tests** of the public CLI by subprocess.

The tests that apply real changes with Git require a **production filesystem** in the temporary directory: APFS on macOS, local ext4 on Linux. On tmpfs they are skipped, because the product correctly refuses it.

Verified evidence (2026-11-18), with the same code on both platforms:

| Platform | Git | Suite | `-race -count=3` |
|---|---|---|---|
| macOS 27 / APFS (arm64) | 2.54.0 | 2322 PASS, 0 FAIL | no races |
| Linux 7.1 / ext4 (loop in a VM, Fedora 44, non-root user) | 2.56.1 | 2322 PASS, 0 FAIL | no races |

It includes:
- **Crash recovery:** 92 real SIGKILLs, one before and one after each durable step.
- **Interruptions:** 168 real interruptions (SIGINT, SIGTERM and SIGHUP) and the forced exit on a second interruption.
- **I/O failures:** EIO, ENOSPC and EDQUOT injected at each step.
- **Hooks:** none runs with real Git, with a negative control that proves the hooks were active.
- **Git Flow:** `git-flow-next` validated with the real 2.1.0 tool.

The independent review is in [`specs/008-git-management/review.md`](../specs/008-git-management/review.md). The CI workflow ([`.github/workflows/ci.yml`](../.github/workflows/ci.yml)) passes on GitHub Actions on macOS (Homebrew Git) and Ubuntu (ext4): gofmt, vet, cross-builds, tests, `-race -count=3` and fuzzing. The `static-analysis` job runs govulncheck and staticcheck, and every action is pinned by commit SHA.

**Windows (020).** The owner has no Windows machine: Windows is verified only on GitHub Actions. The required `windows` job runs on `windows-latest` (amd64) and `windows-11-arm`, on an NTFS temporary directory: the whole suite, the race detector (amd64 only; Go has none for windows/arm64), fuzzing, the PowerShell paste and completion tests in Windows PowerShell 5.1 and PowerShell 7, Neovim's tests, and PSScriptAnalyzer on `install.ps1`; `static-analysis` also runs staticcheck with `GOOS=windows`, and `release-dry-run` builds the release archives twice and requires them identical. The [`windows-evidence`](../.github/workflows/windows-evidence.yml) workflow (on demand, and on pull requests that change it) builds the release archives for the commit, installs them with `install.ps1` and runs the end-to-end scenarios of [`quickstart.md`](../specs/020-windows-native/quickstart.md), uploading a report per runner:

```sh
gh workflow run windows-evidence.yml --ref dev
gh run download <run-id>
```

A test may skip on Windows only with a reason that says why the case cannot exist there: `ntfs-name`, `posix-shell`, `posix-mechanism`, `terminal-bytes`, `no-race`, `tool-missing`, or `not-yet: Txxx` for a task not done yet; a source test enforces the list, and fails on a `not-yet` whose task is marked done.

## Third-party dependencies

Since Feature 012 the binary depends on Bubble Tea v2 and Lip Gloss v2 (22 modules in total, all under the MIT or BSD license). Until then it used only the standard library.

- **Pinned versions:** `go.mod` and `go.sum` pin each module with its checksum, and `go mod verify` must pass.
- **14-day rule:** the newest version published at least 14 days before the date it is added or updated is used. A version is never bumped implicitly: `go mod tidy` may try to, so every update is reviewed in the `go.mod` diff.
- **Vulnerabilities:** govulncheck runs in CI and a reachable vulnerability fails the job.
- **Updates:** Dependabot proposes Go module updates weekly, 14 days after their publication (security updates without that wait). Each proposal is a pull request reviewed like any other: the `go.mod` diff, the license and the checks.
- **Licenses:** only MIT, BSD or Apache-2.0, checked in each module's LICENSE when it is added. The list with dates and licenses is in [`specs/012-terminal-cockpit/tasks.md`](../specs/012-terminal-cockpit/tasks.md).
- **`golang.org/x/sys`:** a direct dependency since Feature 020, for the Windows system calls; only Windows files import it.
- **Boundary:** only `internal/cockpit` imports these libraries, and a boundary test stops it from importing domain packages, `os/exec`, `net` or `syscall`, and from calling functions that write.

## Install a development build for testing

To try changes that are not in a release yet, [`scripts/install-dev.sh`](../scripts/install-dev.sh) builds this checkout and puts the binary in `~/.local/bin/ai-dev`. It marks the version as `v0.7.1-dev+<commit>`, with `.dirty` if there are uncommitted changes. It does not edit shell startup files, configuration or credentials: if `~/.local/bin` is not on your `PATH`, it tells you what to add.

```sh
scripts/install-dev.sh                      # build and install (--prefix DIR for another destination)
scripts/install-dev.sh --sandbox ~/ai-dev-sandbox
cd ~/ai-dev-sandbox/project
PATH="$HOME/ai-dev-sandbox/fake-agents:$PATH" ai-dev tui   # with fake agents that only print their arguments
scripts/install-dev.sh --uninstall          # removes the binary, only if it is ai-dev
rm -rf ~/ai-dev-sandbox
```

The sandbox is a git repository with one feature (`specs/001-demo`) and fake `claude` and `codex` commands, for trying `ai-dev setup`, `ai-dev tui` and `ai-dev agent run` without starting real agents. Without the fakes on `PATH`, the real agents are used.

A local build reports the version Go assigns to it and its commit. For a release, the version is set at link time:

```sh
go build -ldflags "-X github.com/germanmunozs/ai-dev/internal/version.Version=v0.7.0" -o ai-dev ./cmd/ai-dev
```

You can also install with `go install github.com/germanmunozs/ai-dev/cmd/ai-dev@latest`, or download a binary from [Releases](https://github.com/germanmunozs/ai-dev/releases). Each release has one archive per platform (macOS and Linux, amd64 and arm64, `.tar.gz`; Windows amd64 and arm64, `.zip`, from v0.8.0), `SHA256SUMS` and a signed provenance attestation. To verify it before use:

```sh
shasum -a 256 -c SHA256SUMS --ignore-missing
gh attestation verify ai-dev_v0.7.0_darwin_arm64.tar.gz --repo germanmunozs/ai-dev
```

**Publishing a release** (project maintainer):
1. On `dev`, the `[Unreleased]` section of [`CHANGELOG.md`](../CHANGELOG.md) (English) and of [`CHANGELOG.es.md`](../CHANGELOG.es.md) (Spanish) becomes `[X.Y.Z] - YYYY-MM-DD`.
2. `dev` is merged into `main` through a pull request with the checks passing.
3. The tag `vX.Y.Z` is created and pushed on that `main` commit. A repository ruleset lets only its administrators create, move or delete `v*` tags.

The [`release.yml`](../.github/workflows/release.yml) workflow rejects tags that are not `vX.Y.Z`, are not on `main` or have no section in `CHANGELOG.md`, whose English text becomes the release notes. It builds with the tag's version, produces the archives and `SHA256SUMS`, signs the provenance and creates the release.

## Engineering process

The project follows **Spec Kit** and a [constitution](../.specify/memory/constitution.md) with nine principles:

1. Specification First
2. Architecture Before Framework
3. Simplicity / YAGNI
4. Testable by Design
5. Security by Design
6. Observability by Design
7. Reproducibility and Automation
8. AI-Assisted Engineering
9. Human Authority

```mermaid
flowchart LR
    s["/speckit-specify<br/>spec.md"] --> c["/speckit-clarify"]
    c --> p["/speckit-plan<br/>plan.md, contracts/,<br/>data-model.md"]
    p --> t["/speckit-tasks<br/>tasks.md"]
    t --> an["/speckit-analyze"]
    an --> im["/speckit-implement"]
    im --> rv["independent review<br/>(Constitution VIII)"]
    rv --> hg{{"Human Gate"}}
```

An agent never records a human approval on a person's behalf. Design deviations are noted as "proposed, pending human approval" in `tasks.md` and in `contracts/` until the maintainer approves them. In Feature 008, the maintainer delegated those decisions on 2026-11-18, so they were recorded as "accepted under delegation" after the independent review, never as an individual approval of theirs.
