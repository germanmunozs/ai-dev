# 006 · Human Gates

**English** · [Español](006-human-gates.es.md)

The only way to write the Workflow State. An explicit human decision (`approve` or `abandon`) is validated against the 004 rules and the 005 artifacts, and persisted together with its evidence in a **single atomic replacement** of the record. The evidence is feature, decision, approver, source, target, date and reason.

Approval is never inferred from earlier commands, an agent's success, generated artifacts or the current state. Abandonment requires `--reason` and the target `abandoned`.

```mermaid
sequenceDiagram
    actor H as Human (--approver)
    participant C as workflow approve/abandon
    participant G as gate.Evaluate
    participant W as workflow (004)
    participant S as gatestore

    H->>C: approve --approver ana 008 planned
    C->>G: decision + evidence
    G->>W: current state and transition rule
    W-->>G: specified → planned allowed
    G->>G: required artifacts present
    G->>S: Commit(feature, expected state, evidence)
    S->>S: exclusive flock on the directory
    S->>S: re-reads the state (CAS on the expected one)
    S->>S: temp 0600 → fsync → rename → fsync dir
    S-->>G: committed
    G-->>C: transition_applied
    C-->>H: report + exit 0
```

Possible outcomes:
- `transition_applied`: the transition was applied and recorded.
- `artifacts_missing`: the artifacts the target state requires are missing.
- `state_conflict`: the state changed between the read and the write.
- `persistence_failed`: the record could not be written.
- The 004 refusals are reused as well.
