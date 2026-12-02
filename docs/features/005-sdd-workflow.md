# 005 · SDD Workflow

**English** · [Español](005-sdd-workflow.es.md)

`ai-dev workflow next` connects state (004), roles (003) and the Spec Kit artifacts to **recommend** the next step. It only recommends: it separates "what should happen next" from "authorizing it to happen". It runs no agents and persists nothing.

| Current state | Recommended activity | Role | Required artifacts |
|---|---|---|---|
| `draft` | specify | specification | — |
| `specified` | plan | planning | `spec.md` |
| `planned` | tasks | planning | `spec.md`, `plan.md` |
| `tasked` | implement | implementation | `spec.md`, `plan.md`, `tasks.md` |
| `implemented` | review | review | `spec.md`, `plan.md`, `tasks.md` |
| `approved` / `abandoned` | — (`workflow_terminal`) | — | — |

```mermaid
flowchart LR
    ws["workflow state<br/>(004)"] --> rule{"SDD rule<br/>(built-in)"}
    art["artifacts<br/>spec / plan / tasks"] --> rule
    rule -- "missing artifacts" --> inc["artifacts_inconsistent"]
    rule -- "terminal state" --> term["workflow_terminal"]
    rule -- "ok" --> rec["step_recommended<br/>activity + role"]
    rec -. "the human decides" .-> sel["agent select (003)"]
    sel -. "the human decides" .-> run["agent run (002)"]
```

The dashed arrows are steps that **the human** decides to take; `ai-dev` does not chain them.
