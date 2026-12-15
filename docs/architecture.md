# Architecture

**English** · [Español](architecture.es.md)

## System context

```mermaid
flowchart LR
    human(["👤 Human operator"])
    auto(["🤖 Automation / CI"])

    subgraph aidev["ai-dev (CLI)"]
        cli["cmd/ai-dev"]
    end

    git[("Git")]
    agents["Coding agents of the catalog<br/>(claude, codex, gemini, …)"]
    specify["Spec Kit<br/>(specify)"]
    repo[("Project repository<br/>specs/, .specify/, .git/")]
    state[("Durable state<br/>~/Library/… or ~/.local/state/…")]

    human -- "commands, decisions,<br/>digest confirmation" --> cli
    auto -- "--format json" --> cli
    cli -- "controlled process<br/>(exact argv, sanitized environment)" --> git
    cli -- "agent run" --> agents
    cli -- "doctor: version" --> specify
    cli -- "reads, workflow-state.json,<br/>.ai-dev/config.json" --> repo
    cli -- "authorizations, audit,<br/>locks" --> state
```

## Layers and package dependencies

The architecture is hexagonal: domain packages know nothing about concrete processes, terminals or filesystems. Adapters implement ports defined by the domain, and `internal/app` is the *composition root*.

```mermaid
flowchart TB
    main["cmd/ai-dev<br/>main.go"]

    subgraph app_layer["Composition and CLI"]
        app["internal/app<br/>routing, flags, wizard, composition"]
        report["internal/report<br/>text / JSON rendering"]
    end

    subgraph domain["Domain (no process I/O)"]
        doctor["doctor"]
        checks["checks"]
        agentpkg["agent"]
        role["role"]
        selection["selection"]
        projectconfig["projectconfig<br/>(reads and validates agents.json)"]
        execution["execution"]
        instruction["instruction"]
        workflow["workflow"]
        sdd["sdd"]
        guide["guide"]
        gate["gate"]
        gitmanager["gitmanager<br/>(domain + safety kernel)"]
        cc["conventionalcommit"]
    end

    subgraph adapters["Adapters"]
        system["system<br/>(only general os/exec)"]
        adapterspkg["execution/adapters<br/>catalog invocations"]
        gatestore["gatestore<br/>(only Workflow State writer)"]
        configstore["configstore<br/>(only agents.json writer)"]
        gitprocess["gitprocess<br/>(only Git os/exec)"]
        gitstore["gitstore<br/>(authorization, audit, locks)"]
    end

    main --> app & configstore
    app --> report
    app --> doctor & checks & agentpkg & selection & projectconfig & execution & instruction & workflow & sdd & guide & gate & gitmanager & cc
    app --> system & adapterspkg & gatestore & gitprocess & gitstore
    checks --> doctor
    selection --> role & agentpkg & projectconfig
    projectconfig --> role & agentpkg
    configstore --> projectconfig
    sdd --> workflow & role
    guide --> sdd & selection
    gate --> workflow
    gitmanager --> cc
    adapterspkg --> execution
    gatestore --> gate & workflow
    gitprocess -. "implements ports" .-> gitmanager
    gitstore -. "implements ports" .-> gitmanager
```

Structural tests in the repository enforce these boundaries:
- `gitmanager` imports only the standard library and `conventionalcommit`.
- `os/exec` is forbidden outside `gitprocess` (for Git) and `system`.
- Git Management does not import `workflow`, `gate`, `gatestore`, `role`, `selection`, `agent` or `execution`: it cannot grant Workflow or Human Gate authority.
- No production file other than `safety.go` can construct a `MutationPermit`.
- Only `configstore` can write `.ai-dev/agents.json`, only `cmd/ai-dev/main.go` imports it, and `configstore` cannot name 008's `config.json`.
- `guide` imports only `sdd`, `selection`, `agent`, `role`, `workflow` and three standard-library packages. It cannot build its own agent registry, evaluate transitions, start processes or read the environment.
- Only `update` imports `net/http`, `net/url` or `crypto/tls`; `net` is allowed elsewhere only for Neovim's Unix socket in `editor` (019).

## Repository layout

```text
cmd/ai-dev/              entry point and end-to-end subprocess tests
internal/
  app/                   composition, command routing, interactive wizard
  report/                text/JSON rendering of every report
  doctor/ checks/        001 — readiness model and the eight checks
  agent/ execution/      002 — agent catalog and execution model
    execution/adapters/        verified invocation of each catalog agent
  instruction/           002 — instruction source (argument or stdin)
  role/ selection/       003 — roles and role → agent policy (built-in or project, 011)
  projectconfig/         011 — strict reading and validation of .ai-dev/agents.json
  configstore/           011 — atomic writing of .ai-dev/agents.json
  cockpit/               012 — cockpit presentation (Bubble Tea), no authority or domain
  editor/                014 — path validation, $NVIM check and msgpack-RPC client of ai-dev open
  watch/                 015 — event loop, comparison and queue of ai-dev watch; writes nothing
  fswatch/               015 — kqueue (macOS), inotify (Linux) and ReadDirectoryChangesW (Windows) adapters of ai-dev watch
  advise/                016 — capability matrix, signals, inventory, rules and templates; reads only
  adviseapply/           016 — the only writer of ai-dev advise apply, inside an os.Root
  stack/                 017 — stack catalog, rules, metadata, harness templates and the plan; pure
  stackapply/            017 — the only writer of ai-dev new: staging, generators, verification, rename
  planoutput/            008, 016 — where a plan file may be written (outside the project)
  workflow/              004 — states, transition rules, record
  sdd/                   005 — next-step recommendation
  gate/ gatestore/       006 — human decisions and their atomic persistence
  gitmanager/            008 — Git domain, planning, safety kernel
  gitprocess/            008 — Git process adapter
  gitstore/              008 — durable store for authorizations and audit
  conventionalcommit/    008 — standalone Conventional Commits validator
  update/                019 — the only network client: latest release, verified install, update-check cache
  system/                external process boundary and agent launcher (Windows: batch-launcher rule, Job Objects)
  winfs/                 020 — shared Windows primitives: owner-only directories, volume checks, name and reparse-point rules, locks, replacement
scripts/install.sh       installation from a GitHub release (no Go or Git)
scripts/install-dev.sh   development installation for manual testing
scripts/install.ps1      020 — installation on Windows from a GitHub release (PowerShell 5.1 and 7)
scripts/release-archives.sh  020 — the reproducible release archives, for release.yml and CI
nvim/                    014 — Neovim plugin (lua/ai-dev/) and its headless tests
docs/                    this documentation: commands, architecture, one file per feature, security, development
specs/NNN-*/             spec, plan, contracts, data model, tasks per feature
.specify/                Spec Kit configuration and the project constitution
```

**Windows (020).** Windows code lives in `*_windows.go` files beside the POSIX ones, in the package that needs it, behind the same functions; the primitives several packages share are in `internal/winfs`, which is empty elsewhere and imports, besides the standard library, only `golang.org/x/sys/windows`. Boundary tests limit which packages import it and, in the gate store, which of its functions each file calls. `editor` reaches Neovim on Windows through a named pipe opened as a file, not through `net`.

## Persistence

| Data | Location | Written by |
|---|---|---|
| Workflow State + Gate evidence | `specs/<feature-id>/workflow-state.json` | `gatestore` (atomic, with flock; on Windows, LockFileEx on a file under `%LOCALAPPDATA%\ai-dev\state\locks`) |
| Project configuration | `<project>/.ai-dev/config.json` | `gitmanager` (no overwrite) |
| Project agents and roles (011) | `<project>/.ai-dev/agents.json` | `configstore` (atomic replacement) |
| Git authorizations, audit and locks | macOS: `~/Library/Application Support/ai-dev/state/git`<br/>Linux: `$XDG_STATE_HOME/ai-dev/git` or `~/.local/state/ai-dev/git` | `gitstore` |
| Update-check cache (019) | macOS: `~/Library/Application Support/ai-dev/state/update-check.json`<br/>Linux: `$XDG_STATE_HOME/ai-dev/update-check.json` or `~/.local/state/ai-dev/update-check.json`<br/>Windows: `%LOCALAPPDATA%\ai-dev\state\update-check.json` | `update` (atomic replacement) |

```text
<state-root>/
├── attempts/<apply-id>/events/   ordered audit trail of each attempt
├── environment/                  nonexistent HOME and XDG for the sanitized Git environment
├── locks/by-device-inode/<key>/  apply lock by the project's physical identity
├── prepared/<random>/            private storage for the prepared index
└── projects/<project-digest>/
    ├── authorizations/<uuid>.json
    └── attempts/
```
