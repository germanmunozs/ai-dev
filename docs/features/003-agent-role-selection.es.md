# 003 · Agent Role Selection

[English](003-agent-role-selection.md) · **Español**

Dado un rol de desarrollo explícito, determina qué agente usar e informa de ello. La selección es determinista y de solo lectura: **no ejecuta, lanza, autentica ni reconfigura ningún agente**. La tabla siguiente es la asignación fija (`source=built_in`); un proyecto puede sustituirla con su configuración de la [Feature 011](011-agent-detection-and-role-configuration.es.md#011--agent-detection-and-role-configuration) (`source=project`).

```mermaid
flowchart LR
    spec["specification"] --> CC["claude-code"]
    plan["planning"] --> CC
    review["review"] --> CC
    impl["implementation"] --> CX["codex-cli"]
    rem["remediation"] --> CX
```

Outcomes posibles:
- `role_selected`: el rol es válido y su agente está disponible.
- `role_unsupported`: el rol no es uno de los cinco canónicos.
- `agent_unavailable`: el agente que corresponde al rol no está disponible localmente.
- `selection_inconsistent`: el resultado no supera la validación contra la política fija.
- `configuration_invalid`: la configuración del proyecto (`.ai-dev/agents.json`) no es válida; no se nombra ningún agente ni se vuelve a la asignación fija.
