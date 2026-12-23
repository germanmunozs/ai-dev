# Limitaciones conocidas

[English](known-limitations.md) · **Español**

- **Plataformas:** macOS (APFS), Linux (ext4 local) y, desde v0.9.0, Windows (NTFS local en un disco fijo) son los filesystems de producción para Git Management. El uso en WSL2, con el proyecto en el filesystem de Linux, no tiene evidencia propia: se apoya en la de Linux/ext4.
- **Git Management en Windows (008, 020):**
  - *Git:* solo Git for Windows 2.45 o posterior, con la estructura de su instalador o de PortableGit (el lanzador `cmd\git.exe` y el Git de `mingw64`, `ucrt64` o `clangarm64`, verificado por digest). Cualquier otra build de Git se rechaza (`attributes_incompatible`: la estructura de la toolchain no es una instalación verificada).
  - *Finales de línea:* el instalador de Git for Windows fija `core.autocrlf=true` para todo el sistema. Con un `core.autocrlf` efectivo de `true` o `input`, un commit inicial solo se planifica si todos los archivos incluidos son archivos regulares sin ningún byte CR; si no, `attributes_incompatible`. Esta regla se aplica en todas las plataformas.
  - *Evidencia:* de los runners `windows-latest` y `windows-11-arm` de GitHub, con Git 2.45.0, 2.46.0 y el Git de los runners; la comprobación de propiedad como usuario estándar solo corre en `windows-latest`.
- **Plantillas de guía (007, 020):** solo se garantizan para shells POSIX (sh, dash, bash y zsh, con las opciones probadas) y PowerShell (Windows PowerShell 5.1 y PowerShell 7). fish y `cmd.exe` no están cubiertos.
- **Windows nativo (020):**
  - *Evidencia:* de los runners `windows-latest` (Windows Server 2025) y `windows-11-arm` de GitHub, donde la consola se maneja a través de una pseudoconsola. Windows 10 22H2 de escritorio, la consola clásica y Windows Terminal usados a mano, y el ratón en el cockpit, no tienen evidencia propia.
  - *Binario sin firmar:* `ai-dev.exe` no está firmado con Authenticode; SmartScreen o un antivirus pueden avisar o bloquearlo la primera vez. La verificación son el checksum y la attestation de procedencia firmada.
  - *Ventana de durabilidad (R-03):* un reemplazo se escribe, se vuelca a disco y se renombra de forma atómica, pero Windows no ofrece una forma sin privilegios de volcar el propio rename, así que tras una pérdida de energía justo después de una escritura puede volver el contenido completo anterior. Nunca aparece un archivo parcial.
  - *Volúmenes:* solo NTFS local en discos fijos; ReFS y Dev Drive se rechazan (`filesystem_unsupported`) hasta que haya evidencia para ellos.
  - *Vigilar:* mientras `ai-dev watch` se ejecuta, Windows no deja renombrar ni borrar el proyecto vigilado.
  - *Locks entre usuarios y entornos:* el lock de las Human Gates vive en `%LOCALAPPDATA%`, así que dos usuarios de Windows, o ai-dev nativo y ai-dev en WSL2 sobre el mismo proyecto de `/mnt/c`, no se excluyen entre sí.
  - *Lanzadores de agentes:* solo se reconocen los lanzadores de npm 7 y posteriores; uno anterior, un lanzador local del proyecto en `node_modules\.bin` y cualquier otro archivo batch se rechazan (`unsafe_launcher`). Instala los agentes de forma global, o usa su ejecutable nativo.
  - *Tras `ai-dev update`:* la build reemplazada queda como `.ai-dev.old-<aleatorio>.exe` junto a `ai-dev.exe` hasta el siguiente arranque de ai-dev. Si la actualización o `install.ps1` se matan entre sus dos renames, no queda ningún `ai-dev.exe`; renombra el `.ai-dev.old-*.exe` a `ai-dev.exe`, o vuelve a ejecutar `install.ps1`.
- **Evidencia de Linux:** se obtuvo en ext4 montado por loop dentro de una VM, no en un host Linux nativo.
- **Versión mínima de Git (2.45), resuelto:** el job de CI `git-minimum` compila Git 2.45.0 en el runner, desde el tarball oficial con su SHA-256 fijado, y ejecuta con él las suites que usan Git de verdad (VER-01, T132). Ya pasó en verde por primera vez (job 136054532762), así que la versión mínima queda verificada con Git real.
- **Ventana residual de recuperación (REC-06):** si el proceso muere después de crear el commit y antes de instalar el índice, la recuperación usa los comandos de Git (`git read-tree HEAD` o borrar `.git/index.lock`).
- **Claims huérfanos (REC-07):** una autorización cuyo claim quedó huérfano por un crash antes de la intención no se reasigna; hay que emitir una nueva.
- **Ratón en el cockpit (018):** mientras `ai-dev tui` recibe el ratón, la mayoría de terminales solo seleccionan texto manteniendo `Shift`.
- **Self-update sin `gh` (019):** sin la CLI de GitHub, `ai-dev update` verifica el archivo contra el `SHA256SUMS` del release, descargado por HTTPS del mismo release, pero no la procedencia firmada, igual que `scripts/install.sh`.
- **SIGKILL durante `ai-dev update` (019):** puede quedar un archivo preparado `.ai-dev.update-*` junto al ai-dev instalado; la siguiente actualización lo borra cuando tiene más de una hora. El archivo instalado nunca queda a medias.
- **Instalado con un gestor de paquetes (019):** ai-dev no lo detecta; `ai-dev update` reemplaza el archivo en su sitio como cualquier otro, así que en ese caso es mejor usar la actualización del propio gestor.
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
  - en Windows (020): plantillas de `cmd.exe`, firma Authenticode, paquetes de winget y Scoop, y Windows de 32 bits;
  - en el cockpit (012, 018): un historial de ejecuciones que se conserve entre sesiones (el command log dura una sesión), sesiones autónomas, estado, diff, push o merge de Git, temas y teclas configurables, y la integración con Neovim.
