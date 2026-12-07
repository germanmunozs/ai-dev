# Contract: `ai-dev update` and the new-version notice

## Usage

```text
Usage: ai-dev update [--check] [--format text|json]
```

- `ai-dev --update [options]` is the same command (route alias, like `--version`).
- Top-level usage line: `Usage: ai-dev <doctor|agents|agent|workflow|init|git|setup|tui|open|watch|advise|new|update|version|help|completion> [options]`.
- Per-command help: description "Update ai-dev to the latest release", options `--check` ("Only report whether a newer release exists") and `--format`, "Changes: the installed ai-dev file only", exit codes 0/1/2 as below.
- Completion: `update` after `ai-dev`; `--check`, `--format`, `--help` after `ai-dev update`; `text json` after `--format`.

## Text output

`ai-dev update`, update applied (with `gh`):

```text
Installed: v0.6.0. Latest release: v0.7.0.
Downloading ai-dev v0.7.0 for darwin/arm64...
Checksum verified.
Provenance attestation verified.
Updated /Users/me/.local/bin/ai-dev to v0.7.0.
```

Without `gh`, the fourth line is:

```text
Note: the GitHub CLI (gh) is not installed, so only the checksum was verified, not the signed provenance.
```

Up to date:

```text
ai-dev v0.7.0 is the latest release; nothing to update.
```

`ai-dev update --check`, newer release:

```text
Installed: v0.6.0. Latest release: v0.7.0. Run "ai-dev update" to install it.
```

Refusal or failure (standard error, exit 1):

```text
ai-dev: update: refused: not_writable: cannot write /usr/local/bin; reinstall with scripts/install.sh --prefix <a directory you can write>
ai-dev: update: failed: checksum_mismatch: ai-dev_v0.7.0_linux_amd64.tar.gz does not match SHA256SUMS; nothing was changed
ai-dev: update: refused: not_a_release: v0.6.1-dev+abc123 is a development build; install a release with scripts/install.sh
ai-dev: update: refused: platform_unsupported: windows/amd64 is not supported; on Windows use ai-dev inside WSL2
```

Progress lines go to standard output; refusals and failures to standard error, one line each.

## JSON output

One object on standard output, nothing on standard error except an internal error (exit 2):

```json
{"schema_version":"ai-dev.update/v1","installed":"v0.6.0","latest":"v0.7.0","update_available":true,"outcome":"updated","verification":{"checksum":"verified","attestation":"skipped_no_gh"},"path":"/Users/me/.local/bin/ai-dev"}
{"schema_version":"ai-dev.update/v1","installed":"v0.6.0","latest":"v0.7.0","update_available":true,"outcome":"failed","reason":"checksum_mismatch","detail":"ai-dev_v0.7.0_linux_amd64.tar.gz does not match SHA256SUMS; nothing was changed"}
```

Fields and outcomes: [data-model.md](../data-model.md#update-report-ai-devupdatev1). Reason codes: research R-12.

## Exit codes

| Code | Outcomes |
|---|---|
| 0 | `up_to_date`, `update_available` (`--check`), `updated` |
| 1 | `refused`, `failed` |
| 2 | usage, internal error |

## Notice

```text
ai-dev: v0.7.0 is available (this is v0.6.0); run: ai-dev update
```

- One line on standard error, after the command's own output, only under the eligibility of [data-model.md](../data-model.md#notice-eligibility-computed-per-invocation) and only when the command exited 0 or 1.
- Turned off by `AI_DEV_NO_UPDATE_CHECK=1` (any non-empty value) and by a non-empty `CI`.

## Cockpit bottom line

```text
Tab panel · 0-6 jump · j/k move · Enter open · ? help · q quit   ai-dev v0.6.0 · update v0.7.0 available: ai-dev update
```

With `ASCII` true, `·` becomes `-` as elsewhere. When the line is too narrow, the key hints are shortened first, then `: ai-dev update`, and the version with `update v0.7.0 available` is kept.

## Network requests (complete list)

| Request | When | Redirects |
|---|---|---|
| `GET https://github.com/germanmunozs/ai-dev/releases/latest` | notice lookup (≤ once/24 h), `update`, `update --check` | none followed; `Location` read |
| `GET https://github.com/germanmunozs/ai-dev/releases/download/<tag>/ai-dev_<tag>_<os>_<arch>.tar.gz` | `update` | to the allowed hosts only |
| `GET https://github.com/germanmunozs/ai-dev/releases/download/<tag>/SHA256SUMS` | `update` | to the allowed hosts only |

Plus whatever `gh attestation verify` does with the person's own GitHub CLI, when installed.
