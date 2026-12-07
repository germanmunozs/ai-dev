# Quickstart: validate self-update and the notice

## Prerequisites

- Go as declared in `go.mod`; macOS or Linux; network access to github.com for the manual checks.
- From the repository root: `go build -o /tmp/ai-dev ./cmd/ai-dev` (any output path).

## Automated gates

Run the gates of [plan.md](plan.md#quality-gates). The feature's evidence is in:

- `internal/update`: version parsing and comparison, the latest-release redirect, the redirect and host policy, size and time limits, the checksum list parser, archive extraction, staging, replacement and cleanup, the cache, against a local TLS server with tampering and hostile fixtures (SC-002, SC-005).
- `internal/app`: `update` routing, alias, help and completion; notice eligibility for every rule; the 1-second bound with a slow server; the cockpit channel (SC-003, SC-004).
- `cmd/ai-dev`: the built binary updating a copy of itself from a local release stand-in, in a temporary directory (SC-001), and a PTY test of the notice.

## Manual checks (owner)

1. **Check.** Install the previous release (`sh scripts/install.sh --version v0.6.0`), then `ai-dev update --check` and `ai-dev update --check --format json`: both name v0.6.0 and the latest release, exit 0.
2. **Update.** `ai-dev update`: the steps are listed, the attestation is verified (with `gh`), `ai-dev --version` reports the latest release. Run `ai-dev --update` again: "nothing to update".
3. **Without `gh`.** `PATH=/usr/bin:/bin ~/.local/bin/ai-dev update` from v0.6.0: the note says only the checksum was verified.
4. **Refusals.** `./scripts/install-dev.sh`, then `ai-dev update`: refused, `not_a_release`. Copy a release binary to a directory you cannot write (for example owned by root) and run it with `update`: refused, `not_writable`, no `sudo` prompt.
5. **Notice.** With v0.6.0 installed and the cache removed (`rm "<state dir>/update-check.json"`), run `ai-dev doctor` in a terminal: after the report, one line names the latest release. Run it again: no network contact (for example with the network off, it ends as fast and the notice is still shown). `ai-dev doctor --format json`, `ai-dev doctor | cat`, `AI_DEV_NO_UPDATE_CHECK=1 ai-dev doctor`, `CI=1 ai-dev doctor`: no notice.
6. **Cockpit.** `ai-dev tui` with v0.6.0: the bottom line says an update is available. Launch an action from the cockpit: no notice appears in the hand-over.
7. **Offline.** With the network off and the cache removed, `ai-dev doctor` ends at most 1 second later than with `AI_DEV_NO_UPDATE_CHECK=1`, with the same output and exit code.
8. **Interrupt.** Start `ai-dev update` from v0.6.0 and press Ctrl-C during the download: `ai-dev --version` still reports v0.6.0 and no `.ai-dev.update-*` file remains next to it.
