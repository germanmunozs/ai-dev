# 020 · Native Windows

[English](020-windows-native.md) · **Español**

La feature 020 ejecuta ai-dev de forma nativa en Windows, desde Windows PowerShell 5.1 o PowerShell 7, con los mismos comandos, resultados, códigos de motivo, JSON y códigos de salida que en macOS y Linux. Git Management (008) se suma en v0.9.0 ([más abajo](#git-management)).

## Windows soportado

- **Versiones:** Windows 10 22H2 o posterior, Windows 11, Windows Server 2022 o posterior; amd64 y arm64. Windows de 32 bits y Windows on ARM anterior a Windows 11 no están soportados.
- **Shells:** Windows PowerShell 5.1 y PowerShell 7, en la consola clásica o en Windows Terminal. `cmd.exe` no es un shell soportado para las plantillas de la guía.
- **Volúmenes:** las operaciones que guardan estado (Human Gates, la configuración de agentes, la caché de actualización, las salidas de plan, `new` y `advise apply`) solo funcionan en volúmenes NTFS locales de discos fijos. Una carpeta compartida de red, una unidad de red asignada, una unidad `subst` de una ruta de red, `\\wsl$`, una unidad extraíble, FAT, exFAT, ReFS y Dev Drive se rechazan con `filesystem_unsupported`.
- **Git:** Git for Windows 2.45 o posterior, para las comprobaciones del repositorio de `ai-dev doctor` y, desde v0.9.0, Git Management.
- **Evidencia:** cada pull request ejecuta la suite completa en los runners `windows-latest` (Windows Server 2025, amd64) y `windows-11-arm` de GitHub, y el workflow [`windows-evidence`](../../.github/workflows/windows-evidence.yml) ejecuta allí los escenarios de extremo a extremo de [`quickstart.md`](../../specs/020-windows-native/quickstart.md). Windows 10 de escritorio, la consola clásica y Windows Terminal usados a mano no tienen evidencia propia ([limitaciones conocidas](../known-limitations.es.md)).

## Instalar

[`scripts/install.ps1`](../../scripts/install.ps1) es el `install.sh` de Windows. Descárgalo, léelo y ejecútalo sin cambiar la política de ejecución de la máquina:

```powershell
Invoke-WebRequest -UseBasicParsing -OutFile install.ps1 https://raw.githubusercontent.com/germanmunozs/ai-dev/main/scripts/install.ps1
notepad install.ps1                                                # léelo antes de ejecutarlo
powershell -ExecutionPolicy Bypass -File install.ps1               # último release, en %LOCALAPPDATA%\Programs\ai-dev
powershell -ExecutionPolicy Bypass -File install.ps1 -Version v0.8.0
powershell -ExecutionPolicy Bypass -File install.ps1 -Prefix D:\tools\ai-dev
powershell -ExecutionPolicy Bypass -File install.ps1 -Uninstall    # quita ai-dev.exe, solo si es ai-dev
```

- Descarga `ai-dev_vX.Y.Z_windows_<arch>.zip` y `SHA256SUMS`, no instala nada si el checksum no coincide, y verifica la attestation de procedencia firmada cuando la CLI de GitHub (`gh`) está instalada; sin `gh`, avisa de que solo verificó el checksum.
- Comprueba que `ai-dev.exe` informa de la versión pedida, y reemplaza uno instalado aunque se esté ejecutando.
- Solo acepta releases `vX.Y.Z`, no necesita permisos de administrador y no cambia nada fuera del prefijo: ni el `PATH`, ni un perfil, ni el registro. Si el prefijo no está en el `PATH`, muestra el comando que lo añade para tu usuario.
- Códigos de salida: 0 instalado o desinstalado, 1 fallo, 2 uso.

`ai-dev update` funciona en Windows igual que en macOS y Linux ([019](019-self-update.es.md)). Windows no deja borrar un programa en ejecución, así que la actualización aparta el `ai-dev.exe` instalado con el nombre `.ai-dev.old-<aleatorio>.exe`, pone el nuevo en su lugar y, si eso falla, devuelve el antiguo a su sitio. El siguiente arranque de ai-dev borra el archivo antiguo. Si la actualización se mata entre los dos renames, no queda ningún `ai-dev.exe`: renombra el `.ai-dev.old-*.exe` que está a su lado a `ai-dev.exe`, o vuelve a ejecutar `install.ps1`.

## Qué cambia en Windows

- **Las rutas** se muestran con `\`. Los nombres que Windows reserva o altera (`CON`, `NUL`, `COM1`, `LPT1`, un punto o espacio final, `nombre:stream`) se rechazan allí donde ai-dev crea o acepta un nombre, y las rutas se comparan como las compara Windows (sin distinguir mayúsculas, con los nombres cortos resueltos).
- **Las junctions y demás reparse points** se rechazan allí donde se rechaza un enlace simbólico.
- **El estado** vive en `%LOCALAPPDATA%\ai-dev\state`, en directorios que solo pueden abrir tu usuario, SYSTEM y Administradores.
- **Los agentes instalados con npm** (`claude.cmd`, `codex.cmd`, `gemini.cmd`, `opencode.cmd`) se ejecutan sin `cmd.exe`: ai-dev reconoce el lanzador de npm y arranca `node` directamente con el script del agente, así que tu instrucción nunca la interpreta `cmd.exe`. Cualquier otro lanzador `.cmd` o `.bat` se rechaza con `unsafe_launcher`; instala en su lugar el ejecutable nativo del agente. `agents` y `setup` muestran ese agente como no disponible, con la nota `unsafe_launcher`, y `doctor` lo nombra cuando no hay ningún agente disponible.
- **Las plantillas de la guía** son de PowerShell por defecto (`workflow guide --shell powershell`): líneas literales `& 'ai-dev' '…'` que se pegan sin riesgo en Windows PowerShell 5.1 y PowerShell 7; `--shell posix` da las POSIX, para Git Bash o WSL.
- **Autocompletado:** `ai-dev completion powershell | Out-String | Invoke-Expression`, en tu perfil si lo quieres en cada sesión.
- **Interrupciones:** Ctrl-C y Ctrl-Break interrumpen como en POSIX; los procesos que ai-dev arranca se ejecutan en un Job Object, así que cancelar un agente o un generador termina el árbol de procesos que arrancó directamente. El árbol de un generador también termina cuando el generador termina; lo que un agente interactivo deja ejecutándose tras una salida normal sigue ejecutándose, como en POSIX.
- **Neovim:** `ai-dev open` habla con el Neovim padre por su named pipe (`\\.\pipe\…`), solo si el pipe y el proceso de Neovim que lo sirve son tuyos.
- **Vigilar:** `ai-dev watch` usa las notificaciones de cambios de Windows. Mientras se ejecuta, Windows no deja renombrar ni borrar el proyecto vigilado.

## Git Management

Desde v0.9.0, `ai-dev init` y sus subcomandos funcionan en Windows nativo como en macOS y Linux ([008](008-git-management.es.md)): los mismos planes, digests, autorizaciones, registros de auditoría, códigos de motivo, JSON y códigos de salida. Lo propio de Windows:

- **Git:** Git for Windows 2.45 o posterior. `ai-dev` identifica el `git.exe` del `PATH` (el lanzador `cmd\git.exe` de Git for Windows), nunca ejecuta el lanzador, y ejecuta el Git real que hay a su lado (`mingw64`, `ucrt64` o `clangarm64`), cuyos archivos verifica por digest. Cualquier otra build de Git se rechaza.
- **Dónde funciona:** el proyecto y `%LOCALAPPDATA%` en volúmenes NTFS locales de discos fijos; una carpeta de red, una unidad de red mapeada o una unidad `subst` de una ruta de red es `filesystem_unsupported`. El estado vive en `%LOCALAPPDATA%\ai-dev\state\git`, legible solo por ti.
- **Propiedad:** el proyecto y su `.git` deben ser tuyos o, si tu token tiene habilitado el grupo Administradores, de Administradores, como exige la comprobación `safe.directory` de Git for Windows; si no, `dubious_ownership`.
- **Configuración:** la configuración que lee Git for Windows (su `etc\gitconfig`, tu `.gitconfig` global, y `%APPDATA%\Git` o `$HOME\.config\git` según la versión de Git) se evalúa sin ejecutar nada de lo que nombra. Se respeta `core.longpaths`, así que las rutas largas funcionan si lo has activado.
- **Finales de línea:** el instalador de Git for Windows fija `core.autocrlf=true`. Entonces un commit inicial solo se planifica si todos los archivos incluidos son archivos regulares sin ningún byte CR ([008](008-git-management.es.md#commit-inicial-opcional)).

El panel Repository del cockpit muestra la inspección, como en macOS y Linux. Antes de v0.9.0, todos los comandos `ai-dev init` se rechazaban en Windows nativo con `platform_unsupported`, nombrando v0.9.0 y WSL2.

## Volver atrás

- **A un release anterior:** `powershell -ExecutionPolicy Bypass -File install.ps1 -Version vX.Y.Z` (hay archivos de Windows desde v0.8.0).
- **A WSL2:** ai-dev en WSL2 no cambia. Mantén el proyecto en el filesystem de Linux (`~/proyectos/…`); allí Git Management rechaza un proyecto en `/mnt/c/…`. No uses a la vez ai-dev nativo y ai-dev en WSL2 sobre el mismo proyecto: sus locks no se ven entre sí.

La especificación, el plan, la investigación, los contratos y las tareas están en [`specs/020-windows-native/`](../../specs/020-windows-native/).
