# Referencia de comandos

[English](commands.md) · **Español**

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
| `ai-dev workflow guide [--shell posix\|powershell] <feature-id>` | Guía la siguiente acción humana: paso SDD, agente del rol, su disponibilidad y plantillas de comandos para completar, para shells POSIX o PowerShell (por defecto en Windows) | No |
| `ai-dev workflow approve --approver ID [--reason T] <feature-id> <target>` | Registra una aprobación humana y aplica la transición | Sí: `workflow-state.json` |
| `ai-dev workflow abandon --approver ID --reason T <feature-id> abandoned` | Registra un abandono humano | Sí: `workflow-state.json` |
| `ai-dev init [--project-dir PATH]` | Asistente interactivo de Git (requiere TTY) | Solo tras confirmar el digest del plan |
| `ai-dev init inspect` | Inspecciona el proyecto y su repositorio | No |
| `ai-dev init plan … --output FILE` | Genera un plan determinista y lo escribe fuera del proyecto | Solo el archivo del plan |
| `ai-dev init apply --plan FILE --confirm-plan sha256:… --authorization-id UUID …` | Emite o consume una autorización y aplica el plan | Sí: repositorio y configuración |
| `ai-dev init reconcile --plan FILE --authorization-id UUID` | Informe de reconciliación de un intento interrumpido | No |
| `ai-dev git commit validate (--message T \| --file F)` | Valida un mensaje Conventional Commits | No |
| `ai-dev update [--check]` (o `--update`) | Actualiza ai-dev al último release, verificado igual que lo verifica el script de instalación; `--check` solo informa ([019](features/019-self-update.es.md)) | Sí: el archivo de ai-dev instalado; `--check`: nada salvo la caché de update-check |
| `ai-dev version` (o `--version`) | Indica qué build se está ejecutando: versión, commit, Go y plataforma | No |
| `ai-dev help` (o `--help`, `-h`) | Lista todas las órdenes con su descripción | No |
| `ai-dev <comando> --help` (o `-h`, o `ai-dev help <comando>`) | Ayuda de un comando o grupo: uso, argumentos, opciones con sus valores, qué cambia y códigos de salida | No |
| `ai-dev completion bash\|zsh\|powershell` | Escribe un script de autocompletado estático | No |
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

**Aviso de versión nueva.** Tras un comando ejecutado en una terminal con salida de texto, ai-dev puede añadir una línea en la salida de error diciendo que existe un release más nuevo. Consulta el último release como mucho una vez al día, nunca cambia la salida ni el código de salida del comando, y nunca aparece en salida JSON, tuberías, ejecuciones de CI ni en `version`, `help`, `completion` y `update`. `AI_DEV_NO_UPDATE_CHECK=1` lo desactiva ([019](features/019-self-update.es.md#aviso-de-versión-nueva)).

**Lanzadores batch en Windows.** ai-dev nunca pasa tu instrucción por `cmd.exe`. Un agente instalado con npm (un lanzador `.cmd`) se arranca directamente con `node`; cualquier otro lanzador `.cmd` o `.bat` se rechaza con `unsafe_launcher`, salida 1, antes de arrancar nada, y `agents` y `setup` muestran el agente como no disponible con la nota `unsafe_launcher` (`doctor` lo nombra cuando no hay ningún agente disponible). Los generadores de stacks y las herramientas del advisor solo pueden ejecutar un archivo batch si todos los argumentos que pasa ai-dev son inertes para `cmd.exe` ([020](features/020-windows-native.es.md#qué-cambia-en-windows)).

`--help` y `-h` solo se reconocen justo después del comando: `ai-dev agent run claude-code --help` envía `--help` como instrucción, sin mostrar la ayuda.

**Autocompletado.** Los scripts son estáticos: al completar no ejecutan ningún programa ni leen el contenido de ningún archivo. Funcionan en bash 3.2 o posterior (el de macOS), en zsh 5, en Windows PowerShell 5.1 y en PowerShell 7. En zsh también se pueden instalar como `_ai-dev` en un directorio de `fpath`. ai-dev nunca modifica los archivos de inicio del shell:

```sh
# bash (~/.bashrc); eval también funciona en bash 3.2, donde source <(...) no lee nada
eval "$(ai-dev completion bash)"
# zsh (~/.zshrc, después de compinit)
eval "$(ai-dev completion zsh)"
```

```powershell
# PowerShell ($PROFILE)
ai-dev completion powershell | Out-String | Invoke-Expression
```

**Códigos de salida (uniformes):**

| Código | Significado |
|---|---|
| `0` | Resultado positivo: listo, éxito del agente, transición válida, `applied` o `already_applied` |
| `1` | Resultado negativo del dominio: no listo, refusal, fallo del agente, estado indeterminado |
| `2` | Uso incorrecto o fallo interno antes de evaluar |
