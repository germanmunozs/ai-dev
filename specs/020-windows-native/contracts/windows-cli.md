# Contract: Windows-Facing Interfaces

**Feature**: `020` | **Spec**: [../spec.md](../spec.md) | **Data model**: [../data-model.md](../data-model.md)

Every command, option, output and exit code of 001–019 is unchanged on Windows (F020-FR-002) except as listed here. Exit codes keep the uniform convention: 0 positive result, 1 refusal or failure, 2 usage.

## `ai-dev agent run` — batch launchers (F020-FR-008, Amendment A2)

New reason code, on Windows only:

```text
ai-dev: outcome=execution_failed agent=<id> reason="unsafe_launcher: <path> is a batch file ai-dev does not recognize; ai-dev never passes an instruction through cmd.exe; install the agent's native executable"
```

- Exit 1; nothing is started. The reason text starts with the code `unsafe_launcher`, as the existing `reason="…"` texts of `agent run` start with their cause.
- JSON: the existing `agent run` JSON with that reason text.
- `ai-dev doctor`, `ai-dev agents` and `ai-dev setup` show the agent as `unavailable`, with the note `unsafe_launcher` that says it is installed but refused (`agents`: a fourth column; `setup`: ` note=unsafe_launcher` and JSON `"note"`; `doctor`: when no agent is available, the coding-agent explanation names the refused ones (review R3)); the agent is offered for no role. Nothing changes for an agent without a note (review Q6).

## `ai-dev workflow guide` — `--shell` (F020-FR-012, Amendment A3)

```text
Usage: ai-dev workflow guide [--format text|json] [--shell posix|powershell] <feature>
```

| Option | Values | Default |
|---|---|---|
| `--shell` | `posix`, `powershell` | `powershell` on Windows, `posix` elsewhere |

- An unknown value is a usage error (exit 2).
- PowerShell templates contain only `& 'ai-dev' '<literal>' …` lines and comments; no variables, subexpressions, pipelines or here-strings.
- JSON: with `--shell posix` (the default on macOS and Linux) the report is byte-identical to today's `ai-dev.workflow-guide/v1` (F020-FR-023). With `--shell powershell` the report is `ai-dev.workflow-guide/v2`: the v1 fields plus `"shell": "powershell"`, so a consumer of v1 never receives PowerShell templates unknowingly; a template withheld because the feature identifier cannot be passed literally has `"command": ""` and `"withheld": true` (review R9). In text, its command line is the comment `# not shown: the feature identifier holds a character PowerShell cannot pass literally`.
- The help and completions of every shell list `--shell` and its values (F010).

## `ai-dev completion powershell` (F020-FR-013, Amendment A4)

```text
Usage: ai-dev completion bash|zsh|powershell
```

- Prints a script for `Invoke-Expression` or the person's profile; ai-dev changes no profile.
- Completes commands, options and option values from the same catalog as bash and zsh.

## Reason codes on Windows

| Code | When | Existing? |
|---|---|---|
| `platform_unsupported` | Windows on an unsupported architecture; Git Management until v0.9.0 (F020-FR-020) | yes, message changed for Git Management |
| `filesystem_unsupported` | the project or state directory is not local NTFS on a fixed disk | yes, new triggers |
| `unsafe_launcher` | `agent run` through a batch file that is not a recognized `cmd-shim` template; stack generators and advisor tools through a batch file with an argument outside the inert set (data-model "Batch Launcher") | new |
| `not_local_socket`, `not_owned` | `ai-dev open`: `$NVIM` is not a local named pipe, or is not the person's | yes, new triggers |

Git Management on Windows in v0.8.0 keeps its existing `platform_unsupported` refusal, text and JSON; only the detail changes, to: `Git Management on native Windows arrives in ai-dev v0.9.0; until then use ai-dev inside WSL2`.

## `scripts/install.ps1` (F020-FR-018)

```text
powershell -ExecutionPolicy Bypass -File install.ps1 [-Version vX.Y.Z] [-Prefix <directory>] [-Uninstall]
```

| Parameter | Default | Rule |
|---|---|---|
| `-Version` | the latest release | `vX.Y.Z` only; pre-releases refused |
| `-Prefix` | `%LOCALAPPDATA%\Programs\ai-dev` | created if missing; never requires administrator rights |
| `-Uninstall` | — | removes `ai-dev.exe` from the prefix only if it reports itself as ai-dev |

Output, in order: platform, version, download, `checksum verified`, `attestation verified` or `attestation not verified: gh is not installed; only the checksum was verified`, `installed <path> (<version>)`, and, when the prefix is not on the `PATH`, the line to add. Exit 0 on success, 1 on any failure, 2 on usage. Nothing outside the prefix changes.

## Release assets (F020-FR-017, Amendment A6)

```text
ai-dev_vX.Y.Z_darwin_amd64.tar.gz
ai-dev_vX.Y.Z_darwin_arm64.tar.gz
ai-dev_vX.Y.Z_linux_amd64.tar.gz
ai-dev_vX.Y.Z_linux_arm64.tar.gz
ai-dev_vX.Y.Z_windows_amd64.zip     # new
ai-dev_vX.Y.Z_windows_arm64.zip     # new
SHA256SUMS
```

`ai-dev update` on Windows selects `windows_<arch>.zip`; its text and JSON output are 019's.
