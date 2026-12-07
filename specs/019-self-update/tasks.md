# Tasks: Self-Update and New-Version Notice

**Input**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/update-cli.md` and `quickstart.md` in this directory.

**Tests**: mandatory (constitution IV), written before the code they cover; each must be seen failing before its implementation. Each test task names the requirement or success criterion it proves.

- **Network tests** use `httptest.NewTLSServer` and its client through `update.Source`; no test contacts GitHub (SC-006, research R-11).
- **Release fixtures** are built in the test: a gzip tar holding an `ai-dev` file (a tiny shell script printing a chosen `version --format json`, or a copy of the built binary for the end-to-end test), its `SHA256SUMS`, and the redirect of `/releases/latest`.
- **`gh`** is faked by the `system.Executor` of `UpdateDependencies` (LookPath and Run), never the real CLI.
- **No test changes `go.mod` or `go.sum`** (plan, Dependencies gate).

**Owner decisions applied**: spec approved 2026-12-07 ("si, apruebo la 019, haz el commit y ejecuta /speckit-plan"); plan approved 2026-12-07 ("si, apruebo el plan, haz el commit y ejecuta /speckit-tasks"); tasks approved 2026-12-07 ("si, apruebo las tareas, haz el commit y ejecuta /speckit-analyze").

**After `/speckit-analyze`** (2026-12-07, "si, aplícalas todas y haz el commit"):
- **C1 (CRITICAL):** plan section "Rollback and recovery"; the feature documentation says how to go back to a previous version (T031).
- **U1:** `platform_unsupported` names WSL2 (spec FR-009, contract, T015).
- **A1:** the network rule applies to the ai-dev process itself (spec FR-018).
- **I1:** `Version` belongs to `UpdateDependencies` from T012. **I2:** help requests never show the notice (spec FR-016). **I3:** `update` looks up the latest release with a 15 s limit (R-04). **G1:** concurrent installs (T017). **G2:** SC-006's evidence (T036). **T1:** one name, "update-check cache". **E1:** a usage error may use the day's lookup (R-08).

## Phase 1: Setup

- [X] T001 Record the baseline: run `gofmt -l .`, `go vet ./...` and `go test -race ./...` on `ae9dc78`'s code (unchanged on this branch) and note under "Implementation record" that they pass.
- [X] T002 [P] Set `AI_DEV_NO_UPDATE_CHECK=1` in the environment of every test that runs the built binary in a pseudo-terminal (`internal/app/cockpit_pty_test.go`, `completion_pty_test.go`, `setup_wizard_pty_test.go`, `new_wizard_pty_test.go`, and any other `*_test.go` found by `grep -rln 'pty' --include='*_test.go' cmd internal` that starts the binary with a terminal on stdout and stderr), so no later phase lets a test reach GitHub (research R-11). Tests still pass.

## Phase 2: Foundational (blocks every story)

- [X] T003 [P] Tests in `internal/update/version_test.go`, written before T004 (F019-FR-010, research R-07, data-model "Release Version"): `Parse` accepts `v0.6.0`, `v10.20.30`, `v999999999.0.0` and `v01.2.3` (as `release.yml`'s tag regex does, comparing as 1); rejects `0.6.0`, `v0.6`, `v0.6.0-dev+abc`, `v0.6.0+dirty`, `(devel)`, `unknown`, `v1.2.3\x1b[31m`, `v1234567890.0.0`, ` v1.2.3`, empty; `Compare` orders by major, minor, patch numerically (`v0.10.0 > v0.9.9`); `IsRelease` equals `Parse` succeeding.
- [X] T004 Implement `internal/update/version.go`: `type Version struct{ Major, Minor, Patch int }`, `Parse(string) (Version, bool)` with the regex `^v[0-9]{1,9}\.[0-9]{1,9}\.[0-9]{1,9}$`, `Compare`, `String`, `IsRelease`. Package doc: "Package update is ai-dev's only network client: it finds, verifies and installs releases (Feature 019)." Make T003 pass.
- [X] T005 [P] Tests in `internal/update/source_test.go`, written before T006 (F019-FR-018, FR-019, SC-005, research R-04): with a TLS test server as the only allowed host, a redirect to the same host is followed; a redirect to another host, to `http://`, or a 6th redirect fails with an error naming the refused URL's host only; a request to an `http://` URL is refused before dialing; requests carry `User-Agent: ai-dev` and no `Cookie` or `Authorization`; a body larger than the limit is cut and reported as too large; a server that never answers is abandoned at the context deadline; `DefaultSource()` has repository URL `https://github.com/germanmunozs/ai-dev` and exactly the hosts `github.com`, `objects.githubusercontent.com`, `release-assets.githubusercontent.com`.
- [X] T006 Implement `internal/update/source.go`: `type Source struct{ RepoURL string; Hosts []string; Client *http.Client }`, `DefaultSource()`, `NewSource(repoURL string, hosts []string, base *http.Client) *Source` that wraps the client's transport with the redirect policy and no cookie jar, `get(ctx, url string, limit int64, follow bool) (*http.Response, []byte, error)` with `io.LimitReader(limit+1)`. Constants: `sumsLimit = 64 << 10`, `archiveLimit = 128 << 20`. Make T005 pass.
- [X] T007 [P] Tests in `internal/update/latest_test.go`, written before T008 (F019-FR-002, research R-02, SC-005): `/releases/latest` answering 302 to `<repo>/releases/tag/v0.7.0` → `v0.7.0`; the redirect is not followed (the tag page handler fails the test if reached); 200, 404, a `Location` on another host or repository, a tag `v0.7.0-rc1`, a tag with `%1b` or `\x1b`, a 10 KiB `Location` → `release_unknown` and an error whose text contains no byte of the hostile value; network failure → `network_failed`.
- [X] T008 Implement `internal/update/latest.go`: `Latest(ctx, *Source) (Version, error)` returning `*Error{Reason, Detail}` with the reason codes of research R-12. Define `type Error` and the reason constants in `internal/update/errors.go`. Make T007 pass.
- [X] T009 [P] Tests in `internal/update/cache_test.go`, written before T010 (F019-FR-013, FR-014, research R-09, data-model "Update-Check Cache"): `Save` creates the directory 0700 and the file 0600 through a temporary file (no partial file seen by a concurrent `Load`); `Load` of a missing file, a 5 KiB file, invalid JSON, another `schema_version`, an invalid `latest`, a `checked_at` 2 h in the future → absent; `Due` is true when absent or ≥ 24 h old and false at 23 h 59 m; a failed attempt saved with `latest` absent keeps the previous `latest`; `StateDir("darwin", env)` and `StateDir("linux", env)` give the parent of `gitmanager.ResolveStateRoot` for the same environment.
- [X] T010 Implement `internal/update/cache.go`: `type Check struct{ CheckedAt time.Time; Latest *Version }`, `Load(dir string) (Check, bool)`, `Save(dir string, c Check) error`, `Due(c Check, ok bool, now time.Time) bool`, `Record(dir string, now time.Time, latest *Version)` (loads, keeps the previous `latest` on failure, saves). The directory comes from `internal/app` (the parent of `gitmanager.ResolveStateRoot`), so `internal/update` does not import `gitmanager`. Make T009 pass.
- [X] T011 [P] Boundary test `internal/update/boundary_test.go` (plan, Boundaries gate): no production file outside `internal/update` imports `net`, `net/http`, `net/url` or `crypto/tls` (walk the module's non-test `.go` files and parse imports), and `internal/update` imports no `internal/` package except `internal/system`.
- [X] T012 Add `UpdateDependencies` to `internal/app/app.go` (plan "Architecture"): `Source *update.Source`, `LookupEnv func(string) (string, bool)`, `Now func() time.Time`, `Executable func() (string, error)`, `GOOS`, `GOARCH string`, `Executor system.Executor`, `Version func() string` (default `version.Read().Version`); field `Update UpdateDependencies` in `Dependencies`; `DefaultUpdateDependencies()` with `update.DefaultSource()`, `os.LookupEnv`, `time.Now`, `os.Executable`, `runtime.GOOS/GOARCH`, `system.OSExecutor{}`; `cmd/ai-dev/main.go` passes it. A test in `internal/app/routes_test.go` asserts that the zero `Dependencies` has a nil `Update.Source` (SC-006).

**Checkpoint:** versions, the network boundary, the latest-release lookup and the cache are proven; no command uses them yet.

## Phase 3: User Story 2, check without changing anything (P1) 🎯 MVP

**Goal**: `ai-dev update --check` (and `--update --check`) reports installed and latest versions. **Independent test**: TLS stand-in with a newer and an equal release, text and JSON.

- [X] T013 [P] [US2] Catalog tests in `internal/app/catalog_test.go`, `help_test.go`, `completion_test.go` and `routes_test.go`, written before T014 (F019-FR-001, amendment A1, contract "Usage"): the catalog holds `update` with options `--check` and `--format text|json`; `ai-dev help` lists it; `ai-dev update --help` shows the contract's description, options, "Changes" and exit codes; the top-level usage line equals the contract's; `ai-dev --update --check` routes to the same command as `ai-dev update --check`; completion offers `update` after `ai-dev`, `--check --format --help` after `ai-dev update`, `text json` after `--format`; the route/catalog parity test passes.
- [X] T014 [US2] Implement the catalog entry in `internal/app/catalog.go`, `topLevelUsage` in `internal/app/app.go`, `routes["update"]` and `routeAliases["--update"]`. Make T013 pass.
- [X] T015 [P] [US2] Command tests in `internal/app/update_test.go`, written before T016 (F019-FR-003, FR-009, FR-010, FR-011, User Story 2, contract "Text output", "JSON output", "Exit codes"): with a TLS stand-in and an installed version injected through `UpdateDependencies.Version`: newer release → text line of the contract, exit 0; JSON `outcome:"update_available"`, `update_available:true`; equal or older → `up_to_date`, exit 0; installed `v0.6.1-dev+abc` or `unknown` → `refused`, `not_a_release`, exit 1, and no request reaches the server; GOOS `windows` or GOARCH `386` → `platform_unsupported` naming WSL2, exit 1, no request; `not_a_release` names `scripts/install.sh`; server down → `failed`, `network_failed`, exit 1; usage errors (`update extra`, `--format xml`) → usage line on stderr, exit 2; in JSON mode stderr is empty for exit 0 and 1; `--check` records the lookup in the cache (`Record`) and writes nothing else under the state directory or the installed file's directory.
- [X] T016 [US2] Implement `internal/app/update.go`: `RunUpdate(ctx, args, deps UpdateDependencies, stdout, stderr) int` parsing `--check` and `--format`; refusals of research R-06 before any request; `update.Latest`; `update.Record`; text and `ai-dev.update/v1` JSON output with `report.WriteJSON`; `Sanitize`d `installed` and `detail`. The route passes `deps.Update` and the state directory (parent of `gitmanager.ResolveStateRoot(GOOS, LookupEnv)`; on error, no cache, no failure). Make T015 pass.

**Checkpoint:** a person or a script can ask whether a newer release exists.

## Phase 4: User Story 1, update with one command (P1)

**Goal**: `ai-dev update` installs the latest release after verifying it. **Independent test**: TLS stand-in with a newer release; the installed file in a temporary directory.

- [X] T017 [P] [US1] Install tests in `internal/update/install_test.go`, written before T018 (F019-FR-004–FR-008, FR-012, SC-002, research R-05, R-06): with an installed file `dir/ai-dev` (and a symlink `bin/ai-dev → dir/ai-dev` as the executable path) and a release fixture: success replaces `dir/ai-dev` (not the symlink) with mode 0755, returns `verification{checksum: verified, attestation: verified}` when the fake executor has `gh` and its `attestation verify <file> --repo germanmunozs/ai-dev` succeeds, `skipped_no_gh` when `LookPath("gh")` fails. Each failure leaves `dir/ai-dev` byte-for-byte unchanged, no `.ai-dev.update-*` in `dir`, no temporary directory left, and the reason: archive 404 → `download_failed`; `SHA256SUMS` without the entry → `checksum_missing`; wrong hash → `checksum_mismatch`; `*name` form accepted; gh failure → `attestation_failed`; archive without `ai-dev`, with `ai-dev` as a directory or symlink, or larger than the limit → `archive_invalid`; staged binary reporting another version → `version_mismatch`; unwritable `dir` → `not_writable` (skip when running as root); context cancelled during the download, after the checksum and after staging → `interrupted`. A stale `dir/.ai-dev.update-123` is removed by a successful run. Two `Install` calls started together on the same target, both succeeding, leave a regular file equal to the release binary and no staged file (spec edge case "Two `ai-dev update` at the same time"). Executor calls are exactly `gh attestation verify …` and `<staged> version --format json`, with fixed argument vectors.
- [X] T018 [US1] Implement `internal/update/install.go`: `Install(ctx, src *Source, exec system.Executor, target string, tag Version, goos, goarch string) (Result, error)` following research R-05 steps 1–7 and R-06 (target resolved by the caller through `os.Executable` + `filepath.EvalSymlinks`, then checked regular). Make T017 pass.
- [X] T019 [P] [US1] Command tests in `internal/app/update_test.go`, written before T020 (User Story 1 scenarios 1–4, contract "Text output"): `ai-dev update` with a newer release prints the contract's five lines (or the `gh` note) and exit 0; JSON `outcome:"updated"`, `verification`, `path`; up to date → the "nothing to update" line, no download (the archive handler fails the test if reached); each `install` failure → one `ai-dev: update: failed: <reason>: …` line on stderr, exit 1; `not_writable` names `scripts/install.sh --prefix`.
- [X] T020 [US1] Extend `RunUpdate` in `internal/app/update.go` to call `update.Install` when not `--check`, with its own `signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)` (unix) so the defers run on those signals (research R-05); `Executable` resolved and checked here. Make T019 pass.
- [X] T021 [US1] End-to-end test `cmd/ai-dev/update_e2e_test.go` (SC-001, SC-002): build the binary twice with `-ldflags -X …version.Version=v0.6.0` and `=v0.7.0`; serve the second as a release fixture from a TLS stand-in; copy the first into a temporary directory; run `app.RunWithDependencies` in-process with `update` and the stand-in's `Source`, `Executable` returning the copied path, `Version` returning `v0.6.0` and the real `system.OSExecutor` without `gh` on `PATH` (so the staged binary really runs); afterwards running the copied file reports v0.7.0. The source cannot be injected into the built binary itself (research R-03), so the binary's own `main` is not used here. A second test re-executes the test binary itself in a helper mode (selected by a `TestMain` flag of the test binary, which exists only in tests) that runs `update` in-process against a stand-in that stalls the archive, sends it SIGTERM, and checks that the old file is intact and that no staged file or temporary directory remains.

**Checkpoint:** MVP complete: check and update (SC-001, SC-002).

## Phase 5: User Story 3, the notice on commands (P2)

**Goal**: the one-line notice after eligible commands, at most one lookup a day, at most 1 s extra. **Independent test**: eligibility table, slow server, PTY.

- [X] T022 [P] [US3] Eligibility tests in `internal/app/notice_test.go`, written before T023 (F019-FR-016, data-model "Notice Eligibility", SC-004): a table over every rule: commands `version`, `--version`, `help`, `-h`, `--help`, `completion`, `update`, `--update`, `tui`, `doctor --help` and `help doctor` → false; `doctor`, `agents`, `workflow state 001` → true when every other rule holds; `--format json` and `--format=json` anywhere → false; `Stdout` or `Stderr` not a terminal (a `bytes.Buffer`) → false; `AI_DEV_NO_UPDATE_CHECK=1`, `=x` → false, `=` (empty) → true; `CI=true` → false; installed `v0.6.1-dev+abc`, `unknown` → false; GOOS `windows` → false; nil `Source` → false. The function takes a `isTerminal func(io.Writer) bool` so the table needs no PTY.
- [X] T023 [US3] Implement `internal/app/notice.go`: `eligible(args []string, deps Dependencies, isTerminal func(io.Writer) bool) bool` (pure), `noticeLine(installed, latest update.Version) string` per the contract, `startLookup(ctx, deps, dir) <-chan *update.Version` (runs `update.Latest` with a 5 s limit and `update.Record`), and `finishNotice(...)` that waits ≤ 1 s on the channel, then reads the cache and writes the line when newer. Make T022 pass.
- [X] T024 [P] [US3] Flow tests in `internal/app/notice_test.go`, written before T025 (F019-FR-014, FR-015, SC-003, SC-004, User Story 3 scenarios 1–4): with eligibility forced true: cache fresh and newer → the line after the command's output, server not contacted; cache fresh and equal → nothing; cache due and server answering newer → line, cache updated; cache due and server never answering → the command's stdout and exit code identical to a run with the notice disabled, `RunWithDependencies` returns ≤ 1.2 s after the route returns (measured with a route that returns at once), cache `checked_at` updated, no output; server returning hostile data → nothing printed, `latest` kept; a route exiting 2 → no line; 50 consecutive runs within 24 h make one request.
- [X] T025 [US3] Wire `RunWithDependencies` in `internal/app/app.go`: compute `eligible` after the help request and before routing; if eligible and due, `startLookup`; after the route, `finishNotice` when the code is 0 or 1. Make T024 pass.
- [X] T026 [US3] PTY test in `internal/app/notice_pty_test.go` (User Story 3 scenario 1–2): the built binary run with a fresh cache naming a newer release (written into a temporary `XDG_STATE_HOME`/`HOME`) and `AI_DEV_NO_UPDATE_CHECK` unset, `CI` unset, linked as `v0.6.0`: `ai-dev doctor` in a PTY ends with the notice line; through a pipe, with `--format json`, with `AI_DEV_NO_UPDATE_CHECK=1` and with `CI=1`, no notice. The cache is fresh, so no request is made; the test fails if one is (no source is reachable: `DefaultSource` would need the network, so a fresh cache is the precondition, asserted first).

**Checkpoint:** people learn of new releases while working (SC-003, SC-004).

## Phase 6: User Story 3, the notice in the cockpit (P2)

- [X] T027 [P] [US3] Cockpit tests in `internal/cockpit/update_test.go`, written before T028 (F019-FR-017, amendment A2, contract "Cockpit bottom line"): with `Config.Update` a channel that receives `v0.7.0` and closes, the command returned by `Init` yields a message after which the bottom line at 120×40 ends with `ai-dev v0.6.0 · update v0.7.0 available: ai-dev update`; at 100×30 the key hints are shortened first; in ASCII mode `·` is `-`; with a nil channel or one closed without a value, the bottom line is unchanged; no test needs a timer or polling; every line keeps the window width.
- [X] T028 [US3] Implement in `internal/cockpit/model.go` (`Config.Update`, `Model.update`, `updateMsg`, `Init` batching a wait on the channel) and `view.go` (bottom line suffix). The cockpit boundary test still passes. Make T027 pass.
- [X] T029 [P] [US3] App tests in `internal/app/cockpit_test.go`, written before T030 (F019-FR-017, research R-10): `cockpitConfig` sets `Update` to nil when ineligible (opt-out, CI, non-release, unsupported, nil source); with a fresh cache naming a newer release, the channel yields that version and closes; with an equal release, it closes without a value; the cockpit runner's `system.Spec.Env` contains `AI_DEV_NO_UPDATE_CHECK=1` for every launched action.
- [X] T030 [US3] Implement in `internal/app/cockpit.go`: eligibility for `tui` (rules 4–7), the channel fed from the cache or from `startLookup`, and `Env: []string{"AI_DEV_NO_UPDATE_CHECK=1"}` on launches. No stderr notice after the cockpit. Make T029 pass.

## Phase 7: Documentation

- [X] T031 [P] New `docs/features/019-self-update.md` and `.es.md`: what `update` and `update --check` do, the verification, the notice and how to turn it off, the cache file location, what ai-dev sends over the network; a "Going back to a previous version" section with `sh install.sh --version vX.Y.Z` and the opt-out (plan, "Rollback and recovery"); link it from README(.es) and `docs/` index sections where 018 is linked.
- [X] T032 [P] `docs/commands.md` and `.es.md`: the `update` row ("Yes: the installed ai-dev file") and `--update` alias; a short "New-version notice" paragraph.
- [X] T033 [P] `docs/security-model.md` and `.es.md`: a "Network" section: the only requests (contract table), the hosts, no credentials or telemetry, the fixed source, the verification chain, the opt-out; `SECURITY.md`(.es) if it states ai-dev makes no network access.
- [X] T034 [P] `docs/known-limitations.md` and `.es.md`: without `gh` only the checksum is verified; SIGKILL during staging leaves a `.ai-dev.update-*` file until the next update; installations through package managers are replaced in place like any other.
- [X] T035 [P] `docs/features/018-tui-multipanel-layout.md` and `.es.md` (the bottom line may show the update notice); README(.es): status row "019 Self-Update | `ai-dev update`, new-version notice | Implemented", and `ai-dev update` named next to the install script in the installation section; CHANGELOG(.es) `[Unreleased]` Added: `ai-dev update` and the notice (019).

## Phase 8: Polish and gates

- [X] T036 Run every gate of plan.md "Quality Gates", including `go test -race ./...` once with the network disabled (for example `sandbox-exec` deny network on macOS or `unshare -n` on Linux; otherwise record that it was not possible and rely on the boundary and source tests), and record each result here (SC-006). This run, with T011's boundary test, is SC-006's evidence; T012's assertion only guards the default.
- [X] T037 Independent review of the branch by `/code-review`, recording implementing agent, reviewing agent, findings and resolution here and in the PR (constitution VIII).
- [X] T038 Owner's manual check: the eight steps of `quickstart.md` on macOS, recorded here with the date and the owner's words (constitution IX). Pending until the owner performs it; steps 1–3 need a v0.7.0 release, so they may be run after publishing, against the previous release installed with `install.sh`.

## Dependencies

- Phase 1 → Phase 2 → Phase 3 (US2) → Phase 4 (US1). Phase 5 depends on Phase 3 (lookup, cache, `UpdateDependencies`); Phase 6 on Phase 5's `startLookup`. Phase 7 can start after Phase 3; Phase 8 after all.
- Within each phase, a test task precedes the implementation task it names; tasks marked [P] touch different files from the other open tasks of their phase.

## Parallel examples

- Phase 2: T003, T005, T007, T009 and T011 together (five test files); then T004 → T006 → T008 and T010 in parallel with them.
- Phase 3: T013 and T015 together; then T014, then T016.
- Phase 7: T031–T035 together.

## Implementation strategy

1. **MVP = US2 + US1** (both P1): `update --check` then `update`. Mergeable on their own: without the notice, nothing contacts the network unless the person runs `update`.
2. **US3** (notice on commands, then the cockpit): the first automatic network contact, behind the eligibility rules and the opt-out.
3. Documentation, gates, review and the owner's manual check; release as v0.7.0.
4. One PR per phase, stacked on `feature/019-self-update`, as in 018.

## Implementation record

- **T001 (2026-12-07):** on `ae9dc78`'s code, `gofmt -l .` printed nothing, `go vet ./...` passed and `go test -race ./...` exited 0.
- **T002:** the four PTY test files of `internal/app` (`cockpit_pty_test.go`, `completion_pty_test.go`, `setup_wizard_pty_test.go`, `new_wizard_pty_test.go`) set `AI_DEV_NO_UPDATE_CHECK=1` through the constant `noUpdateCheck`. The `cmd/ai-dev` tests that run the binary read its output through a pipe, so they are never eligible for the notice; they need no change.
- **Phase 2 (T003–T012), deviations:**
  1. **T007/T008:** Go's HTTP transport itself rejects a `Location` header with control characters, and its error quotes the header. Such a response is therefore `network_failed`, not `release_unknown`, and every network error text is cleaned before it is kept: printable ASCII only, at most 200 bytes (`clean` in `internal/update/errors.go`, F019-FR-019). The test accepts either reason for hostile responses and checks the cleaned detail.
  2. **T009/T010:** the state directory is computed in `internal/app` (`updateStateDir`, tested in `internal/app/updatedeps_test.go`), not in `internal/update`, which may not import `gitmanager` (T010's own rule). The cache tests and the code were written in one step; the tests were then seen failing without `cache.go` (build failure) and passing with it.
  3. **T011:** `internal/editor/rpc.go` imports `net` to dial Neovim's Unix socket (Feature 014). The boundary test allows `net` in that file only, and `TestEditorDialsUnixOnly` checks it dials only `"unix"` and never listens. `net/http`, `net/url` and `crypto/tls` are allowed only in `internal/update`.
  4. **T012:** `UpdateDependencies` and its defaults are in the new file `internal/app/updatedeps.go`; `app.go` gains only the `Update` field.
- **Phase 2 gates:** `gofmt -l .` empty; `go vet ./...`; `staticcheck ./...` for darwin and linux; `GOOS=windows go build ./...`; `go test -race ./internal/update ./internal/app ./cmd/ai-dev` pass.
- **Phase 3 (T013–T016), deviations:**
  1. **T013:** the usage-line literal was updated in the seven test files that repeat it (amendment A1 only); completion cases for `update` were added to the existing table.
  2. **T016:** until Phase 4 (T020), `update` without `--check` reports like `--check`; nothing is installed. Refusals and the lookup are shared by both forms. A missing `Source` is an internal error (exit 2), as a missing gate store is.
  3. **T016:** `update.clean` became the exported `update.Clean`, used to keep the installed version, the platform and error details to printable ASCII in both outputs.
- **Phase 3 gates:** `gofmt -l .` empty; `go vet ./...`; `staticcheck ./...` (darwin, linux); `GOOS=windows go build ./...`; `go test -race ./...` exit 0.
- **Phase 4 (T017–T021), deviations:**
  1. **T017/T018:** stale `.ai-dev.update-*` files are removed only when more than an hour old. The first version removed every one and could delete the staged file of a concurrent update, which `TestInstallConcurrent` would have hit; the test runs 30 times under the race detector. The test also checks that a recent staged file is kept.
  2. **T017:** the 128 MiB archive limit is covered by the source tests (T005), not by a 128 MiB fixture.
  3. **T018:** the staged file is created before any download, as the writability test of research R-06, so `not_writable` is decided before any request to the release assets.
  4. **T020:** the progress line "Installed: vX. Latest release: vY." precedes the install script's lines, so a failure is read with the versions involved.
  5. **T021:** the end-to-end tests run in `cmd/ai-dev` with a `TestMain` whose helper mode (`AI_DEV_TEST_UPDATE_HELPER`) exists only in the test binary. They use real processes but never find `gh`. They were written after T020 and passed on their first run; they test the integration rather than drive it.
- **Phase 4 gates:** `gofmt -l .` empty; `go vet ./...`; `staticcheck ./...` (darwin, linux); `GOOS=windows go build ./...` and `go vet`; `go test -race ./...` exit 0.
- **Phase 5 (T022–T026), deviations:**
  1. **T023:** `eligible` takes the terminal test as an argument; `RunWithDependencies` passes the package variable `noticeTerminal` (`writerIsTerminal`), which the flow tests replace. The rules that do not depend on the command are `noticeAllowed`, for the cockpit in Phase 6.
  2. **T023:** the lookup runs on a context detached from the command's (`context.WithoutCancel`) with its own 5 s limit, so a Ctrl-C of a long command (`watch`) does not record a failed attempt.
  3. **T023:** a process can end while its lookup is still saving the cache (a command waits at most 1 s). `update.Save` now removes `.update-check-*` temporary files more than an hour old, tested in `cache_test.go`.
  4. **T024:** the "1.2 s" bound is measured over the whole run of `git commit validate`, which ends at once; the fixture of a stale cache naming v0.6.5 was corrected to v0.6.0 (v0.6.5 is a newer release, and the notice for it was right).
  5. **T026:** the PTY test runs `git commit validate`, which needs no project, instead of `doctor`; it checks first that `--format json` is accepted by that command, so the JSON case is a real one.
- **Phase 5 gates:** `gofmt -l .` empty; `go vet ./...`; `staticcheck ./...` (darwin, linux); `GOOS=windows go build ./...`; `go test -race ./...` exit 0.
- **Phase 6 (T027–T030), deviations:**
  1. **T028:** the update notice keeps at least 40 columns for the key hints; below that it drops ": ai-dev update" (contract "Cockpit bottom line"). The cockpit sanitizes the value it receives, though `internal/app` sends only a parsed version (`TestUpdateNoticeSanitized`).
  2. **T030:** in the cockpit, `internal/app` waits for the whole lookup (at most 5 s) before sending on the channel: the cockpit keeps running, so the 1-second bound of commands does not apply. The app tests are in a new file, `internal/app/cockpit_update_test.go`.
- **Phase 6 gates:** `gofmt -l .` empty; `go vet ./...`; `staticcheck ./...` (darwin, linux); `GOOS=windows go build ./...`; `go test -race ./...` exit 0; the cockpit boundary test passes.
- **Phase 7 (T031–T035):** besides the files the tasks name, `docs/architecture(.es).md` gained the `update` package, its boundary rule and the cache in the persistence table, and `SECURITY(.es).md` gained the scope of `ai-dev update` and the notice. The documentation tests (translations in step, links and anchors) pass.
- **T036 (2026-12-07), every gate of plan.md:**

  | Gate | Result |
  |---|---|
  | Format | `gofmt -l .`: no output |
  | Vet | `go vet ./...`: pass |
  | Static analysis | `staticcheck ./...` v0.8.2 for darwin and linux: pass |
  | Vulnerabilities | `govulncheck ./...` v1.10.0: no vulnerabilities found (`net/http` now reachable) |
  | Dependencies | `git diff origin/main -- go.mod go.sum`: empty |
  | Build | `go build ./cmd/ai-dev` for darwin, linux, windows: pass |
  | Boundaries | cockpit, guide and `internal/update` network boundary tests: pass |
  | Tests without network | `go test -race ./...` under `sandbox-exec` with outbound network to any non-localhost address denied (checked first: `curl https://github.com` fails, a localhost server answers): every package passes except `TestWatchBlockedClient`, which the sandbox prevents from running `/bin/ps`. That test passes outside the sandbox; it uses no network. |
  | Notice bound | `TestNoticeFlow/server_never_answers`: the command ends within 1.2 s with a server that never answers, with the same output and exit code |
  | Regression | suites of 001–018 pass, with only the usage-line and catalog expectations of amendment A1 updated |

  Found and fixed by this run: `TestNoticeFlow/server_never_answers` could fail its cleanup because the lookup, which outlives the command by design, wrote the cache while the test's temporary directory was being removed. The test now waits for the lookup's attempt to be recorded; it passed 20 runs in a row under `-race`. This is SC-006's evidence, with T011's boundary test; T012's assertion only guards the default.
- **T037 (2026-12-07), independent review:** implementing agent Claude Code (Opus 5.5); reviewing agent `/code-review` on `feature/019-phase8-gates`, a separate agent with its own context. Nine findings, resolved in `feature/019-review-fixes`, each reproduced first by a failing test where it changes behavior:

  | # | Finding | Resolution |
  |---|---|---|
  | R1 | A lookup slower than the 1 s wait was killed with the process before it was recorded, so every command looked up again and waited 1 s | The attempt is recorded when the lookup starts, keeping the release seen before; the lookup records the release only on success. `TestNoticeSlowLookupCountsOnce` |
  | R2 | Downloads had no time limit, against research R-04 | 5 min for the archive, 15 s for `SHA256SUMS`. `TestInstallDownloadTimeout` |
  | R3 | A Ctrl-C during the lookup of `update` was recorded as a failed attempt, silencing the notice for 24 h | Not recorded when the command's context was cancelled. `TestUpdateCancelledLookupIsNotRecorded` |
  | R4 | The new build was always 0755, widening a 0750 or 0700 install | The installed file's permissions are kept, owner-executable at least. `TestInstallKeepsPermissions` |
  | R5 | `-format json` and `-format=json`, which the flag package accepts, still got the notice | Recognized. `TestNoticeEligibility` |
  | R6 | `minKeysWidth` sat between `bottomLine` and its doc comment | Moved |
  | R7 | In ASCII mode the width was measured before glyphs were replaced | Replaced before measuring |
  | R8 | The stale-file sweep was duplicated in `cache.go` and `install.go` | One `removeOlder(dir, pattern)` |
  | R9 | `helpRequest` in `eligible` is unreachable from `RunWithDependencies` | Kept with a comment: `eligible` is the whole of FR-016 on its own, and its table test needs it |

  After the fixes: `gofmt`, `go vet`, `staticcheck` (darwin, linux), `GOOS=windows go build`, and `go test -race ./...` without network (except `TestWatchBlockedClient`, see T036) pass; the notice tests passed 10 runs in a row under `-race`.
- **CI fixes after the stack was opened (2026-12-07),** committed on `feature/019-phase5-notice` and merged up through phases 6, 7, 8 and the review fixes, without rewriting history:
  1. `TestNoticeFlow/server_never_answers` failed its cleanup on macOS CI: the lookup, which outlives the command by design, wrote the cache while the test's temporary directory was being removed. The test now waits for the attempt to be recorded (the fix first made in Phase 8, moved to Phase 5).
  2. `TestNoticePTY` failed on Linux CI only. The test's environment lookup returned HOME for every variable, so on Linux it resolved `XDG_STATE_HOME` to HOME and wrote the cache to `$HOME/ai-dev`, while the binary, whose environment holds HOME only, reads `$HOME/.local/state/ai-dev`; macOS uses HOME alone. The lookup now returns HOME only. Two earlier attempts, on the assumption that Linux dropped the PTY's last line (no session leader, the slave kept open while reading), did not fix it; the diagnostic added with the second one (the cache and the binary's version in the failure message) showed the wrong directory. The test keeps the slave open while reading and the diagnostic, which are harmless.
  3. After these, CI passes on all nine PRs (#109–#117): `gates` on macOS and Ubuntu, `git-minimum`, `static-analysis`.
- **T038 (2026-12-07), owner's manual check:** the owner reported that the manual check passed ("hice la comprobación manual, todo funciona bien"). This is a declared, unauthenticated assertion. Steps 1–3 of `quickstart.md` need a published release newer than the installed one; the report does not say against which release they were run.
- **Merge of the stack (2026-12-07):** #109–#116 merged into `dev` in order. #117's Ubuntu CI then failed once in `TestInstallDownloadTimeout`: a download cut by its time limit ended without an error, with a short file, and the update stopped at `checksum_mismatch` instead of `download_failed` (still nothing changed). `Source.download` now fails when its context has ended or when it received fewer bytes than `Content-Length` announced, and the test also covers a server that stalls mid-body. It passed 50 runs in a row under `-race`.
- **Release of v0.7.0 (2026-12-07):** the Ubuntu CI of the push of #118 to `dev` failed once in `TestSourceLimits`: `Source.fetch` from a stalled server ended without an error when its time limit cut the response, the same cause as above. `fetch` and `download` now share the check (`complete`): a body whose context has ended, or shorter than `Content-Length`, is a failure. The source, latest-release and install tests passed 30 runs in a row under `-race`.
