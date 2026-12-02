# 004 · Workflow State

[English](004-workflow-state.md) · **Español**

Representa el estado del ciclo de vida de una feature. El registro vive en `specs/<feature-id>/workflow-state.json`; si no existe, el estado es `draft`. Los comandos `state` y `transition` **solo leen**: `transition` evalúa si un cambio es válido, pero no lo aplica.

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> specified
    specified --> planned
    planned --> tasked
    tasked --> implemented
    implemented --> approved
    draft --> abandoned
    specified --> abandoned
    planned --> abandoned
    tasked --> abandoned
    implemented --> abandoned
    approved --> [*]
    abandoned --> [*]
```

`approved` y `abandoned` son terminales.

Outcomes posibles:
- `state_reported`: se informó el estado actual.
- `feature_unknown`: la feature no existe.
- `state_invalid`: el registro de estado no es válido.
- `transition_valid` y `transition_invalid`: la transición pedida está o no permitida por las reglas.
- `target_unsupported`: el estado destino no es uno de los canónicos.
