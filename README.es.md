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
3. [Inicio rápido](#inicio-rápido)
4. [Usar el cockpit de terminal](#usar-el-cockpit-de-terminal)
5. [Documentación](#documentación)
6. [Licencia](#licencia)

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
| 008 Git Management | `ai-dev init …`, `ai-dev git commit validate` | Implementada, revisada de forma independiente y con evidencia en macOS/APFS, Linux/ext4 (VM), Windows/NTFS (runners de GitHub, desde v0.9.0) y Git 2.45.0 en CI |
| 009 CLI Help and Version | `ai-dev version`, `ai-dev help` | Implementada |
| 010 Command Help and Shell Completion | `ai-dev <comando> --help`, `ai-dev help <comando>`, `ai-dev completion` | Implementada |
| 011 Agent Detection and Role Configuration | `ai-dev setup`, `ai-dev setup show`, `ai-dev setup apply` | Implementada |
| 012 Terminal Cockpit | `ai-dev tui` | Implementada |
| 013 Agent Catalog Expansion | `ai-dev agents`, `ai-dev setup` (ocho agentes) | Implementada |
| 014 Neovim Integration | `ai-dev open`, plugin de Neovim en `nvim/` | Implementada |
| 015 Project Event Watch | `ai-dev watch` | Implementada |
| 016 Agent Extension Advisor | `ai-dev advise`, `advise capabilities`, `advise plan`, `advise apply` | Implementada |
| 017 Project Initializer | `ai-dev new`, `new options`, `new plan`, `new apply` | Implementada; falta la verificación con toolchains reales (SC-002) |
| 018 TUI Multipanel Layout | `ai-dev tui` (paneles numerados, teclas de panel, ratón, command log) | Implementada |
| 019 Self-Update | `ai-dev update` (autoactualización verificada), aviso de versión nueva | Implementada |
| 020 Native Windows | todos los comandos en Windows, `install.ps1`, `workflow guide --shell`, `completion powershell` | Implementada; Git Management en Windows nativo desde v0.9.0 |

Cada feature tiene su especificación, plan, contratos, modelo de datos y tareas en [`specs/`](specs/).

## Instalación y requisitos

- **Go 1.27.5**, solo para compilar desde el código (ver [`go.mod`](go.mod)); instalar desde un release no lo necesita. Las únicas dependencias de terceros son las del cockpit (012), fijadas según la [política de dependencias](docs/development.es.md#dependencias-de-terceros).
- **Plataformas:** macOS, Linux y Windows (10 22H2 o posterior, 11, Server 2022 o posterior), amd64 y arm64. Las operaciones con estado duradero fallan de forma cerrada (`platform_unsupported`) en otras plataformas, como iOS y Android.
- **Windows:** de forma nativa, desde Windows PowerShell 5.1 o PowerShell 7, en volúmenes NTFS locales ([020](docs/features/020-windows-native.es.md)). Git Management (008) funciona de forma nativa desde v0.9.0, con Git for Windows; antes de v0.9.0, `ai-dev init` se rechaza allí. ai-dev también funciona dentro de **WSL2**, con una distribución Linux y el Git de esa distribución. En WSL2 el proyecto y `HOME` deben estar en el filesystem de Linux (por ejemplo `~/proyectos/…`, que es ext4). Un proyecto en `/mnt/c/…` se monta como `9p` (drvfs) y Git Management lo rechaza (`filesystem_unsupported`), porque no es un filesystem local de producción.
- **Git ≥ 2.45** para Git Management (usa `init --ref-format` y `config --end-of-options`); en Windows, Git for Windows 2.45 o posterior.
  - Instalaciones de Git verificadas: Apple (Xcode o Command Line Tools), `/usr` y Debian/Ubuntu (`/usr/lib/git-core`), `/usr/local` y Homebrew. Con cualquier otra disposición, la inspección se rechaza (`attributes_incompatible`), porque ai-dev no puede evaluar con exactitud la configuración que ese Git lleva compilada.
- Opcionales, según lo que se use: `specify` (Spec Kit) y al menos un agente de programación soportado (ver [002](docs/features/002-coding-agent-execution.es.md#002--coding-agent-execution)).

### Instalar desde un release (sin Go ni Git)

[`scripts/install.sh`](scripts/install.sh) descarga el binario de un release de GitHub y solo necesita `curl`, `tar` y `sha256sum` o `shasum`, que traen macOS y Linux:

```sh
curl -fsSLO https://raw.githubusercontent.com/germanmunozs/ai-dev/main/scripts/install.sh
less install.sh                          # léelo antes de ejecutarlo
sh install.sh                            # último release, en ~/.local/bin
sh install.sh --version v0.8.0           # un release concreto
sh install.sh --prefix /opt/ai-dev/bin   # otro destino
sh install.sh --uninstall                # quita el binario, solo si es ai-dev
```

- Detecta el sistema (macOS o Linux) y la arquitectura (amd64 o arm64), y descarga el archivo de esa plataforma junto con `SHA256SUMS`.
- No instala nada si el checksum no coincide. Si la CLI de GitHub (`gh`) está instalada, verifica además la attestation de procedencia firmada; sin `gh`, avisa de que solo verificó el checksum.
- Comprueba que el binario descargado informa de la versión pedida, y lo instala con un reemplazo atómico.
- Solo acepta releases `vX.Y.Z`; los pre-releases se rechazan.
- No edita archivos de arranque del shell, configuración ni credenciales: si el destino no está en el `PATH`, indica qué añadir.

### Instalar en Windows

[`scripts/install.ps1`](scripts/install.ps1) hace lo mismo desde Windows PowerShell 5.1 o PowerShell 7, sin permisos de administrador y sin cambiar la política de ejecución:

```powershell
Invoke-WebRequest -UseBasicParsing -OutFile install.ps1 https://raw.githubusercontent.com/germanmunozs/ai-dev/main/scripts/install.ps1
notepad install.ps1                                                # léelo antes de ejecutarlo
powershell -ExecutionPolicy Bypass -File install.ps1               # último release, en %LOCALAPPDATA%\Programs\ai-dev
powershell -ExecutionPolicy Bypass -File install.ps1 -Version v0.8.0
powershell -ExecutionPolicy Bypass -File install.ps1 -Prefix D:\tools\ai-dev
powershell -ExecutionPolicy Bypass -File install.ps1 -Uninstall    # quita ai-dev.exe, solo si es ai-dev
```

Verifica el checksum, y la attestation cuando `gh` está instalado, igual que `install.sh`, y no cambia nada fuera del prefijo (ni el `PATH`, ni un perfil, ni el registro). El binario no está firmado con Authenticode, así que SmartScreen puede avisar la primera vez que se ejecuta ([limitaciones conocidas](docs/known-limitations.es.md)).

### Actualizar

```sh
ai-dev update --check   # ¿hay un release más nuevo?
ai-dev update           # lo instala, verificado igual que install.sh
```

Tras un comando en una terminal, ai-dev también avisa cuando existe un release más nuevo, como mucho una vez al día; `AI_DEV_NO_UPDATE_CHECK=1` lo desactiva. Es el único uso de la red del propio ai-dev; ver [019](docs/features/019-self-update.es.md).

### Compilar desde el código

```sh
go build -o ai-dev ./cmd/ai-dev
./ai-dev --version
./ai-dev doctor
```

## Inicio rápido

En un proyecto que usa [Spec Kit](https://github.com/github/spec-kit), con al menos un agente de código compatible instalado:

```sh
ai-dev doctor                                # ¿están listos el entorno y el repositorio?
ai-dev setup                                 # elegir los agentes del proyecto y uno por rol (necesita terminal)
ai-dev workflow guide 001-my-feature         # el siguiente paso SDD, su agente y los comandos a completar
ai-dev agent run claude-code "…"             # ejecutar un agente explícitamente; su éxito no autoriza nada
ai-dev workflow approve --approver you@example.com 001-my-feature specified   # registrar tu decisión
ai-dev tui                                   # o hacerlo todo desde el cockpit de terminal
```

Para empezar un proyecto nuevo, `ai-dev new` lo crea a partir de un stack elegido y después ofrece `ai-dev init` (Git) y `ai-dev setup`. `ai-dev help` lista todos los comandos y `ai-dev <comando> --help` explica uno.

## Usar el cockpit de terminal

`ai-dev tui` abre el cockpit: el proyecto y cada una de sus features de un vistazo, y las acciones habituales de ai-dev sin escribir los comandos. Es una vista y un lanzador, no decide nada: cada acción muestra primero el comando exacto y solo se ejecuta cuando la confirmas, y el cockpit no escribe ningún archivo. Necesita una terminal interactiva de al menos 80×24; desde 100×30 se ven todos los paneles a la vez.

Las capturas son de un proyecto de ejemplo con cuatro features, `shop-api`, en una terminal de 120×36 con ai-dev v0.7.0. La interfaz está en inglés.

### Distribución y teclas

![El cockpit: Status, Features, Environment - Agents, Repository y Advisor a la izquierda; Detail y Command log a la derecha](docs/images/tui/overview.svg)

- **Columna izquierda:** [1] Status, [2] Features, [3] Environment - Agents, [4] Repository y [5] Advisor. **Columna derecha:** [0] Detail, que muestra todo sobre lo que tiene el foco o está seleccionado, y [6] Command log.
- **Foco:** el panel con el foco tiene el borde verde y un `>` antes de su número. Su contenido completo, y sus acciones, están en [0] Detail.
- **Línea inferior:** las teclas del modo actual y, a la derecha, la versión. Cuando hay un release más nuevo, dice además `update vX.Y.Z available: ai-dev update` ([019](docs/features/019-self-update.es.md)).

| Tecla | Efecto |
|---|---|
| `0`–`6`, `Tab` / `Shift-Tab` | dar el foco a un panel, o al siguiente o al anterior |
| `j`/`k` o flechas | mover la selección (en [0] y [6], desplazar) |
| `Enter` | abrir el elemento o elegir la acción |
| `[` / `]` | cambiar de sub-pestaña (Environment, Agents) |
| `/` | filtrar la lista; `Esc` lo borra |
| `:` o `Ctrl-P` | la paleta, con todos los paneles y acciones |
| `?` · `r` · `Esc` · `q` | ayuda · evaluar todo de nuevo · volver · salir |

El ratón da el foco, selecciona y desplaza, pero un clic nunca confirma un comando.

### [1] Status

El panel de arriba a la izquierda resume los otros cinco: si cada uno está `ready` (listo) y su titular (cuántas features hay y en qué estados, si el entorno está listo, cuántas recomendaciones del asesor faltan). `evaluated 10:13:08` es la hora de la última evaluación; `r` evalúa todo de nuevo, y también lo hace el final de cada comando ejecutado desde el cockpit.

### [2] Features y [0] Detail

La vista general de arriba tiene seleccionada `002-shopping-cart`. [2] Features lista cada feature de `specs/` con su estado de workflow (`draft`, `specified`, `planned`, `tasked`, `implemented`, `approved` o `abandoned`; ver [004](docs/features/004-workflow-state.es.md)). Para la feature seleccionada, [0] Detail muestra:

- el siguiente paso SDD (`implement`), el agente del rol (`codex-cli`), si está instalado y de dónde viene esa elección (`project`: el `ai-dev setup` del proyecto);
- las acciones de la feature, cada una marcada como disponible o no: ejecutar el agente del siguiente paso, aprobar, abandonar, y abrir la spec, el plan, las tareas u otro archivo en Neovim ([014](docs/features/014-neovim-integration.es.md));
- la salida de `ai-dev workflow guide`: los comandos para completar el paso a mano, y el recordatorio de que el éxito de un agente no es tu aprobación.

`Enter` sobre una feature pasa a sus acciones; `j`/`k` eligen una y `Enter` la inicia.

### Revisar y confirmar una acción

![La revisión de "Run the agent of the next step", con el comando exacto y el botón Confirm con el foco](docs/images/tui/review.svg)

Todas las acciones siguen los mismos pasos:

1. **Formulario:** el cockpit pide cada valor que necesita el comando, como aquí la instrucción para el agente. Nunca rellena por ti un aprobador, un estado destino, un motivo ni una instrucción.
2. **Revisión:** muestra el comando exacto que va a ejecutar y lo que cambia ("starts the agent; whatever the agent does, under its own sandbox"). Todavía no ha pasado nada.
3. **Confirmación:** `Tab` da el foco a Confirm, y solo `Enter` sobre Confirm ejecuta el comando, en esta misma terminal. `Esc` o Back vuelven sin ejecutar nada.
4. **Resultado:** cuando el comando termina, se muestra su código de salida; `Enter` vuelve al cockpit, que evalúa todo de nuevo.

### [3] Environment - Agents

![La sub-pestaña Environment: el informe de ai-dev doctor, con todas las comprobaciones en PASS](docs/images/tui/environment.svg)

**Environment** es el informe de `ai-dev doctor` ([001](docs/features/001-environment-doctor.es.md)): Git, Spec Kit y los agentes de código instalados, y después las comprobaciones del repositorio (repositorio Git, inicialización de Spec Kit, constitución e integración de Spec Kit de cada agente). Una comprobación que falla viene con su explicación y su remedio.

![La sub-pestaña Agents: los agentes instalados, los elegidos para el proyecto y el agente de cada rol](docs/images/tui/agents.svg)

`]` cambia a **Agents**, que es `ai-dev setup show` ([011](docs/features/011-agent-detection-and-role-configuration.es.md)): cada agente compatible, si está instalado y elegido para el proyecto, y el agente de cada rol (especificación, planificación, implementación, revisión, remediación). Su acción, **Configure agents**, ejecuta `ai-dev setup`.

### [4] Repository

![El panel Repository: la inspección de solo lectura del repositorio Git del proyecto](docs/images/tui/repository.svg)

La inspección de solo lectura del repositorio Git del proyecto, tal como la imprime `ai-dev init inspect` ([008](docs/features/008-git-management.es.md)): el estado del repositorio, la rama y el commit actuales, el índice y el árbol de trabajo, la configuración y el sistema de archivos. Sus acciones son **Initialize repository** (`ai-dev init`, para un proyecto sin Git) y **Validate a commit message** (`ai-dev git commit validate`).

### [5] Advisor

![El panel Advisor: extensiones de agente recomendadas, con su prioridad, motivo y evidencia](docs/images/tui/advisor.svg)

Las recomendaciones de `ai-dev advise` ([016](docs/features/016-agent-extension-advisor.es.md)): extensiones para los agentes del proyecto (hooks, subagentes, skills, servidores MCP y archivos de instrucciones), cada una con su prioridad (`[high]`, `[medium]`, `[low]`), lo que haría (`create`), si está `missing` (falta), `present` (presente) o `unknown` (desconocido), por qué se recomienda, la evidencia y sus advertencias. Sus acciones son **Plan extensions** (escribe un archivo de plan fuera del proyecto), **Apply an extension plan** (después de comprobar su digest) y **Ask an agent for ideas**.

### [6] Command log

![El Command log: dos validaciones de mensajes de commit, con la hora, el comando y el código de salida](docs/images/tui/command-log.svg)

Cada comando ejecutado desde el cockpit en esta sesión: la hora en que terminó, el comando tal como lo mostró su revisión y su código de salida (aquí un mensaje de commit válido, `exit 0`, y `wip`, rechazado con `exit 1`). Guarda las 200 entradas más recientes, solo en memoria.

### Paleta y ayuda

![La paleta: todos los paneles y todas las acciones, cada una con su disponibilidad y el motivo cuando no está disponible](docs/images/tui/palette.svg)

`:` o `Ctrl-P` abre la paleta: todos los paneles a los que saltar y todas las acciones, cada una marcada como disponible o no, con el motivo cuando no lo está. Escribe para filtrarla y pulsa `Enter` para elegir. `?` muestra la ayuda con todas las teclas.

El comportamiento completo, incluida la distribución por debajo de 100×30, las terminales sin color ni Unicode y las señales, está en [012](docs/features/012-terminal-cockpit.es.md) y [018](docs/features/018-tui-multipanel-layout.es.md).

## Documentación

- [Referencia de comandos](docs/commands.es.md): cada comando, qué hace y qué cambia.
- [Arquitectura](docs/architecture.es.md): contexto del sistema, capas y dependencias entre paquetes, estructura del repositorio y persistencia.
- Features:
  - [001 · Environment Doctor](docs/features/001-environment-doctor.es.md)
  - [002 · Coding Agent Execution](docs/features/002-coding-agent-execution.es.md)
  - [003 · Agent Role Selection](docs/features/003-agent-role-selection.es.md)
  - [004 · Workflow State](docs/features/004-workflow-state.es.md)
  - [005 · SDD Workflow](docs/features/005-sdd-workflow.es.md)
  - [006 · Human Gates](docs/features/006-human-gates.es.md)
  - [007 · Workflow Orchestration (modo guiado)](docs/features/007-workflow-orchestration.es.md)
  - [008 · Git Management](docs/features/008-git-management.es.md)
  - [011 · Agent Detection and Role Configuration](docs/features/011-agent-detection-and-role-configuration.es.md)
  - [012 · Terminal Cockpit](docs/features/012-terminal-cockpit.es.md)
  - [014 · Neovim Integration](docs/features/014-neovim-integration.es.md)
  - [015 · Project Event Watch](docs/features/015-project-event-watch.es.md)
  - [016 · Agent Extension Advisor](docs/features/016-agent-extension-advisor.es.md)
  - [017 · Project Initializer](docs/features/017-project-initializer.es.md)
  - [018 · TUI Multipanel Layout](docs/features/018-tui-multipanel-layout.es.md)
  - [019 · Self-Update and New-Version Notice](docs/features/019-self-update.es.md)
  - [020 · Native Windows](docs/features/020-windows-native.es.md)
- [Modelo de seguridad](docs/security-model.es.md) y [limitaciones conocidas](docs/known-limitations.es.md).
- [Desarrollo y calidad](docs/development.es.md): comprobaciones, dependencias de terceros, versiones de desarrollo y el proceso de ingeniería.
- [Cómo contribuir](CONTRIBUTING.es.md), [política de seguridad](SECURITY.es.md) y [changelog](CHANGELOG.es.md).
- La especificación, el plan, los contratos, el modelo de datos y las tareas de cada feature están en [`specs/`](specs/).

## Licencia

ai-dev se distribuye bajo la [Apache License 2.0](LICENSE).

Para contribuir, consulta [CONTRIBUTING.es.md](CONTRIBUTING.es.md). Las vulnerabilidades se reportan de forma privada, como indica [SECURITY.es.md](SECURITY.es.md).
