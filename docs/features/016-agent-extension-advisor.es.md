# 016 · Agent Extension Advisor

[English](016-agent-extension-advisor.md) · **Español**

**`ai-dev advise [--format text|json] [--kind KIND] [--agent ID] [--ask ID]`** lee el proyecto y recomienda extensiones para sus agentes de programación: hooks, subagentes, skills, servidores MCP y archivos de instrucciones. Cada recomendación nombra las señales que la activaron (un archivo y una línea, un manifiesto, el alojamiento de Git), su prioridad y si está `missing`, `present` o `unknown`. Los agentes son los de la configuración del proyecto (011) o la asignación integrada (claude-code y codex-cli); `--agent` nombra un agente del catálogo, diga lo que diga la configuración. El contrato completo está en [`specs/016-agent-extension-advisor/contracts/advise.md`](../../specs/016-agent-extension-advisor/contracts/advise.md).

- **Matriz de capacidades (`advise capabilities`):** para cada uno de los ocho agentes del catálogo y cada tipo, si es `supported`, `unsupported` o `unverified`, la ubicación en el proyecto y el formato que lee el agente, la fuente oficial y la versión del agente con la que se verificó. Todos los agentes admiten skills y archivos de instrucciones. Hay dos excepciones: OpenCode no tiene hook de proyecto en su configuración, y la configuración MCP de Mistral Vibe está sin verificar. Los formatos que ai-dev no puede leer de forma estricta con la biblioteca estándar (TOML, JSONC) dejan el inventario en `unknown`, y se rechaza añadir entradas a esos archivos.
- **Las ocho reglas (`advise-rules/1`):**

  | Regla | Tipo | Cuándo | Prioridad |
  |---|---|---|---|
  | `guard-authority-files` | hook | siempre: rechaza las herramientas de edición del agente sobre `workflow-state.json`, `.ai-dev/agents.json` y `.ai-dev/config.json` | alta |
  | `review-subagent` | subagent | la constitución dice "cross-agent review" | alta |
  | `format-on-edit` | hook | un proyecto Go, Rust, Ruff o Prettier: ejecuta el formateador tras cada edición | media |
  | `tests-skill` | skill | un proyecto Go, Rust o Node: indica al agente que ejecute los tests antes de dar el trabajo por terminado | media |
  | `speckit-skills` | skill | el proyecto usa Spec Kit: adoptar la integración propia de Spec Kit, que ai-dev no instala | media |
  | `instructions-file` | instructions | siempre: el flujo de ai-dev, que las Human Gates son del desarrollador, y los comandos de formato y de tests | media |
  | `commit-message-skill` | skill | un repositorio Git: comprobar cada mensaje con `ai-dev git commit validate` | baja |
  | `hosting-mcp` | mcp-server | el remoto está en GitHub: el servidor MCP remoto de GitHub, para los agentes que lo admiten; GitLab y Bitbucket solo reciben un consejo | baja |

  Las plantillas solo aceptan parámetros cerrados, no copian texto del proyecto y no añaden ninguna opción que relaje los permisos de un agente. El servidor de GitHub es el oficial alojado, con su fuente citada; no se descarga nada sin fijar versión y nada se acepta automáticamente. De la URL de un remoto solo se deduce el alojamiento (`github`, `gitlab`, `bitbucket` u `other`): la URL y cualquier credencial que lleve nunca se muestran ni se guardan.
- **Plan y apply:** `advise plan --select REGLA/AGENTE … --output FILE` escribe un plan canónico fuera del proyecto, con las mismas reglas de ubicación que `init plan --output` (`unsafe_output_path`, `output_exists`). Contiene el contenido completo de cada archivo, lo que ejecuta cada uno, las variables que hay que definir y su digest. `advise apply --plan FILE --confirm-plan sha256:DIGEST` comprueba el plan y el digest, valida todos los destinos antes de escribir ninguno, y escribe cada archivo de forma atómica sin seguir enlaces simbólicos, nunca dentro de `.git`, y sin añadir nada al índice. Un destino que cambió desde el plan es `stale`; volver a aplicar solo completa los destinos que siguen en su estado planificado. Un plan solo se aplica en el directorio donde se hizo (`project_mismatch`), y antes de escribir apply vuelve a planificar la selección: un destino que las reglas integradas no producirían ahora para el proyecto es `stale` con `not_reproduced`, así que un archivo de plan de otra procedencia no puede escribir nada distinto.

  | Resultado | Código de salida |
  |---|---|
  | `report_produced`, `plan_written`, `applied`, `already_applied`, `partially_applied` (completado) | 0 |
  | `configuration_invalid`; `selection_refused`; `digest_mismatch`, `plan_modified`, `plan_invalid`, `project_mismatch`, `stale`, `unsafe_target`, `platform_unsupported`; un agente de `--ask` que falla | 1 |
  | error de uso; `output_exists`, `unsafe_output_path`, `output_failed`; `partially_applied` interrumpido por un fallo de escritura; `write_failed` antes de escribir ningún archivo | 2 |

- **Qué envía `--ask`:** después del informe, `--ask ID` ejecuta ese agente con la misma ejecución que `agent run`, con una instrucción fija que no contiene texto del proyecto: sugerir extensiones para este repositorio, sin cambiar, instalar ni ejecutar nada. Su respuesta va tras la línea "Agent opinion (…): suggestions only, not evidence; ai-dev does not check what the agent does." `--ask` solo funciona con `--format text`.
- **Confianza y permisos:** un hook o una entrada MCP creados se ejecutan con tus permisos, cada vez que el agente los activa. Lee el plan antes de confirmar su digest. El hook de los archivos de autoridad protege las herramientas de edición del agente; no es una garantía y no cubre los comandos de shell que ejecute el agente. Un agente consultado con `--ask` actúa bajo su propio sandbox; ai-dev no comprueba lo que hace.
- **En el cockpit:** la zona Advisor, entre Repository y Help, muestra el mismo informe. Sus acciones planifican, aplican y consultan tras la revisión y la confirmación de siempre; el digest se escribe a mano, nunca se rellena.
