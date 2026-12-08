# 018 · TUI Multipanel Layout

[English](018-tui-multipanel-layout.md) · **Español**

La feature 018 redibuja el cockpit de la [012](012-terminal-cockpit.es.md) en paneles numerados con borde, de modo que las features, el entorno, los agentes, el repositorio y el advisor del proyecto se ven a la vez, con el detalle de la selección al lado. No añade ningún hecho, acción ni autoridad: todas las vistas, acciones, revisiones y confirmaciones de la 012 siguen igual.

- **Layout:** desde 100×30, la columna izquierda apila [1] Status, [2] Features, [3] Environment - Agents, [4] Repository y [5] Advisor; a la derecha, [0] Detail sobre [6] Command log; abajo, las teclas del modo actual y la versión, seguida de `update vX.Y.Z available: ai-dev update` cuando existe un release más nuevo ([019](019-self-update.es.md#aviso-de-versión-nueva)). Entre 80×24 y 100×30, un panel a la vez, elegido con las mismas teclas; por debajo de 80×24, el aviso de tamaño de la 012.
- **Teclas:** `0`–`6` enfocan un panel, `[`/`]` cambian entre las sub-pestañas Environment y Agents, y todas las teclas de la 012 conservan su significado. En un filtro, un formulario o la paleta, los dígitos y corchetes son texto.
- **Ratón:** un clic enfoca o selecciona, y la rueda desplaza. Un clic en Confirm solo lo enfoca: un comando se ejecuta únicamente tras `Enter` sobre el Confirm enfocado. El ratón deja de reportarse mientras corre un comando y al salir del cockpit.
- **Command log:** cada comando ejecutado en la sesión, con la hora en que terminó, el comando tal como lo mostró su revisión y su código de salida, o que no se pudo lanzar. Guarda las 200 entradas más recientes y nunca se escribe en ningún sitio.
- **Sin color ni Unicode:** el foco también es un `>` en el título, cada estado es una palabra, y sin un locale UTF-8 los bordes son ASCII.

La especificación, el plan, el contrato y las tareas están en [`specs/018-tui-multipanel-layout/`](../../specs/018-tui-multipanel-layout/).
