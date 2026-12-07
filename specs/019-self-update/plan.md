# Implementation Plan: Self-Update and New-Version Notice

**Branch**: `feature/019-self-update` | **Date**: 2026-12-07 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/019-self-update/spec.md`

## Summary

Add `ai-dev update [--check]` (alias `--update`), which finds the latest release as `scripts/install.sh` does, verifies its archive (checksum always, attestation through `gh` when present), checks the new binary's version and replaces the installed file by an atomic rename; and a one-line notice of a newer release, looked up at most once a day from a per-person cache, written after eligible terminal commands and shown in the cockpit's bottom line. A new package `internal/update` owns the network, the archive and the cache; `internal/app` owns routing, eligibility and output; the cockpit only receives a version on a channel. Standard library only.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)

**Primary Dependencies**: standard library only: `net/http`, `crypto/tls`, `crypto/sha256`, `archive/tar`, `compress/gzip`, `encoding/json` (R-01); no new module

**Storage**: one per-person file, `update-check.json`, beside Git Management's state root (R-09); nothing in projects

**Testing**: `go test -race ./...`; `httptest.NewTLSServer` fixtures for every network case; PTY test for the notice; a built-binary test that updates a copy of itself from a local release stand-in (R-11)

**Target Platform**: macOS and Linux, amd64 and arm64 (the release archives); other platforms refuse with `platform_unsupported`, Windows still builds

**Project Type**: CLI

**Performance Goals**: an eligible command ends at most 1 s later than without the check, and only on the run that refreshes the cache (SC-003); every other run reads a ≤ 4 KiB file

**Constraints**: only HTTPS to three GitHub hosts (R-04); release source fixed in code (R-03); `version`, `help`, `completion` never touch the network (F009-FR-001); the cockpit imports no `os`, `net` or `internal/` package (boundary test)

**Scale/Scope**: about 700–900 lines in `internal/update`, 250 in `internal/app`, 30 in `internal/cockpit`, tests, docs

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status |
|---|---|
| I. Specification First | PASS: spec approved by the owner on 2026-12-07, Amendments A1–A2 applied to the specs of 009, 010 and 018 (`a90bc45`) |
| II. Architecture Before Framework | PASS: the boundary follows the spec: one package owns every network and archive operation; the CLI decides eligibility and output; the cockpit stays presentation-only |
| III. Simplicity and YAGNI | PASS: standard library only (R-01); no background process (R-08); one cache file next to existing state (R-09); no update channels, versions or rollback beyond the atomic rename |
| IV. Testable by Design | PASS: every network, verification and cleanup path is driven by TLS test servers and fixtures; eligibility is a pure function; the 1-second bound and the no-network rule are tested (R-11) |
| V. Security by Design | PASS: threats and mitigations below; human approval is the owner's (spec), and `update` runs only on the person's own command; rollback and recovery are documented below before the release is authorized |
| VI. Observability by Design | PASS: every step of `update` is printed or reported in JSON with a reason code; the notice path is silent by design (F019-FR-015) and its state is the inspectable cache file |
| VII. Reproducibility | PASS: no change to `go.mod`/`go.sum`; tests need no network; same CI |
| VIII. AI-Assisted Engineering | PASS: implemented by Claude Code; an independent review before the PR, recorded with findings and resolution |
| IX. Human Authority | PASS: nothing updates without the person running `ai-dev update`; the notice only informs |

### Threats (Constitution V)

| Threat | Mitigation |
|---|---|
| Tampered archive or checksum list in transit | HTTPS with system roots; checksum; attestation via `gh` when present; version check of the staged binary (R-05) |
| Redirect to an attacker's host | redirects only to three exact HTTPS hosts; the latest-release request follows none (R-04) |
| Malicious source through the environment | the source is fixed in the build; no variable changes it (R-03) |
| Partial or interrupted replacement | stage in the same directory, rename; defers and signal context clean up; stale staged files removed (R-05) |
| Privilege escalation | never `sudo`; an unwritable directory is a refusal (R-06) |
| Terminal injection from release metadata | only validated `vX.Y.Z` strings reach the terminal; bodies are not printed (R-02, R-08) |
| Resource exhaustion | size limits on every body, time limits on every request (R-04) |
| Data exposure | requests carry no credential, cookie, path, environment value or version; `User-Agent: ai-dev` only (R-04) |
| Tests contacting GitHub | binaries under test run with `AI_DEV_NO_UPDATE_CHECK=1`; `Dependencies` in tests has no source (R-11) |

Residual risk, documented in `docs/known-limitations.md`: without `gh`, the archive is trusted on the strength of HTTPS to GitHub and the checksum from the same release, as with `install.sh`; a SIGKILL during staging leaves a `.ai-dev.update-*` file until the next update removes it.

Post-design re-check: PASS. No complexity to track.

## Design

### Architecture

```text
cmd/ai-dev/main.go ── Dependencies{…, Update: app.DefaultUpdateDependencies()}
                                     │
internal/app
  app.go       RunWithDependencies: eligibility → start lookup → route → wait ≤1 s → notice
  update.go    RunUpdate (ai-dev update [--check]); text and JSON output; signal context
  notice.go    eligible(args, deps) (pure), noticeLine, startLookup
  catalog.go   + update entry, help, completion; routes + "update", routeAliases + "--update"
  cockpit.go   Config.Update channel; launched commands get AI_DEV_NO_UPDATE_CHECK=1
                                     │
internal/update                (the only package that uses net/http)
  version.go   Parse, Compare, IsRelease
  source.go    Source{RepoURL, Hosts, Client}, DefaultSource, redirect policy, limits
  latest.go    Latest(ctx, source) → version (R-02)
  install.go   Apply(ctx, source, plan) → Result: download, checksum, gh, extract, stage, verify, rename (R-05, R-06)
  cache.go     Load, Save, Due (R-09)
                                     │
internal/cockpit
  model.go     Config.Update <-chan string; Init waits on it; Model.update
  view.go      bottom line suffix
```

`UpdateDependencies` (in `internal/app`) bundles `Source *update.Source`, `LookupEnv`, `Now`, `Executable` (`os.Executable`), `StateDir` (from `gitmanager.ResolveStateRoot`'s parent), `GOOS`, `GOARCH`, `Version` (`version.Read().Version`) and the `system.Executor` used for `gh` and the staged binary. A nil `Source` disables lookups and notices; tests leave it nil unless they test this feature.

### Key decisions

| Decision | Requirement | Research |
|---|---|---|
| Standard library only | owner's choice, Constitution III | R-01 |
| Latest release from the `/releases/latest` redirect | F019-FR-002 | R-02 |
| Source fixed in code, injectable only through `Dependencies` | F019-FR-002 | R-03 |
| HTTPS to three exact hosts, size and time limits | F019-FR-018, FR-019 | R-04 |
| install.sh's verification order; stage in place; rename | F019-FR-004–FR-007 | R-05 |
| Resolve symlinks; refuse unwritable, non-release, unsupported | F019-FR-009, FR-010 | R-06 |
| Lookup alongside the command; ≤ 1 s wait; notice after exit 0/1 only | F019-FR-014–FR-016 | R-08 |
| Cache beside the Git state root | F019-FR-013 | R-09 |
| Cockpit receives a version on a channel | F019-FR-017, F012-FR-006/017 | R-10 |
| No network in tests | SC-006 | R-11 |

### Changes outside the new code

- `internal/app/catalog.go`, `help.go`, `completion.go`: the `update` entry (A1).
- `internal/app/app.go`: `topLevelUsage` names `update` (A1).
- Test helpers that run the built binary: `AI_DEV_NO_UPDATE_CHECK=1`.
- `docs/commands(.es).md`, `docs/security-model(.es).md` (first network use, what is sent, the hosts, the opt-out), `docs/known-limitations(.es).md` (without `gh`; SIGKILL), new `docs/features/019-self-update(.es).md`, `docs/features/018-…` (bottom line), README(.es) (status row, update instructions next to the install script), CHANGELOG(.es) `[Unreleased]` Added. Release as v0.7.0 (R-13).

### Rollback and recovery

Required by the constitution ("Development Workflow and Quality Gates") before the release is authorized.

- **A person who wants the previous version:** `ai-dev update` never downgrades (F019-FR-008), so the way back is the install script, which this feature leaves unchanged: `sh install.sh --version vX.Y.Z`. The documentation states it next to `ai-dev update`.
- **A defective release:** publish a fixed patch release; `/releases/latest` then points to it and `ai-dev update` reaches it. If the defect is serious, mark the bad release as a pre-release on GitHub: `/releases/latest` returns to the previous release at once, the notice stops pointing to the bad one, and `update` stops installing it. Releases are not deleted, so their attestations stay verifiable.
- **A defective `update` command:** the install script is an independent path that does not run the installed binary, so people on a release whose `update` is broken recover with `sh install.sh`.
- **A defective notice:** `AI_DEV_NO_UPDATE_CHECK=1` turns it off with no reinstall; the cache file can be deleted at any time.
- **This feature's first release (v0.7.0):** nobody has `update` before installing v0.7.0 with the install script, so a defect in it cannot block anyone's way to v0.7.1.

## Quality Gates

| Gate | How | Pass condition |
|---|---|---|
| Format | `gofmt -l .` | no output |
| Vet | `go vet ./...` | exit 0 |
| Tests | `go test -race ./...` | exit 0, with no network access (run once with the network off) |
| Static analysis | `staticcheck ./...` for linux and darwin (CI `static-analysis`) | exit 0 |
| Vulnerabilities | `govulncheck ./...` | no reachable vulnerability (net/http is now reachable: checked against Go 1.27.4) |
| Dependencies | `git diff main -- go.mod go.sum` | empty |
| Boundaries | cockpit and guide boundary tests; a new test that only `internal/update` imports `net/http` outside tests | pass |
| Build | `go build ./cmd/ai-dev` for darwin, linux, windows | exit 0 |
| Notice bound | test with a server that never answers | command ends ≤ 1 s after its route returns; output and exit code unchanged |
| Regression | suites of 001–018 | pass, with only the A1–A3 expectations updated (SC-006) |
| Manual | [quickstart.md](quickstart.md) steps 1–8 by the owner | recorded in tasks.md |

## Project Structure

### Documentation (this feature)

```text
specs/019-self-update/
├── spec.md
├── plan.md                 # this file
├── research.md             # R-01 … R-13
├── data-model.md           # versions, source, cache, eligibility, report, transitions
├── quickstart.md           # gates and the owner's manual checks
├── contracts/
│   └── update-cli.md       # usage, outputs, exit codes, notice, requests
├── checklists/
│   └── requirements.md
└── tasks.md                # /speckit-tasks
```

### Source Code (repository root)

```text
internal/update/            # new
├── version.go  source.go  latest.go  install.go  cache.go
└── *_test.go               # TLS fixtures, tampering, hostile values, limits, cleanup
internal/app/
├── update.go  notice.go    # new
├── app.go  catalog.go  cockpit.go  (help/completion data)
└── update_test.go  notice_test.go  routes/catalog/completion tests updated
internal/cockpit/
├── model.go  view.go
└── update_test.go          # new
cmd/ai-dev/
├── main.go                 # Update dependencies
└── update_e2e_test.go      # new: binary updates a copy of itself; PTY notice
```

**Structure Decision**: A new package `internal/update` keeps every network and archive operation in one place, testable without the CLI, as `internal/gitmanager` does for Git. The CLI composes it in `internal/app`, as for every other capability.

## Complexity Tracking

None.
