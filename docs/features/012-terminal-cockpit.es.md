# 012 · Terminal Cockpit

[English](012-terminal-cockpit.md) · **Español**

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
- **Dependencias:** usa Bubble Tea v2.1.1 y Lip Gloss v2.1.0, las primeras dependencias de terceros del proyecto; la política está en [Desarrollo y calidad](../development.es.md#desarrollo-y-calidad).
