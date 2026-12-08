# Research: Self-Update and New-Version Notice

Every decision below was checked against the code at `a90bc45` (`internal/app/app.go`, `internal/app/cockpit.go`, `internal/system`, `internal/version`, `internal/gitmanager/statepaths.go`, `cmd/ai-dev/main.go`), `scripts/install.sh` and `.github/workflows/release.yml`.

## R-01 Standard library only

- **Decision:** Use `net/http` and `crypto/tls` for HTTPS, `crypto/sha256`, `archive/tar` and `compress/gzip` for the archive, `encoding/json` for the reports and the cache. No new module.
- **Rationale:** Everything the install script does with `curl`, `tar` and `sha256sum` exists in the standard library. Constitution III and the user's choice ("sin dependencias nuevas") are satisfied with `go.mod` unchanged.
- **Alternatives considered:** `sigstore-go` to verify the attestation without `gh`: rejected by the owner (Clarifications). Shelling out to `curl` and `tar`: adds two runtime requirements the binary does not have today and makes failures harder to classify.

## R-02 Finding the latest release

- **Decision:** `GET https://github.com/germanmunozs/ai-dev/releases/latest` without following the redirect; the `Location` header must be `https://github.com/germanmunozs/ai-dev/releases/tag/<tag>` and `<tag>` must match `^v[0-9]+\.[0-9]+\.[0-9]+$` with each number at most 9 digits. Anything else is `release_unknown`.
- **Rationale:** It is how `install.sh` finds the latest release (`latest_version`), without the rate-limited API (60 unauthenticated requests per hour per IP) and without credentials (F019-FR-002). GitHub's `/releases/latest` already excludes drafts and pre-releases. The response body is not read.
- **Alternatives considered:** `api.github.com/repos/…/releases/latest`: JSON is easier to parse but the rate limit is shared by every process on the machine's IP, and a cached failure would hide the notice for a day. Rejected.

## R-03 Fixed source, injectable only in code

- **Decision:** A `update.Source` value holds the repository URL, the allowed hosts and the HTTP client. `cmd/ai-dev/main.go` passes `update.DefaultSource()`; tests pass a source pointing at an `httptest.NewTLSServer` with its client. No environment variable, flag or file changes it.
- **Rationale:** F019-FR-002 and the review note: an environment override would let anyone who can set a variable install a binary that matches only its own `SHA256SUMS` (when `gh` is absent). Injection through `Dependencies` is how every other boundary of the CLI is tested.
- **Alternatives considered:** Reusing `AI_DEV_RELEASES_URL` from `install.sh`: rejected for the reason above. The script keeps it; it is a script the person reads and runs, not a binary replacing itself.

## R-04 Network boundary

- **Decision:** One `http.Client` built by the `update` package: TLS only (an `http://` URL is refused before the request); `CheckRedirect` allows at most 5 redirects and only to `https` URLs whose host is exactly `github.com`, `objects.githubusercontent.com` or `release-assets.githubusercontent.com`; the latest-release request uses no redirect at all. Requests carry only `User-Agent: ai-dev` (no version, no OS) and `Accept`; no cookie jar. The transport keeps `ProxyFromEnvironment`, so `HTTPS_PROXY` works; a proxy sees only the TLS tunnel to GitHub.
- **Limits:** response bodies are read through `io.LimitReader`: `SHA256SUMS` 64 KiB, the archive 128 MiB (today's archives are about 5 MiB). Time limits: the notice lookup 5 s overall; the latest-release lookup of `update` and `update --check` 15 s; each `update` download 5 min (`SHA256SUMS` 15 s); every request also ends with the command's context (Ctrl-C).
- **Rationale:** F019-FR-018, FR-019 and SC-005. On 2026-12-07, `curl -sIL` on the v0.6.0 `SHA256SUMS` redirected from `github.com` to `release-assets.githubusercontent.com`, and `/releases/latest` answered `Location: https://github.com/germanmunozs/ai-dev/releases/tag/v0.6.0`; `objects.githubusercontent.com` is GitHub's previous asset host. If GitHub moves assets to another host, the update fails closed with `download_failed` and a reason naming the refused host; the list is a one-line change.
- **Alternatives considered:** Allowing any `*.githubusercontent.com` host: wider than needed (it includes user content). Rejected.

## R-05 Verification and staging

- **Decision:** In order, all before touching the installed file:
  1. download `ai-dev_<tag>_<os>_<arch>.tar.gz` and `SHA256SUMS` into a private temporary directory (`os.MkdirTemp`, mode 0700);
  2. find the archive's entry in `SHA256SUMS` (`<hex>  <name>` or `<hex> *<name>`, as `install.sh`), compare with SHA-256 of the file; missing entry → `checksum_missing`, mismatch → `checksum_mismatch`;
  3. if `gh` is on `PATH` (`Executor.LookPath`), run `gh attestation verify <archive> --repo germanmunozs/ai-dev`; non-zero → `attestation_failed`; absent → `attestation: skipped_no_gh` and the warning line;
  4. read the archive with `archive/tar`: exactly one entry named `ai-dev` of type regular file is extracted (others ignored), size ≤ 128 MiB; absent or not regular → `archive_invalid`;
  5. stage it in the installed file's directory with `os.CreateTemp(dir, ".ai-dev.update-*")`, mode 0755, `Sync`;
  6. run the staged file as `version --format json` through `Executor.Run` with a 10 s limit; its `version` field must equal the tag → otherwise `version_mismatch`;
  7. `os.Rename(staged, installed)`.
- **Cleanup:** the temporary directory and the staged file are removed by `defer` on every return; `RunUpdate` installs its own `signal.NotifyContext` for SIGINT, SIGTERM and SIGHUP, so an interrupt cancels the context and the defers run. Before staging, stale `.ai-dev.update-*` files in the directory (left by a SIGKILL) are removed.
- **Rationale:** F019-FR-004 to FR-007 and SC-002, in `install.sh`'s order. Staging in the same directory makes the rename atomic (same filesystem); running the staged binary only after checksum and attestation is what the script does.
- **Alternatives considered:** Replacing by copy over the running file: not atomic, and on Linux writing over a running executable fails with `ETXTBSY`. Rejected.

## R-06 Which file is replaced, and refusals

- **Decision:** `os.Executable()` then `filepath.EvalSymlinks`; the result must be a regular file. Writability is tested by creating the staged file: failure → `not_writable` with the directory, and the hint `sh install.sh --prefix <dir you can write>`. Refusals before any network contact: `not_a_release` (version from `version.Read()` not exactly `vX.Y.Z`), `platform_unsupported` (GOOS not darwin/linux or GOARCH not amd64/arm64, as `install.sh` and `release.yml`).
- **Rationale:** F019-FR-009, FR-010 and the edge cases on symbolic links and system directories. `version.Read()` covers both the link-time version of releases and the module version of `go install …@vX.Y.Z` builds, which are releases too.
- **Alternatives considered:** Checking `access(2)` with `W_OK`: racy and wrong under some ACLs; creating the staged file is the real test. Using `sudo`: forbidden by FR-009.

## R-07 Version comparison

- **Decision:** Parse `vX.Y.Z` into three integers; newer means lexicographically greater on (X, Y, Z). Equal or older → `up_to_date` (F019-FR-008).
- **Rationale:** Releases are exactly `vX.Y.Z` (`release.yml` refuses other tags); pre-releases never reach `/releases/latest`.

## R-08 The notice: when, where, how long

- **Decision:** `RunWithDependencies` decides eligibility (F019-FR-016) before routing, from the arguments and the dependencies: the first argument is not `version`, `help`, `completion`, `update`, `tui` or one of their aliases, no help request, no `--format json` or `--format=json` anywhere in the arguments, `Stdout` and `Stderr` are terminals (`writerIsTerminal`), `AI_DEV_NO_UPDATE_CHECK` and `CI` unset or empty (`LookupEnv` from `Dependencies`), the build is a release, the platform is supported and `Dependencies.Update` is set. If eligible and the cache says a lookup is due, a goroutine starts the lookup with a 5 s limit. After the route returns, and only if its exit code is 0 or 1, the function waits for that goroutine at most 1 s, then writes the notice from the fresh result or the cache.
- **Notice text (ASCII, one line, on stderr):** `ai-dev: v0.7.0 is available (this is v0.6.0); run: ai-dev update`. Versions are re-validated as `vX.Y.Z` before printing.
- **Rationale:** The 1 s wait happens only when the lookup is still running when the command ends, which is only on a refresh run, at most once a day (F019-FR-014, SC-003); a long command (`agent run`, `watch`, the wizards) has finished its lookup long before. No notice after usage errors (exit 2), where the person needs the usage line, not news. The attempt is recorded in the cache when the lookup starts, keeping the release seen before, so a lookup still running when the process ends still counts as the day's attempt (review R1); a Ctrl-C during the lookup of `update` or `update --check` is not recorded (review R3). The lookup starts before the route, so a mistyped command (exit 2) may use the day's lookup without showing a notice; it is harmless, since the next eligible command shows the notice from the cache.
- **Alternatives considered:** A detached background process to refresh the cache: no delay at all, but it outlives the command, needs its own lifecycle and is surprising in `ps`. Rejected (Constitution III). Showing the notice before the command's output: it would mix with interactive wizards and agent sessions. Rejected.

## R-09 The cache

- **Decision:** File `update-check.json` in the parent of Git Management's state root (`gitmanager.ResolveStateRoot`): on macOS `~/Library/Application Support/ai-dev/state/update-check.json`, on Linux `$XDG_STATE_HOME/ai-dev/update-check.json` or `~/.local/state/ai-dev/update-check.json`. Content: `{"schema_version":"ai-dev.update-check/v1","checked_at":"<RFC 3339 UTC>","latest":"vX.Y.Z"}` (`latest` omitted when the attempt failed and nothing was known before; a failed attempt keeps the previous `latest`). Directory created 0700, file written 0600 through a temporary file and rename. Read at most 4 KiB; any error, unknown schema, invalid version, or `checked_at` more than 1 hour in the future → treated as absent (a clock moved back must not silence the lookup for ever).
- **Rationale:** F019-FR-013 and the edge case on corrupt caches; the same per-person directory ai-dev already owns, outside any project. Concurrent writers are safe: each rename replaces the file whole, and the last one wins.
- **Alternatives considered:** `os.UserCacheDir`: on macOS `~/Library/Caches`, a second location for ai-dev's per-person data. Rejected for one location.

## R-10 The cockpit

- **Decision:** `cockpit.Config` gains `Update <-chan string`. `RunCockpit` applies the same eligibility rules (minus the format and command-name rules, and stdout/stderr are already terminals), starts the lookup when due, and sends one validated version on the channel when the cache or the lookup finds a newer release, then closes it. The model's `Init` returns a command that blocks on the channel (no polling, F012-FR-006); the message stores the version, and the bottom line appends `update v0.7.0 available: ai-dev update` after the version, shortened before the keys are. No stderr notice after the cockpit (F019-FR-017).
- **Commands launched by the cockpit** get `AI_DEV_NO_UPDATE_CHECK=1` in `system.Spec.Env`, so they neither look up again nor print a notice over the cockpit's hand-over.
- **Rationale:** The cockpit's boundary test forbids `os`, `net` and every `internal/` import; a channel of plain strings respects it, as `Config.Version` and `Config.ASCII` do (018 R-08).

## R-11 Tests without the network

- **Decision:** Unit and integration tests use `httptest.NewTLSServer` with fixtures for every case (latest redirect, assets, tampering, hostile values, redirects to other hosts, slow responses). Tests that run the built binary set `AI_DEV_NO_UPDATE_CHECK=1` in its environment through the existing helpers; GitHub Actions also sets `CI=true`. A test asserts that the default `Dependencies` used by `RunWithDependencies` in tests has no `Update` source, so nothing reaches the network (SC-006).
- **Rationale:** A test binary built at a clean release tag reports `vX.Y.Z` (Go stamps the module version from VCS), so without the opt-out a PTY test on a release checkout would contact GitHub.

## R-12 Exit codes and JSON

- **Decision:** `ai-dev update` and `update --check` write `ai-dev.update/v1`: `installed`, `latest` (when known), `update_available` (bool, when both known), `outcome` (`up_to_date`, `update_available`, `updated`, `refused`, `failed`), `verification` (`checksum`: `verified`; `attestation`: `verified` or `skipped_no_gh`; present only after `updated`), `path` (after `updated`), `reason` (code) and `detail` (sanitized text) for `refused` and `failed`. Exit 0 for `up_to_date`, `update_available`, `updated`; 1 for `refused`, `failed`; 2 for usage.
- **Reason codes:** `not_a_release`, `platform_unsupported`, `not_writable`, `release_unknown`, `network_failed`, `download_failed`, `checksum_missing`, `checksum_mismatch`, `attestation_failed`, `archive_invalid`, `version_mismatch`, `replace_failed`, `interrupted`.
- **Rationale:** The uniform exit-code convention of `docs/commands.md` and F019-FR-011.

## R-13 Version

- **Decision:** Release as v0.7.0, a minor version: the CLI gains a command and its first network use (the CHANGELOG's policy for 0.x).
