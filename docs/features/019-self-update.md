# 019 · Self-Update and New-Version Notice

**English** · [Español](019-self-update.es.md)

Feature 019 lets ai-dev replace itself with the latest release, verified as [`scripts/install.sh`](../../scripts/install.sh) verifies it, and tells you when a newer release exists while you work. It is the first time the ai-dev binary itself uses the network, and only to read the project's public releases on GitHub.

## Update

```sh
ai-dev update --check     # only report: installed and latest version
ai-dev update             # install the latest release (or: ai-dev --update)
ai-dev update --format json
```

- **Steps, in the install script's order:** find the latest `vX.Y.Z` release, download this platform's archive and `SHA256SUMS`, verify the checksum, verify the signed provenance attestation when the GitHub CLI (`gh`) is installed (without `gh`, it says that only the checksum was verified), extract only the `ai-dev` file, check that it reports the release's version, and rename it over the installed file.
- **Which file:** the one the running ai-dev was started from. If that is a symbolic link, the file it points to is replaced and the link is kept.
- **Nothing half done:** any failure, or Ctrl-C, `kill` or closing the terminal, leaves the installed ai-dev exactly as it was, with no staged or downloaded file left behind.
- **Refusals, before any download:** a development build (`v0.6.1-dev+…`) or a plain `go build` (`unknown`) is not a release; a platform without release archives; a directory you cannot write. ai-dev never asks for or uses `sudo`: reinstall with `sh install.sh --prefix <a directory you can write>`, or on Windows `install.ps1 -Prefix` ([020](020-windows-native.md)).
- **Never older:** if the installed build is the latest release, or newer, nothing is downloaded.
- **Exit codes:** 0 updated, up to date or update available (`--check`); 1 refused or failed, with a reason code; 2 usage.

## New-version notice

After a command run in a terminal, when a newer release is known, one line on standard error:

```text
ai-dev: v0.7.0 is available (this is v0.6.0); run: ai-dev update
```

- **At most once a day,** ai-dev looks up the latest release, alongside the command. The command's output and exit code never depend on it, and it ends at most one second later, only on that day's lookup. A failed lookup is silent and waits another day.
- **Never in:** JSON output, a pipe or a redirection, `version`, `help`, `completion` or `update`, a CI run (`CI` set), or a development build.
- **In the cockpit,** the bottom line says `update v0.7.0 available: ai-dev update`. Commands launched from the cockpit show no notice.
- **Turn it off** with `AI_DEV_NO_UPDATE_CHECK=1` (any non-empty value), for example in your shell's startup file.
- **Cache:** the time of the last lookup and the latest release seen, in `~/Library/Application Support/ai-dev/state/update-check.json` on macOS, or `$XDG_STATE_HOME/ai-dev/update-check.json` (`~/.local/state/ai-dev/update-check.json`) on Linux, or `%LOCALAPPDATA%\ai-dev\state\update-check.json` on Windows. You can delete it at any time.

## What goes over the network

Only HTTPS requests for the public releases of `germanmunozs/ai-dev`: where `/releases/latest` redirects, the archive for your platform and `SHA256SUMS`. Redirects are followed only to GitHub's release hosts. The requests carry `User-Agent: ai-dev` and nothing else about you, your machine or your project: no credential, cookie, path or version. ai-dev sends no telemetry. The release source is built into ai-dev; no variable or option changes it. `gh attestation verify`, when installed, uses the network with your own GitHub CLI configuration.

## Going back to a previous version

`ai-dev update` never installs an older version. To go back, use the install script, which this feature leaves unchanged:

```sh
sh install.sh --version v0.6.0
```

The specification, plan, contract and tasks are in [`specs/019-self-update/`](../../specs/019-self-update/).
