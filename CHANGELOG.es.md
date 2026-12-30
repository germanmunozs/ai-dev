# Changelog

[English](CHANGELOG.md) · **Español**

Todos los cambios relevantes de ai-dev se registran en este archivo.

El formato sigue [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/) y el proyecto usa [Semantic Versioning](https://semver.org/lang/es/). Mientras la versión mayor sea 0, cualquier versión menor puede cambiar la interfaz de la CLI o los formatos JSON.

Este archivo es la traducción de [`CHANGELOG.md`](CHANGELOG.md) y se mantiene en paralelo. Al publicar una versión, la sección `[Unreleased]` de ambos pasa a `[X.Y.Z] - AAAA-MM-DD`. El workflow de release usa la sección de `CHANGELOG.md` como notas del release y falla si no existe.

## [Unreleased]

### Changed

- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.9.1-dev+<commit>` en lugar de `v0.8.1-dev+<commit>`.

### Fixed

- `scripts/install.ps1` ya no deja su directorio temporal sin borrar cuando un archivo suyo está en uso por un momento, por ejemplo por un antivirus: lo reintenta durante unos cinco segundos y, si aun así no puede borrarlo, indica su ruta en la salida de error. El código de salida no cambia.

## [0.9.0] - 2026-12-23

### Added

- Git Management (008) en Windows nativo (020): `ai-dev init` y sus subcomandos (`inspect`, `plan`, `apply`, `reconcile`) funcionan en Windows 10 22H2 o posterior, Windows 11 y Windows Server 2022 o posterior, amd64 y arm64, con Git for Windows 2.45 o posterior, en volúmenes NTFS locales de discos fijos, con los mismos planes, autorizaciones, registros de auditoría, códigos de motivo, JSON y códigos de salida que en macOS y Linux. El estado vive en `%LOCALAPPDATA%\ai-dev\state\git`. ai-dev identifica el lanzador `cmd\git.exe` de Git for Windows sin ejecutarlo, ejecuta el Git real que hay a su lado tras verificarlo por digest y rechaza cualquier otra build de Git. La propiedad se comprueba por SID, como hace `safe.directory` en Git for Windows, y se respeta `core.longpaths`. El panel Repository del cockpit funciona en Windows.

### Changed

- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.8.1-dev+<commit>` en lugar de `v0.7.1-dev+<commit>`.
- `golang.org/x/sys` v0.51.0.
- Bubble Tea v2.3.0 (#144), que trae la dependencia indirecta `bits-and-blooms/bitset`.
- Git Management (008), en todas las plataformas: un `core.autocrlf` efectivo de `true` o `input` ya no rechaza todo commit inicial con `attributes_incompatible`. El commit se planifica si todos los archivos incluidos son archivos regulares sin ningún byte CR, porque entonces Git confirma exactamente los bytes del archivo, y se sigue rechazando en otro caso. El valor es el último que lee Git, como Git lo toma. El instalador de Git for Windows fija `core.autocrlf=true` para todo el sistema.
- Git Management (008): un archivo de plan que nombra una ruta de unidad de Windows (`C:/…`) ahora se decodifica en macOS y Linux y se rechaza más tarde, por el runner o por no coincidir con la raíz de estado, en lugar de al decodificarlo.

### Fixed

- Windows nativo (020): reemplazar un registro podía dejar su nombre ausente durante decenas de milisegundos en NTFS, según lo medido en los runners de GitHub. Un lector podía tomar entonces un registro de Human Gates por ausente, así que `workflow state`, el cockpit y `watch` mostraban Draft durante una lectura. Ahora los lectores esperan el lock del escritor y vuelven a mirar.

## [0.8.0] - 2026-12-15

### Added

- Windows nativo (020): todos los comandos de 001–019 se ejecutan en Windows 10 22H2 o posterior, Windows 11 y Windows Server 2022 o posterior, amd64 y arm64, desde Windows PowerShell 5.1 o PowerShell 7, con los mismos resultados, códigos de motivo, JSON y códigos de salida que en macOS y Linux. El estado vive en `%LOCALAPPDATA%\ai-dev\state`, y las operaciones que guardan estado solo funcionan en volúmenes NTFS locales de discos fijos (`filesystem_unsupported` en los demás). Git Management (008) sigue rechazándose en Windows nativo con `platform_unsupported`, que ahora nombra v0.9.0 y WSL2; `ai-dev git commit validate` funciona.
- `scripts/install.ps1`: instala un release en Windows igual que `install.sh` (checksum, la attestation firmada cuando `gh` está instalado, la versión del binario), por defecto en `%LOCALAPPDATA%\Programs\ai-dev`, sin permisos de administrador y sin cambiar nada fuera del prefijo.
- Archivos de release para Windows: `ai-dev_vX.Y.Z_windows_amd64.zip` y `ai-dev_vX.Y.Z_windows_arm64.zip`, en `SHA256SUMS` y en la attestation de procedencia; `ai-dev update` los usa en Windows.
- `ai-dev workflow guide --shell posix|powershell`: plantillas de PowerShell, seguras de pegar en Windows PowerShell 5.1 y PowerShell 7, por defecto en Windows. Con `--shell powershell` el JSON es `ai-dev.workflow-guide/v2`; con `--shell posix`, el valor por defecto en las demás plataformas, no cambia.
- `ai-dev completion powershell`.

### Changed

- `golang.org/x/sys` es una dependencia directa (v0.50.0), para las llamadas al sistema de Windows; Bubble Tea v2.2.0 y `charmbracelet/x/ansi` v0.12.0.
- Las builds usan Go 1.27.5.
- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.7.1-dev+<commit>` en lugar de `v0.6.1-dev+<commit>`.

### Security

- En Windows, ai-dev nunca pasa una instrucción por `cmd.exe`: el lanzador npm de un agente se evita arrancando `node` con su script, y cualquier otro lanzador batch se rechaza con el nuevo motivo `unsafe_launcher`; los generadores de stacks y las herramientas del advisor solo pueden ejecutar un archivo batch con argumentos a los que `cmd.exe` no da ningún significado.
- Go 1.27.5 corrige GO-2026-7038, GO-2026-7049, GO-2026-7051 y GO-2026-7052 en `encoding/json` y `net/http` de la biblioteca estándar, que govulncheck señaló para Go 1.27.4.

### Fixed

- Human Gates (006): una decisión registrada cuyo `decided_at` no es una fecha-hora RFC 3339 exacta (por ejemplo, una hora de un dígito, `T4:32:07Z`, que el parser de Go acepta) o es el tiempo cero (`0001-01-01T00:00:00Z`) ahora invalida el historial, como cualquier otra entrada mal formada; antes se leía como una decisión. ai-dev nunca escribe esos valores. Lo encontró el fuzzing del nuevo CI de Windows.

## [0.7.0] - 2026-12-07

### Added

- `ai-dev update` (o `ai-dev --update`) reemplaza ai-dev por el último release, verificado igual que lo verifica `scripts/install.sh` (checksum, la attestation firmada si `gh` está instalado, la versión del binario nuevo), con un rename atómico que deja la build anterior ante cualquier fallo o interrupción; `ai-dev update --check` solo informa. Tras un comando en una terminal, y en la línea inferior del cockpit, ai-dev avisa cuando existe un release más nuevo, consultándolo como mucho una vez al día; `AI_DEV_NO_UPDATE_CHECK=1` lo desactiva. Es el primer uso de la red del propio ai-dev, limitado a los releases públicos del proyecto en GitHub (019).

### Changed

- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.6.1-dev+<commit>` en lugar de `v0.5.3-dev+<commit>`.

## [0.6.0] - 2026-12-06

### Added

- `ai-dev new`: los proyectos Python y Django reciben un `.gitignore` con el componente `tests-lint-format`, el que escribe `uv init --vcs git` (Django ignora además `db.sqlite3`), porque el generador se ejecuta sin Git y no escribía ninguno, lo que dejaba sin ignorar los ficheros de `__pycache__`.
- `ai-dev new`: los proyectos Java con Maven y sin framework reciben un `.gitignore` de `target/` con el componente `tests-lint-format`, porque el arquetipo quickstart de Maven no escribe ninguno; `gradle init` y `spring init` escriben el suyo.

### Changed

- `ai-dev tui` muestra paneles numerados (Status, Features, Environment - Agents, Repository, Advisor, un panel de detalle y un command log) en lugar de pestañas; `0`–`6` saltan a un panel, `[`/`]` cambian de sub-pestaña, y el ratón enfoca, selecciona y desplaza pero nunca confirma. Por debajo de 100×30 se muestra un panel a la vez (018).
- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.5.3-dev+<commit>` en lugar de `v0.5.2-dev+<commit>`.

### Fixed

- `ai-dev new`: `make lint` y `make format` fallaban con `Task 'aiDevLint' not found` en los proyectos Java y Kotlin creados con Gradle y sin framework, porque `gradle init` pone el código en el subproyecto `app` y el init script del harness configuraba solo el proyecto raíz. Ahora configura cada proyecto que aplica el plugin de Java o de Kotlin, y busca la configuración de Checkstyle desde la raíz.
- `ai-dev new`: cuando la versión de Python elegida no está instalada y el plan ejecuta `uv add` (Python con `tests-lint-format`, y Django), el aviso `language_version_missing` dice ahora que `new apply` la necesita y nombra `uv python install <versión>`; antes decía que solo la necesitarían los comandos del propio proyecto, y la creación fallaba después con `generator_failed`.

## [0.5.2] - 2026-12-02

### Changed

- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.5.2-dev+<commit>` en lugar de `v0.5.1-dev+<commit>`.
- Las dependencias del cockpit pasan a Bubble Tea v2.1.2, Lip Gloss v2.1.1 y `charmbracelet/x/ansi` v0.11.10, versiones de parche solo con correcciones, publicadas al menos 14 días antes.

### Fixed

- `ai-dev watch` termina con `project_gone` en cuanto nota que el directorio del proyecto se renombró o borró mientras actualizaba los directorios que observa; antes el aviso podía perderse y la eliminación solo se veía en el siguiente heartbeat, hasta 15 segundos después.

## [0.5.1] - 2026-12-02

### Changed

- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.5.1-dev+<commit>` en lugar de `v0.4.1-dev+<commit>`.
- `.gitignore` ignora el binario `ai-dev` que el `go build -o ai-dev ./cmd/ai-dev` del README deja en la raíz del repositorio.
- El README es corto: qué es ai-dev, su estado, la instalación, un inicio rápido y un mapa de la documentación. El resto pasó sin cambios a `docs/`: la referencia de comandos, la arquitectura y la persistencia, un fichero por feature, el modelo de seguridad, las limitaciones conocidas y el desarrollo. Un test mantiene cada documento y su traducción al español en paralelo, y comprueba que todo enlace relativo y ancla de encabezado se resuelve.
- `SECURITY.md` indica la serie 0.5.x como la soportada; seguía diciendo 0.1.x.
- La tabla de estado del README incluye la Feature 013 (Agent Catalog Expansion), que faltaba.

### Fixed

- `ai-dev agent run` ya no ignora las interrupciones mientras espera una entrada estándar que nunca termina, como un pipe que deja abierto el proceso que lo lanzó, aunque la instrucción llegue como argumento: SIGINT o SIGTERM terminan ahora la espera con `execution_failed` y el motivo `instruction read interrupted`.
- `ai-dev agent run` y `ai-dev advise --ask` tratan SIGTERM, y SIGHUP al cerrarse la terminal, como SIGINT: el agente se detiene antes de que ai-dev termine y el resultado es `execution_failed`. Antes, ai-dev terminaba al instante y dejaba el agente en marcha.
- `ai-dev workflow approve` y `ai-dev workflow abandon` dicen por qué se produjo un `persistence_failed`: un aviso en la salida de error, `ai-dev: warning: human gate not persisted: <reason>`, nombra el paso que falló y su error. Antes nada indicaba si había fallado el lock, la lectura, el fichero temporal o el rename.
- `scripts/install.sh`: Ctrl-C o SIGTERM detienen ahora el script, tras borrar su carpeta de descarga; antes seguía con el paso siguiente. Una instalación fallida ya no deja `.ai-dev.new` en el destino, y `--help` funciona también con `curl … | sh`.
- `ai-dev watch` en Linux podía seguir en marcha después de borrarse el directorio del proyecto. Linux no notifica el borrado de un directorio en el que un proceso sigue trabajando, así que `watch` comprueba ahora la identidad del proyecto cada vez que cambia cualquiera de sus entradas, y en cada heartbeat.

## [0.5.0] - 2026-12-01

### Added

- **017 Project Initializer:** `ai-dev new [--project-dir PATH]` crea un proyecto a partir de una pila elegida paso a paso, mediante el generador oficial de cada ecosistema, y añade un arnés desde plantillas integradas. No se escribe nada hasta que se escribe el digest del plan.
  - El catálogo de pilas `stack-catalog/1` (`ai-dev new options`) ofrece Java y Kotlin (sin framework o Spring Boot 4.2.0, con Gradle; Maven para Java), Go, Python (sin framework o Django 6.1.3, con uv) y TypeScript y JavaScript (plantilla vanilla de Vite o React, create-vite 9.4.0, con npm). Cada entrada registra su fuente oficial, la versión verificada y la fecha. Cada paso ofrece solo las opciones compatibles con las anteriores, y una combinación incompatible se rechaza con la regla que rompe.
  - Cuatro componentes del arnés, elegidos por proyecto: tests, linting y formato; un `Makefile` y un workflow de GitHub Actions con las acciones fijadas por commit; el arnés de agentes de las reglas y plantillas de 016; y Spec Kit con una constitución base que pasa `ai-dev doctor`. `make lint` ejecuta un linter, nunca un chequeo de formato. Los manifiestos solo se editan con los comandos propios de cada ecosistema, que el plan muestra, y no se edita ningún archivo de build.
  - `ai-dev new plan … --output FILE` escribe un plan canónico fuera del destino y de su work tree de Git; `ai-dev new apply --plan FILE --confirm-plan sha256:DIGEST` vuelve a planificar las elecciones, ejecuta los generadores en una carpeta de staging oculta junto al destino, verifica su salida, añade el arnés sin sustituir ningún archivo generado y mueve el resultado al destino ausente o vacío con un único rename. Con cualquier otro resultado no llega nada al destino. Solo macOS y Linux.
  - El plan indica, por paso, el uso de la red, el código de terceros y la aceptación automática. Solo se admiten dos: la pregunta de descarga de npm para create-vite, fijado, y la confirmación de carpeta no vacía de Spec Kit en su propia carpeta de staging. Un aviso indica cuándo la versión elegida del lenguaje no parece instalada.
  - Al crear el proyecto, el asistente ofrece `ai-dev init` y `ai-dev setup`, y cada uno se ejecuta solo si se acepta. `ai-dev new` no crea por sí mismo ningún repositorio, no escribe configuración de agentes y no registra estado de Workflow.
  - Los contratos JSON son `ai-dev.new-options/v1`, `ai-dev.new-plan/v1` y `ai-dev.new-result/v1`. Sin dependencias nuevas.

### Changed

- La línea de uso general, la ayuda general y el autocompletado de la shell incluyen `new`.
- `system.Spec` añade `Env`, entradas que se añaden al entorno del proceso padre o lo sustituyen, y `ProcessGroup`, que arranca el proceso en su propio grupo, señala al grupo al cancelar y mata lo que deje al terminar (solo Unix); sus valores cero mantienen el comportamiento actual.
- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.4.1-dev+<commit>` en lugar de `v0.3.1-dev+<commit>`.

## [0.4.0] - 2026-11-28

### Added

- **015 Project Event Watch:** `ai-dev watch [--format text|json] [--feature ID]… [--debounce D] [--heartbeat D] [--environment-interval D] [--once]` observa el proyecto e informa de cada cambio en cuanto ocurre, sin escribir nada.
  - El primer evento es una foto completa cuyos objetos son exactamente el JSON de `workflow state`, `workflow next`, `setup show` y `doctor`. Después, un evento por cada resultado que cambia: estado, artefactos y siguiente paso de un feature, features añadidos y eliminados, configuración de agentes, checks del entorno y heartbeats.
  - Los eventos son NDJSON con el contrato versionado `ai-dev.watch/v1`. Un cambio de estado lleva la decisión registrada de una Human Gate solo si una entrada nueva del historial lleva a ese estado, y nunca el resultado de una Human Gate.
  - Como máximo esperan 1.000 eventos a un cliente que no lee; a partir de ahí llegan `resync_required` y una foto completa nueva.
  - Usa kqueue en macOS e inotify en Linux, con la biblioteca estándar y sin dependencias nuevas; otras plataformas responden `watch_unavailable`. `--once` imprime solo la foto completa en cualquier plataforma.
- **016 Agent Extension Advisor:** `ai-dev advise [--format text|json] [--kind KIND] [--agent ID] [--ask ID]` recomienda hooks, subagentes, skills, servidores MCP y archivos de instrucciones para los agentes del proyecto, sin escribir nada, con la evidencia de cada uno.
  - `ai-dev advise capabilities` muestra la matriz de capacidades de los ocho agentes del catálogo y los cinco tipos, con la ubicación en el proyecto, el formato, la fuente oficial y la versión verificada de cada entrada.
  - Ocho reglas (`advise-rules/1`) con plantillas de tabla cerrada: no copian texto del proyecto ni añaden ninguna opción que relaje los permisos de un agente. Los servidores MCP de terceros citan su fuente oficial y nunca se descargan sin fijar versión ni se aceptan automáticamente. De un remoto de Git solo se deduce el alojamiento; su URL nunca se muestra ni se guarda.
  - `ai-dev advise plan --select ID… --output FILE` escribe un plan canónico fuera del proyecto, con las reglas de ubicación de `init plan --output`; `ai-dev advise apply --plan FILE --confirm-plan sha256:DIGEST` escribe los archivos del plan confirmado de forma atómica por archivo, dentro del proyecto, sin seguir enlaces, nunca en `.git` y sin añadir nada al índice. Los destinos cambiados son `stale`, y un apply interrumpido es `partially_applied` con salida 2. Un plan guarda el directorio de su proyecto y no se aplica en ningún otro, y apply solo escribe un destino si las reglas integradas vuelven a planificar exactamente ese destino para el proyecto.
  - `--ask ID` ejecuta después ese agente, como `agent run`, con una instrucción fija que no contiene texto del proyecto y le pide que no cambie, instale ni ejecute nada.
  - Los contratos JSON son `ai-dev.advise/v1`, `ai-dev.advise-capabilities/v1`, `ai-dev.advise-plan/v1` y `ai-dev.advise-apply/v1`. Sin dependencias nuevas.
  - El cockpit gana una zona Advisor, entre Repository y Help, con acciones de plan, apply y consulta bajo la revisión y la confirmación de siempre; el digest se escribe a mano, nunca se rellena.

### Changed

- La línea de uso general, la ayuda general y el completado de shell incluyen `watch` y, después, `advise`.
- `init plan --output` (008) también rechaza un destino dentro del proyecto o de un directorio de Git escrito con otras mayúsculas y minúsculas en un sistema de archivos que no las distingue, como APFS. La comprobación compara ahora la identidad del directorio además de la ruta.
- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.3.1-dev+<commit>` en lugar de `v0.2.2-dev+<commit>`.
- La ayuda de `setup apply --role` enumera una vez los roles y los agentes (`[values: ROLE: …; AGENT: …]`) en lugar de los 40 pares `ROLE=AGENT`. El completado de shell sigue ofreciendo todos los pares.

## [0.3.0] - 2026-11-25

### Added

- **014 Neovim Integration:**
  - `ai-dev open [--format text|json] [--line N] [--column N] -- <ruta>` abre un archivo del proyecto en una línea en Neovim: en el Neovim padre cuando se ejecuta en una de sus terminales (`$NVIM`), si no en primer plano. Rechaza rutas absolutas, rutas fuera del proyecto y lo que no sea un archivo regular, y un `$NVIM` que no sea un socket local del usuario que responda como Neovim 0.11.7 o posterior, sin alternativa. Su informe JSON es `ai-dev.open/v1`.
  - Las acciones de feature del cockpit añaden "Open spec", "Open plan", "Open tasks" y "Open file…", que ejecutan `ai-dev open` tras la revisión y confirmación de siempre; las acciones existentes no cambian.
  - Un plugin de Neovim en `nvim/`, instalable con lazy.nvim, con un preset opcional de LazyVim bajo `<leader>i`. Muestra features, entorno y agentes a partir del JSON de ai-dev, pregunta a un agente sobre un archivo o una selección con una referencia (ruta, rango de líneas y SHA-256) y el texto solo si se elige, y ejecuta next, approve, abandon y el cockpit en una terminal de Neovim, cada uno tras una vista previa y una confirmación explícita. Necesita Neovim 0.11.7 o posterior y ai-dev v0.3.0 o posterior.

### Changed

- El uso general, la ayuda general y el completado de shell incluyen `open`.
- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.2.2-dev+<commit>` en lugar de `v0.2.1-dev+<commit>`.

## [0.2.1] - 2026-11-23

### Changed

- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.2.1-dev+<commit>` en lugar de `v0.1.2-dev+<commit>`.
- Lip Gloss actualizado de v2.0.6 a v2.1.0 (publicado el 2026-11-09, bajo la regla de 14 días).

## [0.2.0] - 2026-11-23

### Added

- **013 Agent Catalog Expansion:** seis agentes de programación más se pueden detectar, configurar para un rol y ejecutar con `ai-dev agent run`: Factory Droid (`factory-droid`), Gemini CLI (`gemini-cli`), Kiro CLI (`kiro-cli`), Mistral Vibe (`mistral-vibe`), OpenCode (`opencode`) y Qwen Code (`qwen-code`). Cada uno cumplió unos criterios de admisión publicados, con evidencia. ai-dev invoca cada uno en su propio modo no interactivo, sin que la instrucción pueda leerse nunca como una opción y sin ninguna opción que relaje sus aprobaciones, permisos o sandbox. El registro de admisión, con cada candidato evaluado, está en `specs/013-agent-catalog/research.md`.

### Changed

- `ai-dev doctor` tiene ocho checks: `claude-code-tool` y `codex-cli-tool` se sustituyen por `coding-agent-tool`, que pasa cuando hay cualquier agente soportado instalado y los nombra (`Coding agent: claude-code, gemini-cli`). Los programas que leen el informe JSON de doctor por identificador de check deben usar el nuevo.
- `ai-dev agents`, `setup show`, el asistente de setup, la ayuda, el autocompletado y el cockpit listan los ocho agentes.
- `scripts/install-dev.sh` marca las versiones de desarrollo como `v0.1.2-dev+<commit>` en lugar de `v0.1.0-dev+<commit>`.

## [0.1.1] - 2026-11-22

### Changed

- La documentación pública (README, CHANGELOG, CONTRIBUTING y SECURITY) está en inglés y en español. El inglés queda en los archivos de siempre y el español pasa a `*.es.md`.

### Fixed

- `scripts/install.sh` fallaba en macOS con un locale UTF-8 (`arch…: unbound variable`): el `sh` de macOS leía el carácter `…` como parte del nombre de la variable.
- Los binarios de un release informaban `modified` en `ai-dev version` porque los archivos ya generados en `dist/` contaban como cambios sin commit; `dist/` queda ignorado.

## [0.1.0] - 2026-11-22

Primera versión.

### Added

- **001 Environment Doctor:** `ai-dev doctor` comprueba con nueve checks si el entorno (Git, Spec Kit, Claude Code y Codex CLI) y el repositorio (Spec Kit, constitución e integraciones) están listos.
- **002 Coding Agent Execution:** `ai-dev agents` lista los agentes soportados y `ai-dev agent run` ejecuta uno (Claude Code o Codex CLI) con una instrucción explícita, sin elevar permisos ni saltarse su sandbox.
- **003 Agent Role Selection:** `ai-dev agent select` elige el agente adecuado para cada rol del proceso SDD.
- **004 Workflow State:** `ai-dev workflow state` y `ai-dev workflow transition` evalúan el estado del ciclo de vida de una feature y la validez de una transición, sin mutar nada.
- **005 SDD Workflow:** `ai-dev workflow next` recomienda la siguiente actividad SDD (solo lectura).
- **006 Human Gates:** `ai-dev workflow approve` y `ai-dev workflow abandon` registran decisiones humanas explícitas en `workflow-state.json`, con escritura atómica y bloqueo.
- **007 Workflow Orchestration (modo guiado):** `ai-dev workflow guide` muestra el siguiente paso con plantillas de comandos que se pueden pegar en un shell sin riesgo. El modo autónomo queda diferido.
- **008 Git Management:** `ai-dev init` inspecciona, planifica, aplica y reconcilia la inicialización supervisada de un repositorio Git, con autorización explícita, auditoría duradera y recuperación tras crash; `ai-dev git commit validate` valida mensajes Conventional Commits.
- **009 CLI Help and Version:** `ai-dev help`, `ai-dev --help` y `-h` listan los comandos; `ai-dev version` y `--version` informan de la versión, el commit, la versión de Go y la plataforma, en texto o JSON (`ai-dev.version/v1`).
- **010 Command Help and Shell Completion:** `ai-dev <comando> --help`, `-h` y `ai-dev help <comando>` muestran la ayuda de un comando o grupo (uso, argumentos, opciones, qué cambia y códigos de salida); `ai-dev completion bash|zsh` escribe un script de autocompletado estático.
- **011 Agent Detection and Role Configuration:** `ai-dev setup` (asistente), `ai-dev setup show` y `ai-dev setup apply` detectan los agentes del catálogo, eligen con cuáles trabaja el proyecto y asignan uno a cada rol en `.ai-dev/agents.json`; `agent select` y `workflow guide` usan esa asignación e informan su origen (`source`).
- **012 Terminal Cockpit:** `ai-dev tui` abre un cockpit de terminal manejado con el teclado. Muestra el estado de cada feature con el texto de `workflow state` y `workflow guide`, el de `doctor`, `setup show` e `init inspect`, y lanza las acciones existentes (`agent run`, `workflow approve`, `workflow abandon`, `setup`, `init`, `git commit validate`) cediendo la terminal al comando, siempre tras revisar el comando exacto y confirmarlo. Todo el texto no confiable se muestra saneado y la terminal se restaura en cualquier salida.
- Primeras dependencias de terceros: Bubble Tea v2.1.1 y Lip Gloss v2.0.6, fijadas con la regla de los 14 días y revisadas por govulncheck.
- `scripts/install.sh` instala ai-dev desde un release de GitHub sin Go ni Git: verifica `SHA256SUMS` y, si `gh` está instalado, la attestation de procedencia, y solo acepta releases `vX.Y.Z`.
- `scripts/install-dev.sh` compila e instala una versión de desarrollo (`v0.1.0-dev+<commit>`) para pruebas manuales, y crea un proyecto sandbox con agentes falsos.
- Releases con archivos para macOS y Linux (amd64 y arm64), `SHA256SUMS` y una attestation de procedencia SLSA firmada para cada archivo.

[Unreleased]: https://github.com/germanmunozs/ai-dev/compare/v0.8.0...dev
[0.8.0]: https://github.com/germanmunozs/ai-dev/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/germanmunozs/ai-dev/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/germanmunozs/ai-dev/compare/v0.5.2...v0.6.0
[0.5.2]: https://github.com/germanmunozs/ai-dev/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/germanmunozs/ai-dev/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/germanmunozs/ai-dev/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/germanmunozs/ai-dev/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/germanmunozs/ai-dev/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/germanmunozs/ai-dev/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/germanmunozs/ai-dev/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/germanmunozs/ai-dev/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/germanmunozs/ai-dev/releases/tag/v0.1.0
