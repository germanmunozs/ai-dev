# 006 · Human Gates

[English](006-human-gates.md) · **Español**

Es la única vía de escritura del Workflow State. Una decisión humana explícita (`approve` o `abandon`) se valida contra las reglas de 004 y los artefactos de 005, y se persiste junto con su evidencia en un **único reemplazo atómico** del registro. La evidencia es feature, decisión, aprobador, origen, destino, fecha y motivo.

La aprobación nunca se infiere de comandos anteriores, del éxito de un agente, de los artefactos generados ni del estado actual. El abandono exige `--reason` y el destino `abandoned`.

```mermaid
sequenceDiagram
    actor H as Humano (--approver)
    participant C as workflow approve/abandon
    participant G as gate.Evaluate
    participant W as workflow (004)
    participant S as gatestore

    H->>C: approve --approver ana 008 planned
    C->>G: decisión + evidencia
    G->>W: estado actual y regla de transición
    W-->>G: specified → planned permitido
    G->>G: artefactos requeridos presentes
    G->>S: Commit(feature, estado esperado, evidencia)
    S->>S: flock exclusivo del directorio
    S->>S: relee el estado (CAS sobre el esperado)
    S->>S: temp 0600 → fsync → rename → fsync dir
    S-->>G: committed
    G-->>C: transition_applied
    C-->>H: informe + exit 0
```

Outcomes posibles:
- `transition_applied`: la transición se aplicó y quedó registrada.
- `artifacts_missing`: faltan los artefactos que exige el estado destino.
- `state_conflict`: el estado cambió entre la lectura y la escritura.
- `persistence_failed`: no se pudo escribir el registro.
- También se reutilizan los refusals de 004.
