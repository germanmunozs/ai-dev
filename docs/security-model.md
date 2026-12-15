# Security model

**English** · [Español](security-model.es.md)

```mermaid
flowchart TB
    subgraph signals["Automatic signals: they do NOT grant authority"]
        s1["agent_succeeded"]
        s2["existing artifact"]
        s3["SDD recommendation"]
        s4["transition_valid"]
        s5["strategy / reconcile report"]
        s6["workflow guide (007)"]
    end
    subgraph authority["Explicit human authority"]
        h1["workflow approve/abandon<br/>--approver"]
        h2["confirmed plan digest<br/>+ issued authorization"]
    end
    h1 --> ws[("Workflow State")]
    h2 --> permit["MutationPermit<br/>(safety.go only)"] --> repo[("Git repository")]
    signals -. "✗" .-> ws
    signals -. "✗" .-> repo
```

- **Human authority:** no automatic signal approves, transitions or mutates.
- **No shell or network:** Git is invoked with exact argv, without `sh -c`. It carries `protocol.allow=never`, `credential.helper=`, `core.sshCommand=false`, `GIT_TERMINAL_PROMPT=0` and `GIT_CONFIG_NOSYSTEM=1`.
- **No secrets in the output:** credentials from the user's configuration never appear in the output or the durable records. The initial commit's files are scanned for secrets before the first object is created.
- **Reports that are safe to paste:** the supplied values in the 004–007 text reports (identifier, approver, reason, target) go in double quotes, with `$`, backquotes and `!` escaped (004 FR-028, amendment 5). Pasting a report line into a shell runs or expands nothing it contains.
- **Literal paths:** non-literal paths and symbolic links are refused. Each component is opened with `O_NOFOLLOW` and its identity is checked again after the read.
- **Fail closed:** unsupported platforms or filesystems (tmpfs, remote, read-only) return a typed refusal and never an assumed partial success.
- **Watching informs (015):** `ai-dev watch` cannot write state, which a structural test enforces, and none of its events carries a Human Gate outcome. A recorded decision is shown as recorded, and only for the change it caused.
- **Advice informs (016):** `ai-dev advise` reads only, which a structural test enforces, and grants no Workflow or Human Gate authority. Only `advise apply` writes, and only the files of a plan whose digest you confirmed, made for this directory, that the built-in rules plan again for the project as it is. What it creates runs with your permissions.
- **Network, only for releases (019):** the ai-dev process reaches the network only through `internal/update`, which a structural test enforces, and only over HTTPS to GitHub's release hosts for `germanmunozs/ai-dev`, a source built into ai-dev that no variable or option changes. Requests carry no credential, cookie, path, environment value or version, and ai-dev sends no telemetry. Responses are untrusted: size- and time-limited, and only a valid `vX.Y.Z` reaches the terminal. `ai-dev update` replaces the installed file only after the checksum, the attestation (when `gh` is installed) and the new binary's version are verified, by an atomic rename, never with `sudo`. Programs ai-dev runs (agents, generators, `gh`) use the network on their own account, as before. `AI_DEV_NO_UPDATE_CHECK=1` turns off the daily lookup.
- **Creating informs nothing else (017):** `ai-dev new` writes only the new project, after its digest is typed, and only its plan file before that. The generators run with your permissions and environment, as agents do; their output is checked before it reaches the target, but what a generator does outside its staging folder cannot be prevented. `internal/stack` reads only and starts nothing, which structural tests enforce.
- **Native Windows (020):**
  - *No `cmd.exe` parsing:* Windows runs a `.cmd` or `.bat` file through `cmd.exe`, whose parsing no quoting makes safe for arbitrary text. ai-dev never starts an agent's batch launcher: npm's launcher, recognized exactly, is bypassed by starting `node` with the agent's script, and any other is refused with `unsafe_launcher`. Generators and advisor tools may run a batch file only with arguments from ai-dev's catalog made of characters `cmd.exe` gives no meaning to.
  - *Owner-only state:* `%LOCALAPPDATA%\ai-dev\state` and its subdirectories are created with a protected access control list that grants access only to you, SYSTEM and Administrators, and an existing one that grants anyone else access is refused.
  - *Reparse points:* junctions and every other reparse point are refused wherever a symbolic link is, and names Windows reserves or alters are refused where ai-dev creates or accepts a name.
  - *Volumes:* operations that keep state are accepted only on local NTFS volumes of fixed disks; network, removable, FAT, exFAT, ReFS and Dev Drive volumes are refused with `filesystem_unsupported`.
  - *Neovim's named pipe:* `ai-dev open` accepts only a local `\\.\pipe\…` path whose owner and serving process are yours, opened at identification level so the server cannot act as you.
  - *Process trees:* agents and generators start suspended inside a Job Object they cannot break away from, so what they start directly stays inside it; cancellation sends Ctrl-Break, then ends the whole job after the grace period, and a generator's job also ends when the generator ends. What a process has started outside the job (for example through Task Scheduler, WMI or a COM server) is not covered.
  - *Release files:* the Windows archives are in `SHA256SUMS` and the signed provenance attestation, like the others; the binary is not Authenticode-signed.
