# 004 · Workflow State

**English** · [Español](004-workflow-state.es.md)

Represents a feature's lifecycle state. The record lives in `specs/<feature-id>/workflow-state.json`; if it does not exist, the state is `draft`. The `state` and `transition` commands **only read**: `transition` evaluates whether a change is valid but does not apply it.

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

`approved` and `abandoned` are terminal.

Possible outcomes:
- `state_reported`: the current state was reported.
- `feature_unknown`: the feature does not exist.
- `state_invalid`: the state record is not valid.
- `transition_valid` and `transition_invalid`: the requested transition is or is not allowed by the rules.
- `target_unsupported`: the target state is not one of the canonical states.
