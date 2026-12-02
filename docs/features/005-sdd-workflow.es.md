# 005 · SDD Workflow

[English](005-sdd-workflow.md) · **Español**

`ai-dev workflow next` conecta el estado (004), los roles (003) y los artefactos de Spec Kit para **recomendar** el siguiente paso. Solo recomienda: separa "qué debería pasar después" de "autorizar que pase". No ejecuta agentes ni persiste nada.

| Estado actual | Actividad recomendada | Rol | Artefactos requeridos |
|---|---|---|---|
| `draft` | specify | specification | — |
| `specified` | plan | planning | `spec.md` |
| `planned` | tasks | planning | `spec.md`, `plan.md` |
| `tasked` | implement | implementation | `spec.md`, `plan.md`, `tasks.md` |
| `implemented` | review | review | `spec.md`, `plan.md`, `tasks.md` |
| `approved` / `abandoned` | — (`workflow_terminal`) | — | — |

```mermaid
flowchart LR
    ws["workflow state<br/>(004)"] --> rule{"regla SDD<br/>(fija)"}
    art["artefactos<br/>spec / plan / tasks"] --> rule
    rule -- "faltan artefactos" --> inc["artifacts_inconsistent"]
    rule -- "estado terminal" --> term["workflow_terminal"]
    rule -- "ok" --> rec["step_recommended<br/>actividad + rol"]
    rec -. "el humano decide" .-> sel["agent select (003)"]
    sel -. "el humano decide" .-> run["agent run (002)"]
```

Las flechas discontinuas son pasos que **el humano** decide dar; `ai-dev` no los encadena.
