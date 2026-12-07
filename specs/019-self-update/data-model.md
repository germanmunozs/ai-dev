# Data Model: Self-Update and New-Version Notice

## Release Version

- A string matching `^v[0-9]{1,9}\.[0-9]{1,9}\.[0-9]{1,9}$`, parsed into `(major, minor, patch)`.
- Comparison: lexicographic on the three integers (R-07).
- Sources: the installed build (`version.Read().Version`), the latest-release redirect (R-02), the cache (R-09), the staged binary's `version --format json` (R-05).
- Anything else (`vX.Y.Z-dev+<commit>`, `unknown`, `(devel)`, a pseudo-version) is **not comparable**: no update, no notice (F019-FR-010).

## Source (internal, not persisted)

| Field | Value in the build | In tests |
|---|---|---|
| repository URL | `https://github.com/germanmunozs/ai-dev` | the TLS test server's URL |
| allowed hosts | `github.com`, `objects.githubusercontent.com`, `release-assets.githubusercontent.com` | the test server's host |
| HTTP client | TLS, redirect policy of R-04, no cookie jar | the test server's client, same policy |

Set only by code (`cmd/ai-dev/main.go` or a test), never by the environment (R-03).

## Update Check Cache (`update-check.json`)

| Field | Type | Rule |
|---|---|---|
| `schema_version` | string | exactly `ai-dev.update-check/v1` |
| `checked_at` | RFC 3339 UTC | time of the last lookup attempt, successful or not |
| `latest` | Release Version | omitted when no lookup ever succeeded; a failed attempt keeps the previous value |

- Location: parent of Git Management's state root (R-09). Directory 0700, file 0600, written by temporary file and rename, read at most 4 KiB.
- Invalid when: unreadable, larger than 4 KiB, not JSON, other schema, invalid `latest`, `checked_at` unparsable or more than 1 hour in the future. Invalid = absent.
- **Due** for a lookup when absent or `now - checked_at ≥ 24 h`.

## Notice Eligibility (computed per invocation)

All must hold (F019-FR-016, R-08):

1. command is not `version`, `help`, `completion`, `update`, `tui`, nor `--version`, `--help`, `-h`, `--update`, nor a help request;
2. no `--format json` / `--format=json` in the arguments;
3. standard output and standard error are terminals;
4. `AI_DEV_NO_UPDATE_CHECK` and `CI` unset or empty;
5. installed version is a Release Version;
6. platform is darwin or linux, amd64 or arm64;
7. an update source is configured.

For `tui`: rules 4–7 only (R-10).

## Update Report (`ai-dev.update/v1`)

| Field | Present | Values |
|---|---|---|
| `schema_version` | always | `ai-dev.update/v1` |
| `installed` | always | the installed version as reported, sanitized |
| `latest` | when known | Release Version |
| `update_available` | when both are comparable | bool |
| `outcome` | always | `up_to_date`, `update_available`, `updated`, `refused`, `failed` |
| `verification` | `updated` | `{"checksum":"verified","attestation":"verified"\|"skipped_no_gh"}` |
| `path` | `updated` | the replaced file (after symlink resolution) |
| `reason` | `refused`, `failed` | code of R-12 |
| `detail` | `refused`, `failed` | sanitized one-line text |

### Outcome transitions of `ai-dev update`

```text
start ─ not a release / unsupported platform ─────────────► refused (exit 1)
  │
  ├─ latest unknown (network, malformed) ─────────────────► failed (exit 1)
  ├─ latest ≤ installed ──────────────────────────────────► up_to_date (exit 0)
  │   (--check and latest > installed ────────────────────► update_available (exit 0))
  ▼
download ─ fail ──────────────────────────────────────────► failed
checksum ─ missing / mismatch ────────────────────────────► failed
attestation (gh present) ─ fail ──────────────────────────► failed
extract ─ no regular ai-dev ──────────────────────────────► failed
stage ─ cannot create in dir ─────────────────────────────► refused (not_writable)
staged version ≠ tag ─────────────────────────────────────► failed
rename ─ fail ────────────────────────────────────────────► failed
  ▼
updated (exit 0)

Any interrupt before rename ───────────────────────────────► failed (interrupted), installed file unchanged
```

Every path removes the temporary directory and the staged file.

## Cockpit additions

- `Config.Update <-chan string`: at most one validated Release Version, then closed; nil when ineligible.
- `Model.update string`: empty until the message arrives; shown in the bottom line.
