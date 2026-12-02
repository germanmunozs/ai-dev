# 002 · Coding Agent Execution

[English](002-coding-agent-execution.md) · **Español**

Es una abstracción neutral respecto al proveedor para descubrir e invocar agentes. Desde la Feature 013 el catálogo tiene ocho agentes, listados siempre en este orden:

| Agente | Ejecutable | Invocación |
|---|---|---|
| `claude-code` | `claude` | `claude --print -- <instruction>` |
| `codex-cli` | `codex` | `codex exec -- <instruction>` |
| `factory-droid` | `droid` | `droid exec -- <instruction>` |
| `gemini-cli` | `gemini` | `gemini --prompt=<instruction>` |
| `kiro-cli` | `kiro-cli` | `kiro-cli chat --no-interactive -- <instruction>` |
| `mistral-vibe` | `vibe` | `vibe --prompt=<instruction>` |
| `opencode` | `opencode` | `opencode run -- <instruction>` |
| `qwen-code` | `qwen` | `qwen --prompt=<instruction>` |

La instrucción va después de `--`, o pegada a la opción del prompt en un solo argumento (`--prompt=<instruction>`) cuando se verificó que el parser del agente lee todo lo que sigue a `=` como valor. Ninguna invocación lleva una opción que relaje aprobaciones, permisos, confianza o sandbox.

**Añadir un agente.** Un agente entra al catálogo solo si cumple los criterios de admisión de la [Feature 013](../../specs/013-agent-catalog/spec.md) (F013-FR-003), con evidencia; el [registro de admisión](../../specs/013-agent-catalog/research.md) lista cada candidato evaluado y por qué entró o no. GitHub Copilot CLI, Amp, Goose, Forge, Grok Build, IBM Bob y DeepSeek Harness quedan fuera porque el nombre de su ejecutable coincide con el de otros programas muy usados (por ejemplo, AWS Copilot CLI también instala `copilot`), así que ai-dev no podría distinguirlos por el nombre; Grok Build e IBM Bob además necesitan opciones que relajan sus aprobaciones.

La instrucción llega como argumento **o** por stdin no interactivo, nunca por ambos a la vez. `ai-dev` no eleva permisos ni salta el sandbox o las aprobaciones del agente. Una instrucción que empieza por `-` nunca se lee como una opción del agente (002, enmienda 1; 013, enmienda A1).

El resultado distingue tres outcomes:
- `agent_succeeded`: el agente terminó con éxito.
- `agent_failed`: el agente se ejecutó y terminó con un resultado no exitoso.
- `execution_failed`: `ai-dev` no pudo lanzarlo o supervisarlo.

```mermaid
sequenceDiagram
    actor U as Operador
    participant A as ai-dev agent run
    participant I as instruction
    participant R as execution.Runner
    participant AD as Invocation (catalog)
    participant L as system.Launcher
    participant P as Proceso del agente

    U->>A: agent run claude-code "…"
    A->>I: Resolve(arg, stdin)
    I-->>A: instrucción (o error de uso → exit 2)
    A->>R: Run(request)
    R->>AD: Command(instruction)
    AD-->>R: ejecutable + argv
    R->>L: Launch (stdio heredado)
    L->>P: start
    P-->>L: exit status
    L-->>R: status
    R->>AD: Classify(exit code)
    AD-->>R: agent_succeeded | agent_failed
    R-->>A: ExecutionReport
    A-->>U: informe + exit 0 / 1
```
