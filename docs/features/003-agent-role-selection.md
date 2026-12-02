# 003 · Agent Role Selection

**English** · [Español](003-agent-role-selection.es.md)

Given an explicit development role, it determines which agent to use and reports it. Selection is deterministic and read-only: **it does not run, start, authenticate or reconfigure any agent**. The table below is the built-in assignment (`source=built_in`); a project can replace it with its [Feature 011](011-agent-detection-and-role-configuration.md#011--agent-detection-and-role-configuration) configuration (`source=project`).

```mermaid
flowchart LR
    spec["specification"] --> CC["claude-code"]
    plan["planning"] --> CC
    review["review"] --> CC
    impl["implementation"] --> CX["codex-cli"]
    rem["remediation"] --> CX
```

Possible outcomes:
- `role_selected`: the role is valid and its agent is available.
- `role_unsupported`: the role is not one of the five canonical roles.
- `agent_unavailable`: the role's agent is not available locally.
- `selection_inconsistent`: the result fails validation against the built-in policy.
- `configuration_invalid`: the project configuration (`.ai-dev/agents.json`) is not valid; no agent is named and there is no fallback to the built-in assignment.
