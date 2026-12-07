# 012 · Terminal Cockpit

[English](012-terminal-cockpit.md) · **Español**

`ai-dev tui` abre un espacio de trabajo de terminal con el estado del proyecto y de cada feature, en paneles numerados (layout de la [018](018-tui-multipanel-layout.es.md)). Desde ahí se pueden lanzar las acciones existentes sin teclear comandos. Necesita una terminal interactiva de al menos 80×24; sin ella se niega y sale con 2. Desde 100×30 se muestran todos los paneles; por debajo, uno a la vez bajo una línea con los números de panel.

| Panel | Muestra exactamente lo que imprime |
|---|---|
| [1] Status | un resumen de los demás paneles y la hora de la última evaluación |
| [2] Features | `ai-dev workflow state` y `ai-dev workflow guide` de cada `specs/*`: nombre y estado, y más columnas mientras quepan |
| [3] Environment - Agents | `ai-dev doctor` y `ai-dev setup show`, como dos sub-pestañas |
| [4] Repository | `ai-dev init inspect` |
| [5] Advisor | `ai-dev advise` (016) |
| [0] Detail | todas las columnas del elemento seleccionado, sus acciones con su disponibilidad, y los formularios, revisiones, paleta y ayuda |
| [6] Command log | los comandos ejecutados en esta sesión, con la hora y su código de salida; solo en memoria |

| Tecla | Efecto |
|---|---|
| `0`–`6` | enfocar ese panel |
| `Tab` / `Shift-Tab` | panel siguiente o anterior |
| `[` / `]` | sub-pestaña anterior o siguiente |
| `j`/`k` o flechas | moverse (en [0] y [6], desplazar) |
| `Enter` | abrir el elemento o elegir la acción |
| `/` | filtrar la lista (`Esc` borra el filtro) |
| `:` o `Ctrl-P` | paleta con todos los paneles y acciones |
| `?` | ayuda |
| `r` | volver a evaluar todo |
| `Esc` | atrás o cerrar |
| `q`, `Ctrl-C` | salir (`q` desde el nivel superior; `Ctrl-C` desde cualquier sitio salvo mientras corre un comando) |
| ratón | un clic enfoca un panel, selecciona una fila o sub-pestaña, o enfoca un botón; la rueda desplaza el panel bajo el puntero. Un clic nunca confirma. Mantén `Shift` para seleccionar texto en la mayoría de terminales |

El panel enfocado se marca con `>` en su título además de con color; sin un locale UTF-8 los bordes y marcas son ASCII.

- **Las acciones son los comandos de siempre:** ejecutar el agente del siguiente paso (`agent run`), aprobar (`workflow approve`), abandonar (`workflow abandon`), configurar agentes (`setup`), inicializar el repositorio (`init`) y validar un mensaje de commit (`git commit validate`). El cockpit pide los valores (nunca rellena aprobador, estado destino, motivo ni instrucción), muestra el comando exacto y solo lo ejecuta tras pulsar `Enter` en el botón Confirm, al que se llega únicamente con `Tab`. Después cede la terminal al comando, muestra su código de salida, espera `Enter` y vuelve a evaluar todo.
- **Sin autoridad propia:** no escribe archivos ni guarda estado. Cada acción deja exactamente la misma evidencia que el comando tecleado, y la salida del agente llega sin cambios (002).
- **Texto inerte:** todo lo que viene de archivos, del entorno o de los comandos se muestra saneado. Las secuencias de escape, OSC (portapapeles, hipervínculos), los controles C0/C1 y los controles bidireccionales aparecen escapados de forma visible y nunca llegan a la terminal.
- **Señales:** `Ctrl-C` dentro de un comando lo interrumpe a él, no al cockpit. La terminal se restaura siempre al salir: 0 con `q` o `Ctrl-C`, 130 con un `SIGINT` externo y 143 con `SIGTERM`.
- **Dependencias:** usa Bubble Tea v2.1.1 y Lip Gloss v2.1.0, las primeras dependencias de terceros del proyecto; la política está en [Desarrollo y calidad](../development.es.md#desarrollo-y-calidad).
