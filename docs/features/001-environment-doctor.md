# 001 · Environment Doctor

**English** · [Español](001-environment-doctor.es.md)

`ai-dev doctor` runs **eight independent checks**, always in the same order. One failing does not stop the others from running; each failure explains what is missing and how to fix it.

| # | ID | Area | Checks |
|---|---|---|---|
| 1 | `git-tool` | Environment | `git` installed and executable |
| 2 | `speckit-tool` | Environment | `specify` installed |
| 3 | `coding-agent-tool` | Environment | At least one supported coding agent installed; when it passes, its name lists them (`Coding agent: claude-code, gemini-cli`) |
| 4 | `git-repository` | Repository | The current directory is a Git repository |
| 5 | `speckit-initialized` | Repository | Valid `.specify/integrations/speckit.manifest.json` |
| 6 | `constitution` | Repository | Complete `.specify/memory/constitution.md` (no placeholders, with Version and Ratified) |
| 7 | `claude-integration` | Repository | Spec Kit Claude integration installed |
| 8 | `codex-integration` | Repository | Spec Kit Codex integration installed |

```mermaid
flowchart LR
    start(["ai-dev doctor"]) --> run["RunAll: 8 checks<br/>isolated from each other"]
    run --> c1["Environment<br/>git · specify · coding agent"]
    run --> c2["Repository<br/>repo · Spec Kit · constitution · integrations"]
    c1 & c2 --> agg{"All pass?"}
    agg -- yes --> ok["Overall: pass<br/>exit 0"]
    agg -- no --> ko["Overall: fail<br/>exit 1 + remediation per check"]
```

Detecting Claude and Codex authentication is **out of scope** on purpose: it is not inferred.
