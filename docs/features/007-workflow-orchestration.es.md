# 007 · Workflow Orchestration (modo guiado)

[English](007-workflow-orchestration.md) · **Español**

`ai-dev workflow guide` responde, para una feature, a la pregunta "¿qué hago ahora?". Reúne en un solo informe de solo lectura:
- el paso SDD de 005 (resultado, estado, actividad y rol), idéntico al de `workflow next`;
- el agente que corresponde a ese rol según 003 y su disponibilidad (`available`, `unavailable` o `inconsistent`);
- las plantillas de las siguientes acciones humanas (`agent select`, `agent run`, `workflow transition`, `workflow approve`), o `workflow state` si la feature es terminal;
- una declaración fija: las acciones son opciones para el humano, no autorización. Ejecutar un agente o una revisión no es aprobar.

No ejecuta ninguna plantilla, no lanza procesos, no escribe nada y no lee stdin. Sus códigos de salida son los de `workflow next`. El JSON lleva `schema_version: "ai-dev.workflow-guide/v1"`. Con `--shell powershell`, el valor por defecto en Windows, las plantillas son de PowerShell y el JSON es `ai-dev.workflow-guide/v2`, que añade `"shell": "powershell"` ([020](020-windows-native.es.md)); las plantillas POSIX de abajo son las de `--shell posix`, el valor por defecto en las demás plataformas.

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
