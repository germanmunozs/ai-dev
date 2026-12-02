# 001 · Environment Doctor

[English](001-environment-doctor.md) · **Español**

`ai-dev doctor` ejecuta **ocho checks independientes**, siempre en el mismo orden. Que uno falle no impide que se ejecuten los demás; cada fallo explica qué falta y cómo remediarlo.

| # | ID | Área | Comprueba |
|---|---|---|---|
| 1 | `git-tool` | Environment | `git` instalado y ejecutable |
| 2 | `speckit-tool` | Environment | `specify` instalado |
| 3 | `coding-agent-tool` | Environment | Al menos un agente de programación soportado instalado; cuando pasa, su nombre los lista (`Coding agent: claude-code, gemini-cli`) |
| 4 | `git-repository` | Repository | El directorio actual es un repositorio Git |
| 5 | `speckit-initialized` | Repository | `.specify/integrations/speckit.manifest.json` válido |
| 6 | `constitution` | Repository | `.specify/memory/constitution.md` completo (sin placeholders, con Version y Ratified) |
| 7 | `claude-integration` | Repository | Integración Spec Kit de Claude instalada |
| 8 | `codex-integration` | Repository | Integración Spec Kit de Codex instalada |

```mermaid
flowchart LR
    start(["ai-dev doctor"]) --> run["RunAll: 8 checks<br/>aislados entre sí"]
    run --> c1["Environment<br/>git · specify · agente de programación"]
    run --> c2["Repository<br/>repo · Spec Kit · constitución · integraciones"]
    c1 & c2 --> agg{"¿Todos pass?"}
    agg -- sí --> ok["Overall: pass<br/>exit 0"]
    agg -- no --> ko["Overall: fail<br/>exit 1 + remediación por check"]
```

La detección de autenticación de Claude y Codex queda **fuera de alcance** a propósito: no se infiere.
