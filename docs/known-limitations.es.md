# Limitaciones conocidas

[English](known-limitations.md) · **Español**

- **Plataformas:** solo macOS (APFS) y Linux (ext4 local) son filesystems de producción para Git Management. Windows nativo no está soportado; en Windows se usa WSL2, con el proyecto en el filesystem de Linux. El uso en WSL2 no tiene evidencia propia: se apoya en la de Linux/ext4.
- **Plantillas de guía (007):** solo se garantizan para shells POSIX (sh, dash, bash y zsh, con las opciones probadas). fish y PowerShell no están cubiertos.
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
  - en el cockpit (012, 018): un historial de ejecuciones que se conserve entre sesiones (el command log dura una sesión), sesiones autónomas, estado, diff, push o merge de Git, temas y teclas configurables, y la integración con Neovim.
