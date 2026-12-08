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
4. [Documentación](#documentación)
5. [Licencia](#licencia)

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
| 013 Agent Catalog Expansion | `ai-dev agents`, `ai-dev setup` (ocho agentes) | Implementada |
| 014 Neovim Integration | `ai-dev open`, plugin de Neovim en `nvim/` | Implementada |
| 015 Project Event Watch | `ai-dev watch` | Implementada |
| 016 Agent Extension Advisor | `ai-dev advise`, `advise capabilities`, `advise plan`, `advise apply` | Implementada |
| 017 Project Initializer | `ai-dev new`, `new options`, `new plan`, `new apply` | Implementada; falta la verificación con toolchains reales (SC-002) |
| 018 TUI Multipanel Layout | `ai-dev tui` (paneles numerados, teclas de panel, ratón, command log) | Implementada |
| 019 Self-Update | `ai-dev update` (autoactualización verificada), aviso de versión nueva | Implementada |

Cada feature tiene su especificación, plan, contratos, modelo de datos y tareas en [`specs/`](specs/).

## Instalación y requisitos

- **Go 1.27.4**, solo para compilar desde el código (ver [`go.mod`](go.mod)); instalar desde un release no lo necesita. Las únicas dependencias de terceros son las del cockpit (012), fijadas según la [política de dependencias](docs/development.es.md#dependencias-de-terceros).
- **Plataformas:** macOS y Linux. Las operaciones con estado duradero fallan de forma cerrada (`platform_unsupported`) en Windows nativo (incluido PowerShell), iOS y Android.
- **Windows:** usa ai-dev dentro de **WSL2**, con una distribución Linux y el Git de esa distribución. El proyecto y `HOME` deben estar en el filesystem de Linux (por ejemplo `~/proyectos/…`, que es ext4). Un proyecto en `/mnt/c/…` se monta como `9p` (drvfs) y Git Management lo rechaza (`filesystem_unsupported`), porque no es un filesystem local de producción.
- **Git ≥ 2.45** para Git Management (usa `init --ref-format` y `config --end-of-options`).
  - Instalaciones de Git verificadas: Apple (Xcode o Command Line Tools), `/usr` y Debian/Ubuntu (`/usr/lib/git-core`), `/usr/local` y Homebrew. Con cualquier otra disposición, la inspección se rechaza (`attributes_incompatible`), porque ai-dev no puede evaluar con exactitud la configuración que ese Git lleva compilada.
- Opcionales, según lo que se use: `specify` (Spec Kit) y al menos un agente de programación soportado (ver [002](docs/features/002-coding-agent-execution.es.md#002--coding-agent-execution)).

### Instalar desde un release (sin Go ni Git)

[`scripts/install.sh`](scripts/install.sh) descarga el binario de un release de GitHub y solo necesita `curl`, `tar` y `sha256sum` o `shasum`, que traen macOS y Linux:

```sh
curl -fsSLO https://raw.githubusercontent.com/germanmunozs/ai-dev/main/scripts/install.sh
less install.sh                          # léelo antes de ejecutarlo
sh install.sh                            # último release, en ~/.local/bin
sh install.sh --version v0.7.0           # un release concreto
sh install.sh --prefix /opt/ai-dev/bin   # otro destino
sh install.sh --uninstall                # quita el binario, solo si es ai-dev
```

- Detecta el sistema (macOS o Linux) y la arquitectura (amd64 o arm64), y descarga el archivo de esa plataforma junto con `SHA256SUMS`.
- No instala nada si el checksum no coincide. Si la CLI de GitHub (`gh`) está instalada, verifica además la attestation de procedencia firmada; sin `gh`, avisa de que solo verificó el checksum.
- Comprueba que el binario descargado informa de la versión pedida, y lo instala con un reemplazo atómico.
- Solo acepta releases `vX.Y.Z`; los pre-releases se rechazan.
- No edita archivos de arranque del shell, configuración ni credenciales: si el destino no está en el `PATH`, indica qué añadir.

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
- [Modelo de seguridad](docs/security-model.es.md) y [limitaciones conocidas](docs/known-limitations.es.md).
- [Desarrollo y calidad](docs/development.es.md): comprobaciones, dependencias de terceros, versiones de desarrollo y el proceso de ingeniería.
- [Cómo contribuir](CONTRIBUTING.es.md), [política de seguridad](SECURITY.es.md) y [changelog](CHANGELOG.es.md).
- La especificación, el plan, los contratos, el modelo de datos y las tareas de cada feature están en [`specs/`](specs/).

## Licencia

ai-dev se distribuye bajo la [Apache License 2.0](LICENSE).

Para contribuir, consulta [CONTRIBUTING.es.md](CONTRIBUTING.es.md). Las vulnerabilidades se reportan de forma privada, como indica [SECURITY.es.md](SECURITY.es.md).
