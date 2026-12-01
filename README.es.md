# ai-dev — AI Dev Orchestrator

[English](README.md) · **Español**

`ai-dev` es una CLI en Go que acompaña un proceso de desarrollo guiado por especificaciones (Spec-Driven Development, SDD) con agentes de programación (Claude Code, Codex CLI, Gemini CLI, OpenCode y otros), **sin quitarle nunca la autoridad al humano**. Diagnostica el entorno, ejecuta agentes de forma explícita, selecciona el agente adecuado para cada rol, lleva el estado del ciclo de vida de cada feature, registra decisiones humanas (Human Gates) y gestiona la inicialización supervisada de repositorios Git.

El principio que atraviesa todo el diseño:

> `agent_succeeded` ≠ transición de workflow ≠ aprobación humana

Que un agente termine con éxito, que exista un artefacto o que una transición sea válida **nunca** autoriza nada por sí solo. Toda mutación de estado o de repositorio exige una decisión humana explícita y verificable.

---

## Índice

1. [Estado actual](#estado-actual)
2. [Instalación y requisitos](#instalación-y-requisitos)
3. [Referencia de comandos](#referencia-de-comandos)
4. [Arquitectura](#arquitectura)
5. [Features](#features)
   - [001 · Environment Doctor](#001--environment-doctor)
   - [002 · Coding Agent Execution](#002--coding-agent-execution)
   - [003 · Agent Role Selection](#003--agent-role-selection)
   - [004 · Workflow State](#004--workflow-state)
   - [005 · SDD Workflow](#005--sdd-workflow)
   - [006 · Human Gates](#006--human-gates)
   - [007 · Workflow Orchestration (modo guiado)](#007--workflow-orchestration-modo-guiado)
   - [008 · Git Management](#008--git-management)
   - [011 · Agent Detection and Role Configuration](#011--agent-detection-and-role-configuration)
   - [012 · Terminal Cockpit](#012--terminal-cockpit)
   - [014 · Neovim Integration](#014--neovim-integration)
   - [015 · Project Event Watch](#015--project-event-watch)
   - [016 · Agent Extension Advisor](#016--agent-extension-advisor)
   - [017 · Project Initializer](#017--project-initializer)
6. [Modelo de seguridad](#modelo-de-seguridad)
7. [Persistencia](#persistencia)
8. [Desarrollo y calidad](#desarrollo-y-calidad)
9. [Proceso de ingeniería](#proceso-de-ingeniería)
10. [Limitaciones conocidas](#limitaciones-conocidas)
11. [Licencia](#licencia)

---

## Estado actual

| Feature | Comando(s) | Estado |
|---|---|---|
| 001 Environment Doctor | `ai-dev doctor` | Implementada |
| 002 Coding Agent Execution | `ai-dev agents`, `ai-dev agent run` | Implementada |
| 003 Agent Role Selection | `ai-dev agent select` | Implementada |
| 004 Workflow State | `ai-dev workflow state`, `ai-dev workflow transition` | Implementada |
| 005 SDD Workflow | `ai-dev workflow next` | Implementada (solo lectura) |
| 006 Human Gates | `ai-dev workflow approve`, `ai-dev workflow abandon` | Implementada |
| 007 Workflow Orchestration | `ai-dev workflow guide` | Modo guiado implementado (solo lectura); modo autónomo diferido hasta superar sus gates de seguridad |
| 008 Git Management | `ai-dev init …`, `ai-dev git commit validate` | Implementada, revisada de forma independiente y con evidencia en macOS/APFS, Linux/ext4 (VM) y Git 2.45.0 en CI |
| 009 CLI Help and Version | `ai-dev version`, `ai-dev help` | Implementada |
| 010 Command Help and Shell Completion | `ai-dev <comando> --help`, `ai-dev help <comando>`, `ai-dev completion` | Implementada |
| 011 Agent Detection and Role Configuration | `ai-dev setup`, `ai-dev setup show`, `ai-dev setup apply` | Implementada |
| 012 Terminal Cockpit | `ai-dev tui` | Implementada |
| 014 Neovim Integration | `ai-dev open`, plugin de Neovim en `nvim/` | Implementada |
| 015 Project Event Watch | `ai-dev watch` | Implementada |
| 016 Agent Extension Advisor | `ai-dev advise`, `advise capabilities`, `advise plan`, `advise apply` | Implementada |
| 017 Project Initializer | `ai-dev new`, `new options`, `new plan`, `new apply` | Implementada; falta la verificación con toolchains reales (SC-002) |

Cada feature tiene su especificación, plan, contratos, modelo de datos y tareas en [`specs/`](specs/).

---

## Instalación y requisitos

- **Go 1.27.4**, solo para compilar desde el código (ver [`go.mod`](go.mod)); instalar desde un release no lo necesita. Las únicas dependencias de terceros son las del cockpit (012), fijadas según la [política de dependencias](#dependencias-de-terceros).
- **Plataformas:** macOS y Linux. Las operaciones con estado duradero fallan de forma cerrada (`platform_unsupported`) en Windows nativo (incluido PowerShell), iOS y Android.
- **Windows:** usa ai-dev dentro de **WSL2**, con una distribución Linux y el Git de esa distribución. El proyecto y `HOME` deben estar en el filesystem de Linux (por ejemplo `~/proyectos/…`, que es ext4). Un proyecto en `/mnt/c/…` se monta como `9p` (drvfs) y Git Management lo rechaza (`filesystem_unsupported`), porque no es un filesystem local de producción.
- **Git ≥ 2.45** para Git Management (usa `init --ref-format` y `config --end-of-options`).
  - Instalaciones de Git verificadas: Apple (Xcode o Command Line Tools), `/usr` y Debian/Ubuntu (`/usr/lib/git-core`), `/usr/local` y Homebrew. Con cualquier otra disposición, la inspección se rechaza (`attributes_incompatible`), porque ai-dev no puede evaluar con exactitud la configuración que ese Git lleva compilada.
- Opcionales, según lo que se use: `specify` (Spec Kit) y al menos un agente de programación soportado (ver [002](#002--coding-agent-execution)).

### Instalar desde un release (sin Go ni Git)

[`scripts/install.sh`](scripts/install.sh) descarga el binario de un release de GitHub y solo necesita `curl`, `tar` y `sha256sum` o `shasum`, que traen macOS y Linux:

```sh
curl -fsSLO https://raw.githubusercontent.com/germanmunozs/ai-dev/main/scripts/install.sh
less install.sh                          # léelo antes de ejecutarlo
sh install.sh                            # último release, en ~/.local/bin
sh install.sh --version v0.5.0           # un release concreto
sh install.sh --prefix /opt/ai-dev/bin   # otro destino
sh install.sh --uninstall                # quita el binario, solo si es ai-dev
```

- Detecta el sistema (macOS o Linux) y la arquitectura (amd64 o arm64), y descarga el archivo de esa plataforma junto con `SHA256SUMS`.
- No instala nada si el checksum no coincide. Si la CLI de GitHub (`gh`) está instalada, verifica además la attestation de procedencia firmada; sin `gh`, avisa de que solo verificó el checksum.
- Comprueba que el binario descargado informa de la versión pedida, y lo instala con un reemplazo atómico.
- Solo acepta releases `vX.Y.Z`; los pre-releases se rechazan.
- No edita archivos de arranque del shell, configuración ni credenciales: si el destino no está en el `PATH`, indica qué añadir.

### Compilar desde el código

```sh
go build -o ai-dev ./cmd/ai-dev
./ai-dev --version
./ai-dev doctor
```

### Instalar una versión de desarrollo para probar

Para probar cambios que aún no están en un release, [`scripts/install-dev.sh`](scripts/install-dev.sh) compila este checkout y deja el binario en `~/.local/bin/ai-dev`. Marca la versión como `v0.5.1-dev+<commit>`, con `.dirty` si hay cambios sin commit. No edita archivos de arranque del shell, configuración ni credenciales: si `~/.local/bin` no está en el `PATH`, indica qué añadir.

```sh
scripts/install-dev.sh                      # compilar e instalar (--prefix DIR para otro destino)
scripts/install-dev.sh --sandbox ~/ai-dev-pruebas
cd ~/ai-dev-pruebas/project
PATH="$HOME/ai-dev-pruebas/fake-agents:$PATH" ai-dev tui   # con agentes falsos que solo imprimen sus argumentos
scripts/install-dev.sh --uninstall          # quita el binario, solo si es ai-dev
rm -rf ~/ai-dev-pruebas
```

El sandbox es un repositorio git con una feature (`specs/001-demo`) y unos `claude` y `codex` falsos, para probar `ai-dev setup`, `ai-dev tui` y `ai-dev agent run` sin lanzar agentes reales. Sin el `PATH` de los falsos se usan los agentes reales.

Un build local informa de la versión que Go le asigna y de su commit. Para un release se fija la versión al enlazar:

```sh
go build -ldflags "-X github.com/germanmunozs/ai-dev/internal/version.Version=v0.5.0" -o ai-dev ./cmd/ai-dev
```

También se puede instalar con `go install github.com/germanmunozs/ai-dev/cmd/ai-dev@latest`, o descargar un binario de [Releases](https://github.com/germanmunozs/ai-dev/releases). Cada release trae un archivo por plataforma (macOS y Linux, amd64 y arm64), `SHA256SUMS` y una attestation de procedencia firmada. Para verificarlo antes de usarlo:

```sh
shasum -a 256 -c SHA256SUMS --ignore-missing
gh attestation verify ai-dev_v0.5.0_darwin_arm64.tar.gz --repo germanmunozs/ai-dev
```

**Publicar un release** (responsable del proyecto):
1. En `dev`, la sección `[Unreleased]` de [`CHANGELOG.md`](CHANGELOG.md) (inglés) y de [`CHANGELOG.es.md`](CHANGELOG.es.md) (español) pasa a `[X.Y.Z] - AAAA-MM-DD`.
2. `dev` se integra en `main` mediante un pull request con los checks en verde.
3. Se crea y se publica la etiqueta `vX.Y.Z` sobre ese commit de `main`. Un ruleset del repositorio solo permite crear, mover o borrar etiquetas `v*` a sus administradores.

El workflow [`release.yml`](.github/workflows/release.yml) rechaza etiquetas que no sean `vX.Y.Z`, que no estén en `main` o que no tengan sección en `CHANGELOG.md`, cuyo texto en inglés son las notas del release. Compila con la versión de la etiqueta, genera los archivos y `SHA256SUMS`, firma la procedencia y crea el release.

---

## Referencia de comandos

Todos los comandos aceptan `--format text|json`. El texto es para humanos; el JSON es estable y está pensado para automatización.

| Comando | Qué hace | ¿Muta algo? |
|---|---|---|
| `ai-dev doctor` | Diagnostica si el entorno y el repositorio están listos | No |
| `ai-dev agents` | Lista los agentes soportados y su disponibilidad local | No |
| `ai-dev agent run <agent-id> [instruction]` | Ejecuta un agente con una instrucción (argumento o stdin) | Lo que haga el agente, bajo su propio sandbox |
| `ai-dev agent select <role>` | Indica qué agente corresponde a un rol | No |
| `ai-dev workflow state <feature-id>` | Informa del estado actual de una feature | No |
| `ai-dev workflow transition <feature-id> <target>` | Evalúa si una transición es válida | No |
| `ai-dev workflow next <feature-id>` | Recomienda el siguiente paso SDD | No |
| `ai-dev workflow guide <feature-id>` | Guía la siguiente acción humana: paso SDD, agente del rol, su disponibilidad y plantillas de comandos para completar | No |
| `ai-dev workflow approve --approver ID [--reason T] <feature-id> <target>` | Registra una aprobación humana y aplica la transición | Sí: `workflow-state.json` |
| `ai-dev workflow abandon --approver ID --reason T <feature-id> abandoned` | Registra un abandono humano | Sí: `workflow-state.json` |
| `ai-dev init [--project-dir PATH]` | Asistente interactivo de Git (requiere TTY) | Solo tras confirmar el digest del plan |
| `ai-dev init inspect` | Inspecciona el proyecto y su repositorio | No |
| `ai-dev init plan … --output FILE` | Genera un plan determinista y lo escribe fuera del proyecto | Solo el archivo del plan |
| `ai-dev init apply --plan FILE --confirm-plan sha256:… --authorization-id UUID …` | Emite o consume una autorización y aplica el plan | Sí: repositorio y configuración |
| `ai-dev init reconcile --plan FILE --authorization-id UUID` | Informe de reconciliación de un intento interrumpido | No |
| `ai-dev git commit validate (--message T \| --file F)` | Valida un mensaje Conventional Commits | No |
| `ai-dev version` (o `--version`) | Indica qué build se está ejecutando: versión, commit, Go y plataforma | No |
| `ai-dev help` (o `--help`, `-h`) | Lista todas las órdenes con su descripción | No |
| `ai-dev <comando> --help` (o `-h`, o `ai-dev help <comando>`) | Ayuda de un comando o grupo: uso, argumentos, opciones con sus valores, qué cambia y códigos de salida | No |
| `ai-dev completion bash\|zsh` | Escribe un script de autocompletado estático | No |
| `ai-dev setup` | Asistente interactivo (requiere TTY): elige los agentes del proyecto y asigna uno a cada rol | Solo tras confirmar: `.ai-dev/agents.json` |
| `ai-dev setup show` | Muestra los agentes detectados y la asignación de roles vigente, y de dónde sale | No |
| `ai-dev setup apply --agent A… --role ROL=AGENTE… [--replace]` | Escribe la misma configuración sin preguntar | Sí: `.ai-dev/agents.json` |
| `ai-dev tui` | Cockpit interactivo de terminal (requiere TTY): estado de las features, entorno, agentes y repositorio, y lanzamiento de las acciones | Nada por sí mismo; cada acción ejecuta su propio comando tras confirmarla |
| `ai-dev open [--line N] [--column N] -- <ruta>` | Abre un archivo del proyecto en una línea en Neovim: en el Neovim padre dentro de una de sus terminales, si no en primer plano | Nada en el proyecto |
| `ai-dev watch [--feature ID]… [--once]` | Informa de cada cambio del proyecto en cuanto ocurre: estado, artefactos y siguiente paso de los features, agentes y entorno (NDJSON con `--format json`) | No |
| `ai-dev advise [--kind K] [--agent ID] [--ask ID]` | Recomienda hooks, subagentes, skills, servidores MCP y archivos de instrucciones para los agentes del proyecto, con la evidencia de cada uno | No; `--ask` ejecuta el agente, bajo su propio sandbox |
| `ai-dev advise capabilities [--agent ID] [--kind K]` | Muestra qué tipos de extensión admite cada agente del catálogo, dónde los lee y la fuente oficial | No |
| `ai-dev advise plan --select ID… --output FILE` | Escribe fuera del proyecto un plan de las recomendaciones elegidas, con el contenido completo de cada archivo | Solo el archivo del plan |
| `ai-dev advise apply --plan FILE --confirm-plan sha256:…` | Escribe en el proyecto los archivos del plan confirmado, de forma atómica por archivo | Sí: los archivos del plan, sin añadir nada al índice |
| `ai-dev new [--project-dir PATH]` | Asistente interactivo (requiere TTY): crea un proyecto desde una pila elegida, con su arnés, y luego ofrece `init` y `setup` | Solo después de escribir el digest del plan: la carpeta del proyecto nuevo |
| `ai-dev new options` | Lista el catálogo de pilas: lenguajes, versiones, frameworks, herramientas de build, reglas, generadores y herramientas fijadas | No |
| `ai-dev new plan --lang … --version … --build … --output FILE` | Escribe el plan de un proyecto nuevo fuera de él | Solo el archivo del plan |
| `ai-dev new apply --plan FILE --confirm-plan sha256:…` | Crea el proyecto del plan confirmado, con un único rename sobre un destino ausente o vacío | Sí: la carpeta del proyecto nuevo |

`--help` y `-h` solo se reconocen justo después del comando: `ai-dev agent run claude-code --help` envía `--help` como instrucción, sin mostrar la ayuda.

**Autocompletado.** Los scripts son estáticos: al completar no ejecutan ningún programa ni leen el contenido de ningún archivo. Funcionan en bash 3.2 o posterior (el de macOS) y en zsh 5. En zsh también se pueden instalar como `_ai-dev` en un directorio de `fpath`. ai-dev nunca modifica los archivos de inicio del shell:

```sh
# bash (~/.bashrc); eval también funciona en bash 3.2, donde source <(...) no lee nada
eval "$(ai-dev completion bash)"
# zsh (~/.zshrc, después de compinit)
eval "$(ai-dev completion zsh)"
```

**Códigos de salida (uniformes):**

| Código | Significado |
|---|---|
| `0` | Resultado positivo: listo, éxito del agente, transición válida, `applied` o `already_applied` |
| `1` | Resultado negativo del dominio: no listo, refusal, fallo del agente, estado indeterminado |
| `2` | Uso incorrecto o fallo interno antes de evaluar |

---

## Arquitectura

### Contexto del sistema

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

### Capas y dependencias entre paquetes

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

### Estructura del repositorio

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
  fswatch/               015 — adaptadores kqueue (macOS) e inotify (Linux) de ai-dev watch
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
  system/                frontera de procesos externos y lanzador de agentes
scripts/install.sh       instalación desde un release de GitHub (sin Go ni Git)
scripts/install-dev.sh   instalación de desarrollo para pruebas manuales
nvim/                    014 — plugin de Neovim (lua/ai-dev/) y sus pruebas headless
specs/NNN-*/             spec, plan, contratos, data model, tareas por feature
.specify/                configuración de Spec Kit y constitución del proyecto
```

---

## Features

### 001 · Environment Doctor

`ai-dev doctor` ejecuta **ocho checks independientes**, siempre en el mismo orden. Que uno falle no impide que se ejecuten los demás; cada fallo explica qué falta y cómo remediarlo.

| # | ID | Área | Comprueba |
|---|---|---|---|
| 1 | `git-tool` | Environment | `git` instalado y ejecutable |
| 2 | `speckit-tool` | Environment | `specify` instalado |
| 3 | `coding-agent-tool` | Environment | Al menos un agente de programación soportado instalado; cuando pasa, su nombre los lista (`Coding agent: claude-code, gemini-cli`) |
| 4 | `git-repository` | Repository | El directorio actual es un repositorio Git |
| 5 | `speckit-initialized` | Repository | `.specify/integrations/speckit.manifest.json` válido |
| 6 | `constitution` | Repository | `.specify/memory/constitution.md` completo (sin placeholders, con Version y Ratified) |
| 7 | `claude-integration` | Repository | Integración Spec Kit de Claude instalada |
| 8 | `codex-integration` | Repository | Integración Spec Kit de Codex instalada |

```mermaid
flowchart LR
    start(["ai-dev doctor"]) --> run["RunAll: 8 checks<br/>aislados entre sí"]
    run --> c1["Environment<br/>git · specify · agente de programación"]
    run --> c2["Repository<br/>repo · Spec Kit · constitución · integraciones"]
    c1 & c2 --> agg{"¿Todos pass?"}
    agg -- sí --> ok["Overall: pass<br/>exit 0"]
    agg -- no --> ko["Overall: fail<br/>exit 1 + remediación por check"]
```

La detección de autenticación de Claude y Codex queda **fuera de alcance** a propósito: no se infiere.

### 002 · Coding Agent Execution

Es una abstracción neutral respecto al proveedor para descubrir e invocar agentes. Desde la Feature 013 el catálogo tiene ocho agentes, listados siempre en este orden:

| Agente | Ejecutable | Invocación |
|---|---|---|
| `claude-code` | `claude` | `claude --print -- <instruction>` |
| `codex-cli` | `codex` | `codex exec -- <instruction>` |
| `factory-droid` | `droid` | `droid exec -- <instruction>` |
| `gemini-cli` | `gemini` | `gemini --prompt=<instruction>` |
| `kiro-cli` | `kiro-cli` | `kiro-cli chat --no-interactive -- <instruction>` |
| `mistral-vibe` | `vibe` | `vibe --prompt=<instruction>` |
| `opencode` | `opencode` | `opencode run -- <instruction>` |
| `qwen-code` | `qwen` | `qwen --prompt=<instruction>` |

La instrucción va después de `--`, o pegada a la opción del prompt en un solo argumento (`--prompt=<instruction>`) cuando se verificó que el parser del agente lee todo lo que sigue a `=` como valor. Ninguna invocación lleva una opción que relaje aprobaciones, permisos, confianza o sandbox.

**Añadir un agente.** Un agente entra al catálogo solo si cumple los criterios de admisión de la [Feature 013](specs/013-agent-catalog/spec.md) (F013-FR-003), con evidencia; el [registro de admisión](specs/013-agent-catalog/research.md) lista cada candidato evaluado y por qué entró o no. GitHub Copilot CLI, Amp, Goose, Forge, Grok Build, IBM Bob y DeepSeek Harness quedan fuera porque el nombre de su ejecutable coincide con el de otros programas muy usados (por ejemplo, AWS Copilot CLI también instala `copilot`), así que ai-dev no podría distinguirlos por el nombre; Grok Build e IBM Bob además necesitan opciones que relajan sus aprobaciones.

La instrucción llega como argumento **o** por stdin no interactivo, nunca por ambos a la vez. `ai-dev` no eleva permisos ni salta el sandbox o las aprobaciones del agente. Una instrucción que empieza por `-` nunca se lee como una opción del agente (002, enmienda 1; 013, enmienda A1).

El resultado distingue tres outcomes:
- `agent_succeeded`: el agente terminó con éxito.
- `agent_failed`: el agente se ejecutó y terminó con un resultado no exitoso.
- `execution_failed`: `ai-dev` no pudo lanzarlo o supervisarlo.

```mermaid
sequenceDiagram
    actor U as Operador
    participant A as ai-dev agent run
    participant I as instruction
    participant R as execution.Runner
    participant AD as Invocation (catalog)
    participant L as system.Launcher
    participant P as Proceso del agente

    U->>A: agent run claude-code "…"
    A->>I: Resolve(arg, stdin)
    I-->>A: instrucción (o error de uso → exit 2)
    A->>R: Run(request)
    R->>AD: Command(instruction)
    AD-->>R: ejecutable + argv
    R->>L: Launch (stdio heredado)
    L->>P: start
    P-->>L: exit status
    L-->>R: status
    R->>AD: Classify(exit code)
    AD-->>R: agent_succeeded | agent_failed
    R-->>A: ExecutionReport
    A-->>U: informe + exit 0 / 1
```

### 003 · Agent Role Selection

Dado un rol de desarrollo explícito, determina qué agente usar e informa de ello. La selección es determinista y de solo lectura: **no ejecuta, lanza, autentica ni reconfigura ningún agente**. La tabla siguiente es la asignación fija (`source=built_in`); un proyecto puede sustituirla con su configuración de la [Feature 011](#011--agent-detection-and-role-configuration) (`source=project`).

```mermaid
flowchart LR
    spec["specification"] --> CC["claude-code"]
    plan["planning"] --> CC
    review["review"] --> CC
    impl["implementation"] --> CX["codex-cli"]
    rem["remediation"] --> CX
```

Outcomes posibles:
- `role_selected`: el rol es válido y su agente está disponible.
- `role_unsupported`: el rol no es uno de los cinco canónicos.
- `agent_unavailable`: el agente que corresponde al rol no está disponible localmente.
- `selection_inconsistent`: el resultado no supera la validación contra la política fija.
- `configuration_invalid`: la configuración del proyecto (`.ai-dev/agents.json`) no es válida; no se nombra ningún agente ni se vuelve a la asignación fija.

### 004 · Workflow State

Representa el estado del ciclo de vida de una feature. El registro vive en `specs/<feature-id>/workflow-state.json`; si no existe, el estado es `draft`. Los comandos `state` y `transition` **solo leen**: `transition` evalúa si un cambio es válido, pero no lo aplica.

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> specified
    specified --> planned
    planned --> tasked
    tasked --> implemented
    implemented --> approved
    draft --> abandoned
    specified --> abandoned
    planned --> abandoned
    tasked --> abandoned
    implemented --> abandoned
    approved --> [*]
    abandoned --> [*]
```

`approved` y `abandoned` son terminales.

Outcomes posibles:
- `state_reported`: se informó el estado actual.
- `feature_unknown`: la feature no existe.
- `state_invalid`: el registro de estado no es válido.
- `transition_valid` y `transition_invalid`: la transición pedida está o no permitida por las reglas.
- `target_unsupported`: el estado destino no es uno de los canónicos.

### 005 · SDD Workflow

`ai-dev workflow next` conecta el estado (004), los roles (003) y los artefactos de Spec Kit para **recomendar** el siguiente paso. Solo recomienda: separa "qué debería pasar después" de "autorizar que pase". No ejecuta agentes ni persiste nada.

| Estado actual | Actividad recomendada | Rol | Artefactos requeridos |
|---|---|---|---|
| `draft` | specify | specification | — |
| `specified` | plan | planning | `spec.md` |
| `planned` | tasks | planning | `spec.md`, `plan.md` |
| `tasked` | implement | implementation | `spec.md`, `plan.md`, `tasks.md` |
| `implemented` | review | review | `spec.md`, `plan.md`, `tasks.md` |
| `approved` / `abandoned` | — (`workflow_terminal`) | — | — |

```mermaid
flowchart LR
    ws["workflow state<br/>(004)"] --> rule{"regla SDD<br/>(fija)"}
    art["artefactos<br/>spec / plan / tasks"] --> rule
    rule -- "faltan artefactos" --> inc["artifacts_inconsistent"]
    rule -- "estado terminal" --> term["workflow_terminal"]
    rule -- "ok" --> rec["step_recommended<br/>actividad + rol"]
    rec -. "el humano decide" .-> sel["agent select (003)"]
    sel -. "el humano decide" .-> run["agent run (002)"]
```

Las flechas discontinuas son pasos que **el humano** decide dar; `ai-dev` no los encadena.

### 006 · Human Gates

Es la única vía de escritura del Workflow State. Una decisión humana explícita (`approve` o `abandon`) se valida contra las reglas de 004 y los artefactos de 005, y se persiste junto con su evidencia en un **único reemplazo atómico** del registro. La evidencia es feature, decisión, aprobador, origen, destino, fecha y motivo.

La aprobación nunca se infiere de comandos anteriores, del éxito de un agente, de los artefactos generados ni del estado actual. El abandono exige `--reason` y el destino `abandoned`.

```mermaid
sequenceDiagram
    actor H as Humano (--approver)
    participant C as workflow approve/abandon
    participant G as gate.Evaluate
    participant W as workflow (004)
    participant S as gatestore

    H->>C: approve --approver ana 008 planned
    C->>G: decisión + evidencia
    G->>W: estado actual y regla de transición
    W-->>G: specified → planned permitido
    G->>G: artefactos requeridos presentes
    G->>S: Commit(feature, estado esperado, evidencia)
    S->>S: flock exclusivo del directorio
    S->>S: relee el estado (CAS sobre el esperado)
    S->>S: temp 0600 → fsync → rename → fsync dir
    S-->>G: committed
    G-->>C: transition_applied
    C-->>H: informe + exit 0
```

Outcomes posibles:
- `transition_applied`: la transición se aplicó y quedó registrada.
- `artifacts_missing`: faltan los artefactos que exige el estado destino.
- `state_conflict`: el estado cambió entre la lectura y la escritura.
- `persistence_failed`: no se pudo escribir el registro.
- También se reutilizan los refusals de 004.

### 007 · Workflow Orchestration (modo guiado)

`ai-dev workflow guide` responde, para una feature, a la pregunta "¿qué hago ahora?". Reúne en un solo informe de solo lectura:
- el paso SDD de 005 (resultado, estado, actividad y rol), idéntico al de `workflow next`;
- el agente que corresponde a ese rol según 003 y su disponibilidad (`available`, `unavailable` o `inconsistent`);
- las plantillas de las siguientes acciones humanas (`agent select`, `agent run`, `workflow transition`, `workflow approve`), o `workflow state` si la feature es terminal;
- una declaración fija: las acciones son opciones para el humano, no autorización. Ejecutar un agente o una revisión no es aprobar.

No ejecuta ninguna plantilla, no lanza procesos, no escribe nada y no lee stdin. Sus códigos de salida son los de `workflow next`. El JSON lleva `schema_version: "ai-dev.workflow-guide/v1"`.

```text
$ ai-dev workflow guide 009-search
ai-dev: outcome=step_recommended feature="009-search" state=specified activity=plan role=planning agent=claude-code availability=available note="options for the human only; not authorization. …"
  # select the agent for this role (003)
  ai-dev agent select -- planning
  # run the agent (002)
  ai-dev agent run -- claude-code )instruction(
  # after completing the activity, check the transition (004)
  ai-dev workflow transition -- '009-search' )target-state(
  # then record your decision (006)
  ai-dev workflow approve --approver )approver( -- '009-search' )target-state(
  # replace each )slot( before running; --reason )reason( is optional for approval (006 FR-010)
```

**Las plantillas son para completar, no para pegar tal cual:**
- **Huecos humanos:** cada valor que decide el humano (`)instruction(`, `)approver(`, `)target-state(`) aparece sin comillas entre paréntesis invertidos. Ese `)` que no cierra nada es un error de sintaxis en cualquier shell POSIX, así que una plantilla pegada sin completar no invoca `ai-dev` ni ningún agente y no toca archivos. Las pruebas lo verifican en sh, dash, bash y zsh, también con opciones de zsh como `emulate sh`, `shglob` o `kshglob`, con las que un `(hueco)` normal sí se ejecutaría.
- **Nada derivado:** la guía nunca rellena esos huecos. No deduce el estado destino, el aprobador ni la instrucción a partir del entorno, de Git ni del usuario del sistema.
- **Identificador de la feature:** va entre comillas simples después de `--`, de modo que nombres con `;`, `$( )`, espacios o un `-` inicial llegan como un único argumento. Si el identificador contiene caracteres de control o de formato (por ejemplo, U+202E o U+200B), el informe sale sin plantillas.
- **Etiquetas como comentarios:** cada etiqueta va en su propia línea `#`, encima de su orden. Pegar una línea entera, o el informe completo, nunca ejecuta una palabra de la etiqueta. Solo las líneas de orden están pensadas para pegarse.

```mermaid
flowchart LR
    sdd["sdd.Evaluate (005)"] --> g["guide.Evaluate"]
    sel["selector 003<br/>(solo LookPath)"] --> g
    g --> rep["informe + plantillas<br/>con huecos )slot("]
    rep -. "el humano completa y ejecuta" .-> cmds["agent select / agent run /<br/>workflow transition / workflow approve"]
```

El **modo autónomo** (encadenar agentes sin intervención) no existe en el código. Su diseño está en la especificación como sección diferida y no normativa, bloqueado hasta superar sus gates de seguridad.

### 008 · Git Management

Inicializa y configura repositorios Git de forma **supervisada, determinista y auditada** en macOS (APFS) y Linux (ext4 local). Separa estrictamente cuatro fases: **inspeccionar → planificar → autorizar → aplicar**, más una **reconciliación** de solo lectura.

```mermaid
flowchart LR
    I["init inspect<br/>solo lectura"] --> P["init plan<br/>plan canónico + digest"]
    P --> F[("plan.json<br/>fuera del proyecto")]
    F --> A1["init apply<br/>--issue-authorization<br/>(emite y aplica)"]
    F --> A2["init apply<br/>(consume una<br/>autorización emitida)"]
    A1 & A2 --> K{{"Safety kernel"}}
    K --> R1["applied / already_applied"]
    K --> R2["refused · failed ·<br/>partially_applied ·<br/>state_indeterminate"]
    R2 --> REC["init reconcile<br/>informe sin autoridad"]
    REC -. "plan nuevo +<br/>--reconciles-authorization" .-> A1
```

#### Estrategias

| Estrategia | Ramas | Notas |
|---|---|---|
| `basic` | `--initial-branch` | Repositorio mínimo |
| `github-flow` | `--initial-branch` | Rama principal + ramas cortas |
| `trunk-based` | `--trunk-branch` | Una sola rama troncal |
| `git-flow` | `--initial-branch`, `--production-branch`, `--development-branch` + prefijos `feature/bugfix/release/hotfix/support/version-tag` | Dialectos `avh` (exactamente 8 claves `gitflow.*`) y `git-flow-next` |

```mermaid
gitGraph
    commit id: "initial_commit + initial_ref_cas"
    branch develop
    checkout main
```

En Git Flow, la rama de desarrollo se crea con un CAS (`development_ref_cas`) que la apunta al commit inicial; no crea un commit nuevo. Si todavía no hay historial, queda como dependencia pendiente (`development_branch_pending_initial_history`) en lugar de inventarse.

#### Inspección

`init inspect` informa de:
- la identidad física del proyecto (device + inode);
- el estado del repositorio, HEAD, refs, índice y worktree;
- operaciones en curso (sequencer);
- la configuración local y Git Flow;
- los riesgos de conversión (`.gitattributes`);
- la configuración de proyecto `.ai-dev/config.json`;
- el filesystem;
- la identidad de la herramienta Git.

Todo se ejecuta bajo un entorno Git saneado: sin configuración del sistema, sin prompts, sin red ni helpers de credenciales.

#### Plan

`init plan` produce un plan **canónico y determinista** identificado por su digest `sha256`. Contiene:
- la lista ordenada de operaciones, con el argv exacto de cada una;
- las precondiciones y postcondiciones;
- las tuplas de aprobación de cada archivo del commit inicial;
- un informe de estrategia.

El plan se escribe solo fuera del proyecto y rechaza destinos inseguros. Regenerarlo sobre el mismo estado produce el mismo digest.

Operaciones posibles:
- `repository_init` y `git_config_write`;
- `create_project_config_directory` y `project_config_write`;
- `initial_commit`, `initial_ref_cas` y `prepared_index`;
- `development_ref_cas`;
- `verification`.

#### Commit inicial opcional

Con `--initial-commit` se planifica un commit a partir de una lista explícita de archivos (`--include`), con su mensaje, autor, committer y fechas.

- **Antes de escribir nada:** el mensaje se valida como Conventional Commit y los archivos se examinan en busca de secretos.
- **Construcción del commit:** blobs, árboles y commit se calculan en proceso y se crean como objetos. La ref se actualiza con CAS sobre una ref inexistente.
- **Índice:** se instala con un protocolo de 13 pasos sobre `index.lock`.
- **Aprobación:** cada archivo exige su tupla (`--approve-file`, o `--approve-ignored-file` si está ignorado), además de `--confirm-initial-commit`.

#### Autorización y su ciclo de vida

Una autorización liga un plan, por su digest, a un proyecto, por su identidad física, y a sus aprobaciones. Se consume **una sola vez**.

```mermaid
stateDiagram-v2
    [*] --> issued: --issue-authorization
    issued --> claimed: CAS del intento propietario
    claimed --> issued: refusal sin efectos (claim liberado)
    claimed --> mutation_started: intención de mutación duradera
    mutation_started --> applied
    mutation_started --> failed
    mutation_started --> partially_applied
    mutation_started --> state_indeterminate
    applied --> [*]
    failed --> [*]
    partially_applied --> [*]
    state_indeterminate --> [*]
```

Repetir `apply` con una autorización ya `applied` del mismo plan devuelve `already_applied`, tras verificar de nuevo las postcondiciones bajo el lock. No vuelve a ejecutar nada.

#### Secuencia de apply (safety kernel)

```mermaid
sequenceDiagram
    actor O as Operador
    participant AP as init apply
    participant GM as gitmanager.Apply
    participant K as Safety kernel
    participant ST as gitstore
    participant D as OperationDispatcher
    participant G as gitprocess (Git)

    O->>AP: --plan, --confirm-plan sha256:…, --authorization-id
    AP->>GM: ApplyRequest
    GM->>ST: registro duradero del intento
    GM->>GM: inspección fresca + regeneración del plan
    GM->>GM: digest regenerado == confirmado (si no: plan_stale)
    opt --issue-authorization
        GM->>ST: emisión exclusiva (issued)
    end
    GM->>K: vincular plan, proyecto, alcance y aprobaciones
    K->>ST: apply lock por device/inode
    K->>ST: CAS issued → claimed
    K->>GM: preflight (mensaje, secretos, objetos)
    K->>ST: audit mutation_intent + CAS → mutation_started
    loop cada operación, en orden
        K->>D: Execute(op, MutationPermit)
        D->>D: revalida precondiciones
        D->>G: argv exacto
        G-->>D: resultado
        D-->>K: completed | failed | indeterminate
        Note over K: se detiene al primer fallo,<br/>sin rollback ni reintento
    end
    K->>GM: verificación de postcondiciones
    K->>ST: liberación auditada de recursos
    K->>ST: CAS terminal (único cierre: terminal.go)
    K-->>AP: GitApplyResult
    AP-->>O: status, reason, exit
```

Garantías clave:
- **Sin rollback ni reintento:** ante un fallo, la ejecución se detiene. Las operaciones restantes se informan como no iniciadas y el estado refleja solo la evidencia verificada.
- **Un solo cierre terminal:** `terminal.go` es el único lugar que cierra un intento. Los fallos del almacén cuyo resultado no se puede verificar producen `state_indeterminate`, nunca un éxito supuesto.
- **Ganador único:** ante ejecuciones concurrentes, el CAS del claim y el apply lock garantizan que solo un intento muta.
- **Reconciliación supervisada:** `init reconcile` es de solo lectura y no concede autoridad (`grants_mutation_authority: false`). Para reanudar se necesita un plan nuevo y una autorización nueva que declare `--reconciles-authorization`. Un plan sobre un repositorio que ai-dev ya inicializó adopta la rama registrada en `.ai-dev/config.json`, pero solo si reproduce ese archivo byte a byte (REC-05). Así, la recuperación de una inicialización interrumpida no choca con su propia configuración.
- **Interrupciones (INT-01):**
  - Un Ctrl-C (SIGINT) o un SIGTERM **antes** de mutar se rechaza limpiamente con la *reason* `interrupted`, y la autorización sigue usable.
  - **Durante** la mutación, la interrupción se aplaza: la operación en curso, la verificación, la liberación y el cierre terminal siempre terminan, y no empieza ninguna operación nueva. Git corre en su propio grupo de procesos, así que el Ctrl-C del terminal nunca lo mata a mitad.
  - SIGKILL no se puede aplazar, pero está cubierto por la recuperación tras un crash.
- **Locks de Git:** un `index.lock`, `config.lock`, `HEAD.lock`, `packed-refs.lock` o `refs/**.lock` que haya dejado otro proceso rechaza el plan con `lock_conflict`. Si aparece después, rechaza la operación antes de crear ningún objeto. ai-dev nunca borra un lock ajeno.
- **Efectos no demostrables:** un efecto que no se puede demostrar ausente nunca se informa como `failed`, sino como `state_indeterminate`.

#### Configuración de proyecto

Una vez aplicado, el plan deja `.ai-dev/config.json` (0644) con la estrategia y las ramas. Se escribe con el ciclo temp 0600 → chmod → fsync → verificación del digest → `link` al destino ausente. **Nunca sobrescribe** un archivo existente. Un plan posterior compara la configuración con el repositorio (`compatible` o `configuration_mismatch`).

#### Asistente interactivo

`ai-dev init` sin subcomando guía paso a paso:
1. Elegir la estrategia (no hay valor por defecto).
2. Decidir si se inicializa el repositorio.
3. Indicar las ramas.
4. Indicar el destino del plan y confirmar la escritura.
5. **Teclear el digest del plan.**
6. Indicar el operador declarado.

Hasta completar todas las confirmaciones no se crea ninguna autoridad. Sin TTY se rechaza con `interactive_terminal_required`, y la cancelación o un EOF terminan sin efectos.

#### Validador Conventional Commits

`ai-dev git commit validate` es independiente de Git: valida tipo, ámbito, `!`, descripción, cuerpo, footers y `BREAKING CHANGE` con un límite de tamaño. Es el mismo validador que usa el commit inicial.

```sh
ai-dev git commit validate --message "feat(git): add initial commit"
```

#### Ejemplo no interactivo de principio a fin

```sh
ai-dev init inspect --project-dir ./mi-proyecto

ai-dev init plan --project-dir ./mi-proyecto --strategy trunk-based \
  --initialize-repository --trunk-branch trunk \
  --initial-commit --initial-commit-message-file ../msg.txt --include README.md \
  --author-name Ada --author-email ada@example.org \
  --committer-name Ada --committer-email ada@example.org \
  --author-date 2026-11-18T10:00:00Z --committer-date 2026-11-18T10:00:00Z \
  --output ../plan.json --format json

ai-dev init apply --plan ../plan.json --confirm-plan sha256:<digest> \
  --authorization-id <uuid> --issue-authorization --authorized-by operator \
  --confirm-initial-commit --approve-file '<tupla del plan>'

ai-dev init reconcile --plan ../plan.json --authorization-id <uuid>
```

---

### 011 · Agent Detection and Role Configuration

Detecta los agentes del catálogo instalados en la máquina (solo buscando su ejecutable, sin arrancarlos), deja elegir con cuáles trabaja el proyecto y qué agente usa cada rol, y lo guarda en `.ai-dev/agents.json`. Ese archivo está pensado para versionarse con el proyecto, así todo el equipo usa la misma asignación y sus cambios se revisan en pull requests; ai-dev nunca lo añade ni hace commit.

```sh
ai-dev setup show                    # agentes detectados y asignación vigente (built_in o project)
ai-dev setup                         # asistente: elegir agentes, asignar roles, confirmar con "yes"
ai-dev setup apply --agent claude-code --agent codex-cli \
  --role specification=claude-code --role planning=claude-code \
  --role implementation=codex-cli --role review=claude-code --role remediation=codex-cli
```

- Con una configuración válida, `ai-dev agent select` y `ai-dev workflow guide` usan su asignación e informan `source=project`. Sin configuración siguen igual que antes, con `source=built_in`.
- Una configuración inválida (JSON malformado, campos desconocidos, un agente fuera del catálogo, un rol sin agente, un enlace simbólico…) da `configuration_invalid` con cada motivo en `ai-dev setup show`, y nunca se vuelve en silencio a la asignación fija.
- El archivo llega con los repositorios clonados, así que se trata como entrada no confiable: tamaño máximo de 64 KiB, JSON estricto y solo identificadores del catálogo y nombres de rol. No puede nombrar ningún ejecutable, ruta ni argumento.
- Elegir agentes no restringe `ai-dev agent run`, que sigue ejecutando cualquier agente del catálogo que se nombre explícitamente.
- `.ai-dev/config.json` pertenece a la 008 (estrategia Git) y la 011 no lo lee ni lo escribe.

### 012 · Terminal Cockpit

`ai-dev tui` abre un espacio de trabajo de terminal, manejado solo con el teclado, con el estado del proyecto y de cada feature. Desde ahí se pueden lanzar las acciones existentes sin teclear comandos. Necesita una terminal interactiva de al menos 80×24; sin ella se niega y sale con 2.

| Área | Muestra exactamente lo que imprime |
|---|---|
| Dashboard | un resumen de las demás áreas |
| Features | `ai-dev workflow state` y `ai-dev workflow guide` de cada `specs/*` (estado, siguiente paso, agente, disponibilidad y origen) |
| Environment | `ai-dev doctor` |
| Agents | `ai-dev setup show` |
| Repository | `ai-dev init inspect` |
| Help | todas las teclas |

| Tecla | Efecto |
|---|---|
| `Tab` / `Shift-Tab` | área siguiente o anterior |
| `j`/`k` o flechas | moverse |
| `Enter` | abrir el elemento o elegir la acción |
| `/` | filtrar la lista (`Esc` borra el filtro) |
| `:` o `Ctrl-P` | paleta con todas las áreas y acciones |
| `?` | ayuda |
| `r` | volver a evaluar todo |
| `Esc` | atrás o cerrar |
| `q`, `Ctrl-C` | salir (`q` desde el nivel superior; `Ctrl-C` desde cualquier sitio salvo mientras corre un comando) |

- **Las acciones son los comandos de siempre:** ejecutar el agente del siguiente paso (`agent run`), aprobar (`workflow approve`), abandonar (`workflow abandon`), configurar agentes (`setup`), inicializar el repositorio (`init`) y validar un mensaje de commit (`git commit validate`). El cockpit pide los valores (nunca rellena aprobador, estado destino, motivo ni instrucción), muestra el comando exacto y solo lo ejecuta tras pulsar `Enter` en el botón Confirm, al que se llega únicamente con `Tab`. Después cede la terminal al comando, muestra su código de salida, espera `Enter` y vuelve a evaluar todo.
- **Sin autoridad propia:** no escribe archivos ni guarda estado. Cada acción deja exactamente la misma evidencia que el comando tecleado, y la salida del agente llega sin cambios (002).
- **Texto inerte:** todo lo que viene de archivos, del entorno o de los comandos se muestra saneado. Las secuencias de escape, OSC (portapapeles, hipervínculos), los controles C0/C1 y los controles bidireccionales aparecen escapados de forma visible y nunca llegan a la terminal.
- **Señales:** `Ctrl-C` dentro de un comando lo interrumpe a él, no al cockpit. La terminal se restaura siempre al salir: 0 con `q` o `Ctrl-C`, 130 con un `SIGINT` externo y 143 con `SIGTERM`.
- **Dependencias:** usa Bubble Tea v2.1.1 y Lip Gloss v2.1.0, las primeras dependencias de terceros del proyecto; la política está en [Desarrollo y calidad](#desarrollo-y-calidad).

### 014 · Neovim Integration

Dos partes opcionales: el comando `ai-dev open` y un plugin de Neovim en [`nvim/`](nvim/), versionado con ai-dev. Ninguno tiene autoridad propia: las decisiones solo las registran los comandos de siempre, tras su propia confirmación y con la misma evidencia que al teclearlos.

**`ai-dev open [--format text|json] [--line N] [--column N] -- <ruta>`** abre un archivo del proyecto en una línea y columna (1 por defecto).

- Dentro de una terminal de Neovim (con `$NVIM`), abre el archivo en ese Neovim, en una ventana que no sea una terminal, y termina enseguida. Si no, ejecuta `nvim` en primer plano.
- `--` es obligatorio. La ruta es relativa al proyecto y debe ser uno de sus archivos regulares; una ruta absoluta se rechaza siempre.
- No hay alternativa: si `$NVIM` está definido pero se rechaza, no se abre nada. Nunca busca otras instancias de Neovim.
- Las acciones de feature del cockpit incluyen "Open spec", "Open plan", "Open tasks" y "Open file…", que ejecutan `ai-dev open` tras la revisión y confirmación de siempre.

| Resultado | Salida | Cuándo |
|---|---|---|
| `opened` | 0 | el Neovim padre abrió el archivo, o el Neovim en primer plano salió con 0 |
| `path_refused` | 1 | `absolute_path`, `not_found`, `outside_project`, `not_regular_file` |
| `editor_refused` | 1 | `$NVIM` no es un socket local tuyo que responda como Neovim 0.11.7 o posterior, o Neovim informó de un error |
| `editor_unavailable` | 1 | sin `$NVIM`, y sin terminal o sin `nvim` en el `PATH` |
| `editor_failed` | 1 | el Neovim en primer plano salió con otro código |

**Requisitos del plugin:** Neovim 0.11.7 o posterior (probado en 0.11.7 y 0.12.6, en macOS y Linux), y ai-dev v0.3.0 o posterior, por debajo de v1.0.0, o una versión de desarrollo.

**Instalación con lazy.nvim:**

```lua
{
  "germanmunozs/ai-dev",
  version = "*",          -- último tag de release
  cmd = "AiDev",
  config = function(plugin, opts)
    vim.opt.rtp:append(plugin.dir .. "/nvim")
    require("ai-dev").setup(opts)
  end,
  opts = {},
}
```

Sin lazy.nvim, añade el directorio `nvim/` de un checkout a `'runtimepath'` y llama a `require("ai-dev").setup()`. Con `setup({ preset = true })` también tienes los mapeos del preset de LazyVim.

**Preset de LazyVim:** la misma especificación con mapeos bajo `<leader>i`, ninguno de los cuales sustituye un mapeo de LazyVim v16.0.2. El grupo de which-key solo se añade si which-key está instalado.

<!-- ai-dev-preset:begin -->
```lua
{
  "germanmunozs/ai-dev",
  version = "*",
  cmd = "AiDev",
  config = function(plugin, opts)
    vim.opt.rtp:append(plugin.dir .. "/nvim")
    require("ai-dev").setup(opts)
  end,
  opts = {},
  keys = {
    { "<leader>if", "<cmd>AiDev features<cr>", desc = "ai-dev features" },
    { "<leader>id", "<cmd>AiDev doctor<cr>", desc = "ai-dev doctor" },
    { "<leader>ia", "<cmd>AiDev agents<cr>", desc = "ai-dev agents" },
    { "<leader>ii", "<cmd>AiDev ask<cr>", desc = "ai-dev ask" },
    { "<leader>ii", ":AiDev ask<cr>", mode = "x", desc = "ai-dev ask (selection)" },
    { "<leader>it", "<cmd>AiDev tui<cr>", desc = "ai-dev tui" },
  },
},
{ "folke/which-key.nvim", optional = true, opts = { spec = { { "<leader>i", group = "ai-dev" } } } },
```
<!-- ai-dev-preset:end -->

| Comando | Efecto |
|---|---|
| `:AiDev features` | vista de features: estado, siguiente actividad, rol y agente de cada feature, de `ai-dev workflow guide` |
| `:AiDev doctor` | vista del entorno, de `ai-dev doctor` |
| `:AiDev agents` | agentes y asignación de roles, de `ai-dev setup show` |
| `:AiDev ask` | preguntar a un agente sobre el archivo actual; `:'<,'>AiDev ask` sobre las líneas seleccionadas |
| `:AiDev next`, `approve`, `abandon` | siguiente paso, aprobación o abandono de la feature; eliges la feature de la lista |
| `:AiDev tui` | el cockpit en una terminal de Neovim |
| `:AiDev health` | `:checkhealth ai-dev` |

Las vistas son de solo lectura. Sus teclas existen solo en sus propios buffers: `r` vuelve a evaluar, `<CR>` sobre una feature lista sus archivos y abre el que elijas, `n`, `a` y `x` inician next, approve y abandon para la feature bajo el cursor, y `q` cierra. No se evalúa nada en segundo plano.

| Opción | Por defecto | Valores |
|---|---|---|
| `cmd` | `"ai-dev"` | el ejecutable de ai-dev, buscado en el `PATH` |
| `concurrency` | `8` | procesos de ai-dev a la vez mientras carga una vista, de 1 a 16 |
| `terminal` | `"tab"` | dónde se ejecutan los comandos: `"tab"`, `"split"` o `"vsplit"` |
| `preset` | `false` | `true` define los mapeos del preset sin lazy.nvim |

Una opción desconocida o un valor no válido se avisa con una advertencia, y se usa su valor por defecto.

- **Cada acción pregunta antes:** pide los valores sin rellenar ninguno, muestra una vista previa con el comando exacto (en una ejecución de agente, también el agente, la referencia, si se incluye el texto y la instrucción completa) y pregunta "Run this command?", con Cancel por defecto. Solo Run inicia el comando en una terminal de Neovim, donde su salida te llega sin cambios. Al terminar, el plugin muestra `ai-dev exited with code N` y nada más sobre el resultado. Ninguna tecla ni mapeo aprueba nada.
- **Privacidad:** una referencia contiene la ruta del archivo en el proyecto, el rango de líneas y el SHA-256 del archivo guardado. El texto seleccionado solo se incluye si lo eliges en la vista previa: como máximo 32 KiB, y 64 KiB para la instrucción completa. Un buffer con cambios sin guardar se rechaza, así que guarda primero. El digest se vuelve a calcular al pulsar Run, y un archivo que cambió desde la vista previa se rechaza. El agente lee el archivo por sí mismo y puede enviar lo que lee a su proveedor.
- **Cerrar Neovim** termina un agente que se esté ejecutando en una de sus terminales.
- **Sin archivos ni shell:** el plugin no escribe ningún archivo, no inicia otro programa que el ai-dev configurado, siempre con listas de argumentos, y muestra saneado el texto de archivos y comandos, como el cockpit.
- **Problemas:** `:checkhealth ai-dev` informa de las versiones de Neovim y de ai-dev y de si son compatibles. Si `ai-dev open` informa `editor_refused`, `$NVIM` no nombra un socket de Neovim tuyo que funcione: ejecútalo desde una terminal del Neovim que quieras, o sin `$NVIM`.
- **Eliminación:** quita la especificación y reinicia Neovim. No queda nada, porque el plugin define su comando, autocomandos y mapeos solo en `setup()`.

### 015 · Project Event Watch

**`ai-dev watch [--format text|json] [--feature ID]… [--debounce D] [--heartbeat D] [--environment-interval D] [--once]`** observa el proyecto e informa de cada cambio en cuanto ocurre. Es de solo lectura y sigue en marcha hasta que se le detiene. Un cliente gráfico, un editor o un script lo mantiene en marcha en lugar de consultar los otros comandos cada cierto tiempo.

- **El primer evento es una foto completa** (`snapshot`): cada feature con su estado, artefactos y siguiente paso, los agentes y la asignación de roles, y los checks del entorno. Sus objetos `state`, `next`, `setup` y `environment` son exactamente lo que imprimen `workflow state`, `workflow next`, `setup show` y `doctor` con `--format json`.
- **Después, un evento por cada resultado que cambia,** tras un debounce de `--debounce` (250 ms por defecto, de 50 ms a 5 s) que empieza con el primer cambio:
  - `workflow_state_changed`, `artifacts_changed` y `next_step_changed`, para un feature;
  - `feature_added` y `feature_removed`, para un directorio de `specs/`;
  - `agents_config_changed`, cuando cambia `.ai-dev/agents.json` o la disponibilidad de un agente;
  - `environment_changed`, solo con los checks que cambiaron, evaluados de nuevo cada `--environment-interval` (60 s por defecto; `0` nunca);
  - `heartbeat`, cada `--heartbeat` (15 s por defecto).
- **Los eventos informan; nunca aprueban.** `workflow_state_changed` informa del nuevo estado con el resultado de `workflow state`, nunca con el de una Human Gate. Lleva la decisión tal como está registrada (`human_gate`) solo si apareció una entrada nueva en el historial y lleva a ese estado. Un estado cambiado a mano, con `git checkout` o con `git pull` lleva `"human_gate": null`.
- **Contrato `ai-dev.watch/v1`:** un objeto JSON por línea, con `schema_version`, `seq` (1, 2, 3… por cada evento emitido), `type`, `time` (UTC), `project` y `data`. Dentro de v1 se pueden añadir miembros y tipos de evento nuevos, y los clientes deben ignorar lo que no conozcan. El contrato completo está en [`specs/015-watch/contracts/watch.md`](specs/015-watch/contracts/watch.md).

  ```json
  {"schema_version":"ai-dev.watch/v1","seq":3,"type":"workflow_state_changed","time":"2026-11-26T10:02:08.120Z","project":"/Users/ana/dev/app","data":{"feature":"004-login","from":"implemented","to":"approved","outcome":"state_reported","state":{"feature_id":"004-login","state":"approved","terminal":true,"outcome":"state_reported"},"human_gate":{"decision":"approval","approver":"ana@example.com","from_state":"implemented","to_state":"approved","decided_at":"2026-11-25T14:32:07Z","reason":"Revisado"}}}
  ```

- **Recuperación:** tras `resync_required`, o al arrancar `watch` de nuevo, sustituye todo el estado que tengas por la foto completa que llega a continuación. Mientras el cliente no lee, esperan como máximo 1.000 eventos; a partir de ahí se descartan, y cuando vuelve a leer llegan `resync_required` y una foto completa nueva.
- **Detectar si está disponible:** `ai-dev watch --help` solo funciona en las versiones que incluyen la Feature 015 (`ai-dev version`). Con versiones anteriores, los clientes siguen consultando.
- **Terminación:**

  | Evento o caso | Código de salida |
  |---|---|
  | `SIGINT` o `SIGTERM`: `watch_stopped` con `signal` (espera como máximo 2 s a un cliente que no lee) | 0 |
  | `--once`: solo la foto completa, en cualquier plataforma | 0 |
  | `watch_stopped` con `project_gone` (el directorio del proyecto se borró o se movió) o `watch_unavailable` | 1 |
  | `watch_stopped` con `internal_error`; salida estándar cerrada | 2 |

- **Plataformas y límites:** kqueue en macOS e inotify en Linux, con la biblioteca estándar de Go; en otras plataformas responde `watch_unavailable`. Si se alcanza `fs.inotify.max_user_watches` o `fs.inotify.max_user_instances` en Linux, o el límite de archivos abiertos en macOS, `watch_stopped` nombra el límite y cómo ampliarlo.
- **Solo lectura:** `watch` no escribe, bloquea ni renombra nada, y el único proceso que arranca es el `git rev-parse --is-inside-work-tree` del check de `doctor`. Los eventos solo llevan metadatos (presencia, tamaño y fecha de modificación), nunca el contenido de un artefacto. En formato texto, cada nombre que viene del proyecto va entrecomillado como en los demás informes.

### 016 · Agent Extension Advisor

**`ai-dev advise [--format text|json] [--kind KIND] [--agent ID] [--ask ID]`** lee el proyecto y recomienda extensiones para sus agentes de programación: hooks, subagentes, skills, servidores MCP y archivos de instrucciones. Cada recomendación nombra las señales que la activaron (un archivo y una línea, un manifiesto, el alojamiento de Git), su prioridad y si está `missing`, `present` o `unknown`. Los agentes son los de la configuración del proyecto (011) o la asignación integrada (claude-code y codex-cli); `--agent` nombra un agente del catálogo, diga lo que diga la configuración. El contrato completo está en [`specs/016-agent-extension-advisor/contracts/advise.md`](specs/016-agent-extension-advisor/contracts/advise.md).

- **Matriz de capacidades (`advise capabilities`):** para cada uno de los ocho agentes del catálogo y cada tipo, si es `supported`, `unsupported` o `unverified`, la ubicación en el proyecto y el formato que lee el agente, la fuente oficial y la versión del agente con la que se verificó. Todos los agentes admiten skills y archivos de instrucciones. Hay dos excepciones: OpenCode no tiene hook de proyecto en su configuración, y la configuración MCP de Mistral Vibe está sin verificar. Los formatos que ai-dev no puede leer de forma estricta con la biblioteca estándar (TOML, JSONC) dejan el inventario en `unknown`, y se rechaza añadir entradas a esos archivos.
- **Las ocho reglas (`advise-rules/1`):**

  | Regla | Tipo | Cuándo | Prioridad |
  |---|---|---|---|
  | `guard-authority-files` | hook | siempre: rechaza las herramientas de edición del agente sobre `workflow-state.json`, `.ai-dev/agents.json` y `.ai-dev/config.json` | alta |
  | `review-subagent` | subagent | la constitución dice "cross-agent review" | alta |
  | `format-on-edit` | hook | un proyecto Go, Rust, Ruff o Prettier: ejecuta el formateador tras cada edición | media |
  | `tests-skill` | skill | un proyecto Go, Rust o Node: indica al agente que ejecute los tests antes de dar el trabajo por terminado | media |
  | `speckit-skills` | skill | el proyecto usa Spec Kit: adoptar la integración propia de Spec Kit, que ai-dev no instala | media |
  | `instructions-file` | instructions | siempre: el flujo de ai-dev, que las Human Gates son del desarrollador, y los comandos de formato y de tests | media |
  | `commit-message-skill` | skill | un repositorio Git: comprobar cada mensaje con `ai-dev git commit validate` | baja |
  | `hosting-mcp` | mcp-server | el remoto está en GitHub: el servidor MCP remoto de GitHub, para los agentes que lo admiten; GitLab y Bitbucket solo reciben un consejo | baja |

  Las plantillas solo aceptan parámetros cerrados, no copian texto del proyecto y no añaden ninguna opción que relaje los permisos de un agente. El servidor de GitHub es el oficial alojado, con su fuente citada; no se descarga nada sin fijar versión y nada se acepta automáticamente. De la URL de un remoto solo se deduce el alojamiento (`github`, `gitlab`, `bitbucket` u `other`): la URL y cualquier credencial que lleve nunca se muestran ni se guardan.
- **Plan y apply:** `advise plan --select REGLA/AGENTE … --output FILE` escribe un plan canónico fuera del proyecto, con las mismas reglas de ubicación que `init plan --output` (`unsafe_output_path`, `output_exists`). Contiene el contenido completo de cada archivo, lo que ejecuta cada uno, las variables que hay que definir y su digest. `advise apply --plan FILE --confirm-plan sha256:DIGEST` comprueba el plan y el digest, valida todos los destinos antes de escribir ninguno, y escribe cada archivo de forma atómica sin seguir enlaces simbólicos, nunca dentro de `.git`, y sin añadir nada al índice. Un destino que cambió desde el plan es `stale`; volver a aplicar solo completa los destinos que siguen en su estado planificado. Un plan solo se aplica en el directorio donde se hizo (`project_mismatch`), y antes de escribir apply vuelve a planificar la selección: un destino que las reglas integradas no producirían ahora para el proyecto es `stale` con `not_reproduced`, así que un archivo de plan de otra procedencia no puede escribir nada distinto.

  | Resultado | Código de salida |
  |---|---|
  | `report_produced`, `plan_written`, `applied`, `already_applied`, `partially_applied` (completado) | 0 |
  | `configuration_invalid`; `selection_refused`; `digest_mismatch`, `plan_modified`, `plan_invalid`, `project_mismatch`, `stale`, `unsafe_target`, `platform_unsupported`; un agente de `--ask` que falla | 1 |
  | error de uso; `output_exists`, `unsafe_output_path`, `output_failed`; `partially_applied` interrumpido por un fallo de escritura; `write_failed` antes de escribir ningún archivo | 2 |

- **Qué envía `--ask`:** después del informe, `--ask ID` ejecuta ese agente con la misma ejecución que `agent run`, con una instrucción fija que no contiene texto del proyecto: sugerir extensiones para este repositorio, sin cambiar, instalar ni ejecutar nada. Su respuesta va tras la línea "Agent opinion (…): suggestions only, not evidence; ai-dev does not check what the agent does." `--ask` solo funciona con `--format text`.
- **Confianza y permisos:** un hook o una entrada MCP creados se ejecutan con tus permisos, cada vez que el agente los activa. Lee el plan antes de confirmar su digest. El hook de los archivos de autoridad protege las herramientas de edición del agente; no es una garantía y no cubre los comandos de shell que ejecute el agente. Un agente consultado con `--ask` actúa bajo su propio sandbox; ai-dev no comprueba lo que hace.
- **En el cockpit:** la zona Advisor, entre Repository y Help, muestra el mismo informe. Sus acciones planifican, aplican y consultan tras la revisión y la confirmación de siempre; el digest se escribe a mano, nunca se rellena.

### 017 · Project Initializer

**`ai-dev new [--project-dir PATH]`** crea un proyecto nuevo. Pregunta la pila paso a paso, genera el esqueleto con el generador oficial de cada ecosistema y añade un arnés desde plantillas integradas. No escribe nada hasta que escribes el digest del plan. El contrato completo está en [`specs/017-project-initializer/contracts/new.md`](specs/017-project-initializer/contracts/new.md).

- **El catálogo de pilas (`stack-catalog/1`, `ai-dev new options`):**

  | Lenguaje | Versiones (por defecto) | Frameworks | Herramientas de build |
  |---|---|---|---|
  | Java | 21, 25 (25) | ninguno; Spring Boot 4.2.0 | Gradle, Maven |
  | Kotlin | 21, 25 (25) | ninguno; Spring Boot 4.2.0 | Gradle |
  | Go | 1.26, 1.27 (1.27) | ninguno | go |
  | Python | 3.14, 3.15 (3.15) | ninguno; Django 6.1.3 | uv |
  | TypeScript | Node 22, 24, 26 (24) | ninguno (plantilla vanilla de Vite); React (create-vite 9.4.0) | npm |
  | JavaScript | Node 22, 24, 26 (24) | ninguno (plantilla vanilla de Vite); React (create-vite 9.4.0) | npm |

  Cada entrada registra su fuente oficial, la versión verificada y la fecha. Cada paso ofrece solo las opciones compatibles con las anteriores; una combinación que `new plan` recibe y rompe una regla se rechaza con el nombre de la regla (por ejemplo `kotlin-gradle-only`). Los generadores son `spring init`, `gradle init`, el arquetipo quickstart de Maven, `go mod init`, `uv init` con `django-admin startproject` mediante `uvx`, `create-vite` mediante `npm exec` y `specify` para Spec Kit. ai-dev nunca los instala: si falta uno, lo nombra con su página de instalación. FastAPI no se ofrece porque no tiene generador de proyectos.
- **El arnés, elegido por proyecto:**
  - `tests-lint-format`: un framework de tests, un linter, un formateador y un test de ejemplo por pila (Vitest, oxlint y Prettier; pytest y ruff; JUnit con Checkstyle, google-java-format o ktlint mediante un init script de Gradle o goals fijados de Maven; las herramientas propias de Go). Las entradas del manifiesto se fijan con el comando del propio ecosistema (`npm pkg set`, `uv add --dev --frozen`), que el plan muestra. No se edita ningún archivo de build.
  - `ci-commands`: un `Makefile` con `build`, `test`, `lint` y `format`, y un workflow de GitHub Actions que ejecuta build, test y lint con la versión elegida. Sus acciones van fijadas por el SHA completo del commit. `make lint` solo ejecuta un linter; `make format` aplica el formateador, y CI nunca comprueba el formato, porque el código generado no sigue el estilo de todos los formateadores.
  - `agent-harness`: para cada agente elegido, los archivos que dan las reglas y plantillas de 016 para la pila (archivo de instrucciones, guarda de los archivos de autoridad, hook de formato, skill de tests, subagente revisor).
  - `speckit-constitution`: Spec Kit inicializado para los agentes elegidos, y una constitución base que pasa `ai-dev doctor` y pide revisión cruzada entre agentes ("cross-agent review").
- **Plan y apply:** `ai-dev new plan … --output FILE` escribe un plan canónico fuera del destino y fuera de su work tree de Git, con las reglas de ubicación de 008. Contiene cada línea de comandos con sus avisos y cada archivo del arnés con su contenido. `ai-dev new apply --plan FILE --confirm-plan sha256:DIGEST` comprueba el digest, vuelve a planificar las elecciones con el catálogo integrado (`plan_not_reproduced` si no coincide) y ejecuta los generadores en una carpeta oculta `.ai-dev-new-*` junto al destino, con tu entorno más unas variables fijas que desactivan el color y las preguntas. Después verifica su salida (sin `.git`, sin enlaces ni archivos especiales, con límites de tamaño) y añade el arnés. Un archivo del arnés nunca sustituye a uno generado (`harness_collision`). El resultado llega al destino con un único rename; con cualquier otro resultado no llega nada y la carpeta de staging se borra. Cada paso de un generador corre en su propio grupo de procesos: SIGINT, SIGTERM y SIGHUP interrumpen el grupo entero (`cancelled`), y lo que un paso deje en marcha se mata al terminar, así que nada escribe después de la verificación. Con `--project-dir .` el rename sustituye el directorio en el que está tu shell: después ejecuta `cd .`. Spec Kit se ejecuta en su propia carpeta de staging, que solo contiene la constitución base, así que su `--force` solo se salta su confirmación de carpeta no vacía; su salida se mueve después sin mezclar nada. El destino tiene que estar ausente o vacío, y apply solo funciona en macOS y Linux.

  | Resultado | Código de salida |
  |---|---|
  | `report_produced`, `plan_written`, `created` | 0 |
  | `incompatible`, `generator_missing`, `target_not_empty`, `target_parent_missing`; `digest_mismatch`, `plan_modified`, `plan_invalid`, `plan_not_reproduced`, `generator_failed`, `generator_timeout`, `unsafe_output`, `output_too_large`, `harness_collision`, `platform_unsupported` | 1 |
  | error de uso; sin terminal; `output_exists`, `unsafe_output_path`, `output_failed`; `cancelled`, `internal_failure` | 2 |

- **Avisos del plan:** cada paso dice si usa la red, si descarga y ejecuta código de terceros, o si acepta una pregunta automáticamente. Solo hay dos aceptaciones: la pregunta de descarga de npm para `create-vite@9.4.0`, fijado, y la confirmación de carpeta no vacía de Spec Kit en su propia carpeta. Los generadores que son tu versión instalada (`spring`, `gradle`, `go`, `uv`, `specify`) llevan `generator_unpinned`. El plan también avisa si la versión elegida del lenguaje no parece instalada; ese aviso queda fuera del digest.
- **Con el proyecto creado:** el asistente ofrece `ai-dev init` y `ai-dev setup` en el proyecto nuevo. Cada uno se ejecuta solo si respondes que sí, como si lo escribieras allí, con sus propias confirmaciones. `ai-dev new` no crea por sí mismo ningún repositorio Git, no escribe configuración de agentes y no registra estado de Workflow.

## Modelo de seguridad

```mermaid
flowchart TB
    subgraph signals["Señales automáticas: NO conceden autoridad"]
        s1["agent_succeeded"]
        s2["artefacto existente"]
        s3["recomendación SDD"]
        s4["transition_valid"]
        s5["informe de estrategia / reconcile"]
        s6["guía de workflow (007)"]
    end
    subgraph authority["Autoridad humana explícita"]
        h1["workflow approve/abandon<br/>--approver"]
        h2["digest del plan confirmado<br/>+ autorización emitida"]
    end
    h1 --> ws[("Workflow State")]
    h2 --> permit["MutationPermit<br/>(solo safety.go)"] --> repo[("Repositorio Git")]
    signals -. "✗" .-> ws
    signals -. "✗" .-> repo
```

- **Autoridad humana:** ninguna señal automática aprueba, transiciona ni muta.
- **Sin shell ni red:** Git se invoca con argv exacto, sin `sh -c`. Lleva `protocol.allow=never`, `credential.helper=`, `core.sshCommand=false`, `GIT_TERMINAL_PROMPT=0` y `GIT_CONFIG_NOSYSTEM=1`.
- **Sin secretos en la salida:** las credenciales de la configuración del usuario nunca aparecen en la salida ni en los registros duraderos. Los archivos del commit inicial se examinan en busca de secretos antes de crear el primer objeto.
- **Informes que se pueden pegar sin riesgo:** los valores suministrados en los informes de texto de 004–007 (identificador, aprobador, motivo, destino) van entre comillas dobles, con `$`, las comillas invertidas y `!` escapados (004 FR-028, enmienda 5). Pegar una línea de informe en un shell no ejecuta ni expande nada de lo que contenga.
- **Rutas literales:** se rechazan rutas no literales y enlaces simbólicos. Cada componente se abre con `O_NOFOLLOW` y se vuelve a comprobar su identidad tras la lectura.
- **Fallo cerrado:** plataformas o filesystems no soportados (tmpfs, remotos, de solo lectura) devuelven un refusal tipado y nunca un éxito parcial supuesto.
- **Vigilar solo informa (015):** `ai-dev watch` no puede escribir estado, cosa que impone un test estructural, y ninguno de sus eventos lleva el resultado de una Human Gate. Una decisión registrada se muestra tal como está registrada, y solo para el cambio que causó.
- **Aconsejar solo informa (016):** `ai-dev advise` solo lee, cosa que impone un test estructural, y no concede autoridad de Workflow ni de Human Gate. Solo `advise apply` escribe, y solo los archivos de un plan cuyo digest has confirmado, hecho para este directorio, y que las reglas integradas vuelven a planificar para el proyecto tal como está. Lo que crea se ejecuta con tus permisos.
- **Crear no da otra autoridad (017):** `ai-dev new` solo escribe el proyecto nuevo, después de escribir su digest, y antes solo su archivo de plan. Los generadores se ejecutan con tus permisos y tu entorno, como los agentes; su salida se comprueba antes de llegar al destino, pero lo que haga un generador fuera de su carpeta de staging no se puede impedir. `internal/stack` solo lee y no ejecuta nada, cosa que imponen tests estructurales.

---

## Persistencia

| Dato | Ubicación | Escrito por |
|---|---|---|
| Workflow State + evidencia de Gate | `specs/<feature-id>/workflow-state.json` | `gatestore` (atómico, con flock) |
| Configuración de proyecto | `<proyecto>/.ai-dev/config.json` | `gitmanager` (sin sobrescritura) |
| Agentes y roles del proyecto (011) | `<proyecto>/.ai-dev/agents.json` | `configstore` (reemplazo atómico) |
| Autorizaciones, auditoría y locks de Git | macOS: `~/Library/Application Support/ai-dev/state/git`<br/>Linux: `$XDG_STATE_HOME/ai-dev/git` o `~/.local/state/ai-dev/git` | `gitstore` |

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

---

## Desarrollo y calidad

```sh
gofmt -l .                               # debe no listar nada
go vet ./...
go test ./...
go test -race -timeout 60m ./internal/gitstore ./internal/gitmanager ./internal/app ./cmd/ai-dev
```

La suite combina:
- **Pruebas unitarias** de cada dominio.
- **Fuzzing:** codificación canónica, decodificación del plan, atributos y Conventional Commits.
- **Integración con Git real**, en directorios temporales aislados.
- **Una matriz de fallos** (T110) que inyecta errores antes y después de cada paso duradero del almacén.
- **Pruebas de carrera** (T111) para CAS, locks y cierre terminal.
- **Pruebas estructurales:** fronteras entre paquetes, imposibilidad de saltarse el `MutationPermit` y trazabilidad de FR-001–192 y AC-001–032 hacia archivos y pruebas existentes.
- **Pruebas end-to-end** de la CLI pública por subproceso.

Las pruebas que aplican cambios reales con Git exigen un **filesystem de producción** en el directorio temporal: APFS en macOS, ext4 local en Linux. En tmpfs se saltan, porque el producto lo rechaza correctamente.

Evidencia verificada (2026-11-18), con el mismo código en ambas plataformas:

| Plataforma | Git | Suite | `-race -count=3` |
|---|---|---|---|
| macOS 27 / APFS (arm64) | 2.54.0 | 2322 PASS, 0 FAIL | sin carreras |
| Linux 7.1 / ext4 (loop en VM, Fedora 44, usuario no root) | 2.56.1 | 2322 PASS, 0 FAIL | sin carreras |

Incluye:
- **Recuperación tras un crash:** 92 SIGKILL reales, uno antes y otro después de cada paso duradero.
- **Interrupciones:** 168 interrupciones reales (SIGINT, SIGTERM y SIGHUP) y la salida forzada con una segunda interrupción.
- **Fallos de I/O:** inyección de EIO, ENOSPC y EDQUOT en cada paso.
- **Hooks:** ninguno se ejecuta con Git real, con un control negativo que demuestra que los hooks estaban activos.
- **Git Flow:** `git-flow-next` validado con la herramienta real 2.1.0.

La revisión independiente está en [`specs/008-git-management/review.md`](specs/008-git-management/review.md). El workflow de CI ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)) pasa en GitHub Actions en macOS (Git de Homebrew) y Ubuntu (ext4): gofmt, vet, cross-builds, pruebas, `-race -count=3` y fuzzing. El job `static-analysis` ejecuta govulncheck y staticcheck, y todas las actions están fijadas por SHA de commit.

### Dependencias de terceros

Desde la Feature 012 el binario depende de Bubble Tea v2 y Lip Gloss v2 (22 módulos en total, todos con licencia MIT o BSD). Hasta entonces solo usaba la biblioteca estándar.

- **Versiones fijadas:** `go.mod` y `go.sum` fijan cada módulo con su checksum, y `go mod verify` debe pasar.
- **Regla de los 14 días:** se toma la versión más reciente con al menos 14 días de publicada en la fecha en que se añade o actualiza. Nunca se sube una versión de forma implícita: `go mod tidy` puede intentarlo, así que cada actualización se revisa en el diff de `go.mod`.
- **Vulnerabilidades:** govulncheck corre en CI y una vulnerabilidad alcanzable hace fallar el job.
- **Actualizaciones:** Dependabot propone cada semana las actualizaciones de los módulos Go, 14 días después de su publicación (las de seguridad, sin esa espera). Cada propuesta es un pull request que se revisa como cualquier otro: el diff de `go.mod`, la licencia y los checks.
- **Licencias:** solo MIT, BSD o Apache-2.0, comprobadas en el LICENSE de cada módulo al añadirlo. La lista con fechas y licencias está en [`specs/012-terminal-cockpit/tasks.md`](specs/012-terminal-cockpit/tasks.md).
- **Frontera:** solo `internal/cockpit` importa estas bibliotecas, y un test de frontera le impide importar paquetes de dominio, `os/exec`, `net` o `syscall`, y llamar funciones que escriban.

---

## Proceso de ingeniería

El proyecto sigue **Spec Kit** y una [constitución](.specify/memory/constitution.md) con nueve principios:

1. Specification First
2. Architecture Before Framework
3. Simplicity / YAGNI
4. Testable by Design
5. Security by Design
6. Observability by Design
7. Reproducibility and Automation
8. AI-Assisted Engineering
9. Human Authority

```mermaid
flowchart LR
    s["/speckit-specify<br/>spec.md"] --> c["/speckit-clarify"]
    c --> p["/speckit-plan<br/>plan.md, contracts/,<br/>data-model.md"]
    p --> t["/speckit-tasks<br/>tasks.md"]
    t --> an["/speckit-analyze"]
    an --> im["/speckit-implement"]
    im --> rv["revisión independiente<br/>(Constitución VIII)"]
    rv --> hg{{"Human Gate"}}
```

Un agente nunca registra una aprobación humana en nombre de una persona. Las desviaciones de diseño se anotan como "propuestas, pendientes de aprobación humana" en `tasks.md` y en `contracts/` hasta que el responsable las aprueba. En la Feature 008, el responsable delegó esas decisiones el 2026-11-18, así que quedaron registradas como "aceptadas bajo delegación" después de la revisión independiente, nunca como una aprobación individual suya.

---

## Limitaciones conocidas

- **Plataformas:** solo macOS (APFS) y Linux (ext4 local) son filesystems de producción para Git Management. Windows nativo no está soportado; en Windows se usa WSL2, con el proyecto en el filesystem de Linux. El uso en WSL2 no tiene evidencia propia: se apoya en la de Linux/ext4.
- **Plantillas de guía (007):** solo se garantizan para shells POSIX (sh, dash, bash y zsh, con las opciones probadas). fish y PowerShell no están cubiertos.
- **Evidencia de Linux:** se obtuvo en ext4 montado por loop dentro de una VM, no en un host Linux nativo.
- **Versión mínima de Git (2.45), resuelto:** el job de CI `git-minimum` compila Git 2.45.0 en el runner, desde el tarball oficial con su SHA-256 fijado, y ejecuta con él las suites que usan Git de verdad (VER-01, T132). Ya pasó en verde por primera vez (job 136054532762), así que la versión mínima queda verificada con Git real.
- **Ventana residual de recuperación (REC-06):** si el proceso muere después de crear el commit y antes de instalar el índice, la recuperación usa los comandos de Git (`git read-tree HEAD` o borrar `.git/index.lock`).
- **Claims huérfanos (REC-07):** una autorización cuyo claim quedó huérfano por un crash antes de la intención no se reasigna; hay que emitir una nueva.
- **SIGKILL:** no se puede aplazar; se recupera por la vía de crash.
- **Instrucción `-` en Codex CLI (002, enmienda 1):** si la instrucción es exactamente `-`, Codex CLI lee el prompt de stdin en vez de recibir `-`.
- **Pérdida de energía (DUR-01):** no se simuló a nivel de bloque (T134, cerrada como declinada por el responsable). El orden de fsync y de sincronización de directorios está cubierto por inyección de fallos en cada paso y por SIGKILL en cada paso duradero.
- **Project Initializer (017):** la verificación con toolchains reales (SC-002: la pila por defecto de cada lenguaje compila, pasa sus tests y su lint nada más crearse) la hace el mantenedor y queda registrada en las tareas de la feature; las suites de tests usan solo generadores falsos. El catálogo fija las versiones con las que se verificó, así que puede quedarse atrás frente a versiones nuevas, y `spring init` falla con una versión de Spring Boot que start.spring.io ya no ofrece.
- **Fuera de alcance por diseño:**
  - autenticación de agentes;
  - selección automática, reintentos o encadenamiento de agentes (el modo autónomo de 007 está diferido);
  - orquestación en segundo plano;
  - operaciones Git remotas (push, fetch);
  - commits más allá del inicial;
  - en el cockpit (012): historial de ejecuciones, sesiones autónomas, estado, diff, push o merge de Git, temas y teclas configurables, y la integración con Neovim.

---

## Licencia

ai-dev se distribuye bajo la [Apache License 2.0](LICENSE).

Para contribuir, consulta [CONTRIBUTING.es.md](CONTRIBUTING.es.md). Las vulnerabilidades se reportan de forma privada, como indica [SECURITY.es.md](SECURITY.es.md).
