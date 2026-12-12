# Arquitectura

[English](architecture.md) · **Español**

## Contexto del sistema

```mermaid
flowchart LR
    human(["👤 Operador humano"])
    auto(["🤖 Automatización / CI"])

    subgraph aidev["ai-dev (CLI)"]
        cli["cmd/ai-dev"]
    end

    git[("Git")]
    agents["Agentes del catálogo<br/>(claude, codex, gemini, …)"]
    specify["Spec Kit<br/>(specify)"]
    repo[("Repositorio del proyecto<br/>specs/, .specify/, .git/")]
    state[("Estado duradero<br/>~/Library/… o ~/.local/state/…")]

    human -- "comandos, decisiones,<br/>confirmación de digest" --> cli
    auto -- "--format json" --> cli
    cli -- "proceso controlado<br/>(argv exacto, entorno saneado)" --> git
    cli -- "agent run" --> agents
    cli -- "doctor: versión" --> specify
    cli -- "lectura, workflow-state.json,<br/>.ai-dev/config.json" --> repo
    cli -- "autorizaciones, auditoría,<br/>locks" --> state
```

## Capas y dependencias entre paquetes

La arquitectura es hexagonal: los paquetes de dominio no conocen procesos, terminales ni sistemas de archivos concretos. Los adaptadores implementan puertos definidos por el dominio y `internal/app` es la *composition root*.

```mermaid
flowchart TB
    main["cmd/ai-dev<br/>main.go"]

    subgraph app_layer["Composición y CLI"]
        app["internal/app<br/>routing, flags, asistente, composición"]
        report["internal/report<br/>render texto / JSON"]
    end

    subgraph domain["Dominio (sin I/O de procesos)"]
        doctor["doctor"]
        checks["checks"]
        agentpkg["agent"]
        role["role"]
        selection["selection"]
        projectconfig["projectconfig<br/>(lectura y validación de agents.json)"]
        execution["execution"]
        instruction["instruction"]
        workflow["workflow"]
        sdd["sdd"]
        guide["guide"]
        gate["gate"]
        gitmanager["gitmanager<br/>(dominio + safety kernel)"]
        cc["conventionalcommit"]
    end

    subgraph adapters["Adaptadores"]
        system["system<br/>(único os/exec general)"]
        adapterspkg["execution/adapters<br/>invocaciones del catálogo"]
        gatestore["gatestore<br/>(única escritura de Workflow State)"]
        configstore["configstore<br/>(única escritura de agents.json)"]
        gitprocess["gitprocess<br/>(único os/exec de Git)"]
        gitstore["gitstore<br/>(autorización, auditoría, locks)"]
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
    gitprocess -. "implementa puertos" .-> gitmanager
    gitstore -. "implementa puertos" .-> gitmanager
```

Pruebas estructurales en el propio repositorio hacen cumplir estas fronteras:
- `gitmanager` solo importa la biblioteca estándar y `conventionalcommit`.
- `os/exec` está prohibido fuera de `gitprocess` (para Git) y `system`.
- Git Management no importa `workflow`, `gate`, `gatestore`, `role`, `selection`, `agent` ni `execution`: no puede conceder autoridad de Workflow ni de Human Gate.
- Ningún archivo de producción fuera de `safety.go` puede construir un `MutationPermit`.
- Solo `configstore` puede escribir `.ai-dev/agents.json`, solo `cmd/ai-dev/main.go` lo importa y `configstore` no puede nombrar el `config.json` de la 008.
- `guide` solo importa `sdd`, `selection`, `agent`, `role`, `workflow` y tres paquetes de la biblioteca estándar. No puede construir su propio registro de agentes, evaluar transiciones, lanzar procesos ni leer el entorno.
- Solo `update` importa `net/http`, `net/url` o `crypto/tls`; fuera de él, `net` solo se permite para el socket Unix de Neovim en `editor` (019).

## Estructura del repositorio

```text
cmd/ai-dev/              punto de entrada y pruebas end-to-end por subproceso
internal/
  app/                   composición, routing de comandos, asistente interactivo
  report/                renderizado texto/JSON de todos los informes
  doctor/ checks/        001 — modelo de readiness y los ocho checks
  agent/ execution/      002 — catálogo de agentes y modelo de ejecución
    execution/adapters/        invocación verificada de cada agente del catálogo
  instruction/           002 — fuente de la instrucción (argumento o stdin)
  role/ selection/       003 — roles y política rol → agente (fija o del proyecto, 011)
  projectconfig/         011 — lectura y validación estricta de .ai-dev/agents.json
  configstore/           011 — escritura atómica de .ai-dev/agents.json
  cockpit/               012 — presentación del cockpit (Bubble Tea), sin autoridad ni dominio
  editor/                014 — validación de rutas, comprobación de $NVIM y cliente msgpack-RPC de ai-dev open
  watch/                 015 — bucle de eventos, comparación y cola de ai-dev watch; no escribe nada
  fswatch/               015 — adaptadores kqueue (macOS), inotify (Linux) y ReadDirectoryChangesW (Windows) de ai-dev watch
  advise/                016 — matriz de capacidades, señales, inventario, reglas y plantillas; solo lee
  adviseapply/           016 — el único que escribe, en ai-dev advise apply, dentro de un os.Root
  stack/                 017 — catálogo de pilas, reglas, metadatos, plantillas del arnés y el plan; puro
  stackapply/            017 — el único que escribe en ai-dev new: staging, generadores, verificación, rename
  planoutput/            008, 016 — dónde se puede escribir un archivo de plan (fuera del proyecto)
  workflow/              004 — estados, reglas de transición, registro
  sdd/                   005 — recomendación del siguiente paso
  gate/ gatestore/       006 — decisiones humanas y su persistencia atómica
  gitmanager/            008 — dominio Git, planificación, safety kernel
  gitprocess/            008 — adaptador del proceso Git
  gitstore/              008 — almacén duradero de autorizaciones y auditoría
  conventionalcommit/    008 — validador Conventional Commits independiente
  update/                019 — el único cliente de red: último release, instalación verificada, caché de update-check
  system/                frontera de procesos externos y lanzador de agentes (Windows: regla de lanzadores batch, Job Objects)
  winfs/                 020 — primitivas compartidas de Windows: directorios solo del propietario, comprobación de volúmenes, reglas de nombres y reparse points, locks, reemplazo
scripts/install.sh       instalación desde un release de GitHub (sin Go ni Git)
scripts/install-dev.sh   instalación de desarrollo para pruebas manuales
scripts/install.ps1      020 — instalación en Windows desde un release de GitHub (PowerShell 5.1 y 7)
scripts/release-archives.sh  020 — los archivos reproducibles del release, para release.yml y la CI
nvim/                    014 — plugin de Neovim (lua/ai-dev/) y sus pruebas headless
docs/                    esta documentación: comandos, arquitectura, un fichero por feature, seguridad, desarrollo
specs/NNN-*/             spec, plan, contratos, data model, tareas por feature
.specify/                configuración de Spec Kit y constitución del proyecto
```

**Windows (020).** El código de Windows vive en archivos `*_windows.go` junto a los POSIX, en el paquete que lo necesita, tras las mismas funciones; las primitivas que comparten varios paquetes están en `internal/winfs`, que está vacío en otras plataformas e importa, además de la biblioteca estándar, solo `golang.org/x/sys/windows`. Los tests de frontera limitan qué paquetes lo importan y, en el gate store, qué funciones suyas llama cada archivo. En Windows, `editor` llega a Neovim por un named pipe abierto como archivo, no a través de `net`.

## Persistencia

| Dato | Ubicación | Escrito por |
|---|---|---|
| Workflow State + evidencia de Gate | `specs/<feature-id>/workflow-state.json` | `gatestore` (atómico, con flock; en Windows, LockFileEx sobre un archivo en `%LOCALAPPDATA%\ai-dev\state\locks`) |
| Configuración de proyecto | `<proyecto>/.ai-dev/config.json` | `gitmanager` (sin sobrescritura) |
| Agentes y roles del proyecto (011) | `<proyecto>/.ai-dev/agents.json` | `configstore` (reemplazo atómico) |
| Autorizaciones, auditoría y locks de Git | macOS: `~/Library/Application Support/ai-dev/state/git`<br/>Linux: `$XDG_STATE_HOME/ai-dev/git` o `~/.local/state/ai-dev/git` | `gitstore` |
| Caché de update-check (019) | macOS: `~/Library/Application Support/ai-dev/state/update-check.json`<br/>Linux: `$XDG_STATE_HOME/ai-dev/update-check.json` o `~/.local/state/ai-dev/update-check.json`<br/>Windows: `%LOCALAPPDATA%\ai-dev\state\update-check.json` | `update` (reemplazo atómico) |

```text
<state-root>/
├── attempts/<apply-id>/events/   auditoría ordenada de cada intento
├── environment/                  HOME y XDG inexistentes del entorno Git saneado
├── locks/by-device-inode/<key>/  apply lock por identidad física del proyecto
├── prepared/<random>/            almacenamiento privado del índice preparado
└── projects/<project-digest>/
    ├── authorizations/<uuid>.json
    └── attempts/
```
