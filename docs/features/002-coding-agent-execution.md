# 002 · Coding Agent Execution

**English** · [Español](002-coding-agent-execution.es.md)

A provider-neutral abstraction for discovering and invoking agents. Since Feature 013 the catalog has eight agents, always listed in this order:

| Agent | Executable | Invocation |
|---|---|---|
| `claude-code` | `claude` | `claude --print -- <instruction>` |
| `codex-cli` | `codex` | `codex exec -- <instruction>` |
| `factory-droid` | `droid` | `droid exec -- <instruction>` |
| `gemini-cli` | `gemini` | `gemini --prompt=<instruction>` |
| `kiro-cli` | `kiro-cli` | `kiro-cli chat --no-interactive -- <instruction>` |
| `mistral-vibe` | `vibe` | `vibe --prompt=<instruction>` |
| `opencode` | `opencode` | `opencode run -- <instruction>` |
| `qwen-code` | `qwen` | `qwen --prompt=<instruction>` |

The instruction is passed after `--`, or attached to the prompt option in one argument (`--prompt=<instruction>`) where the agent's parser was verified to read everything after `=` as the value. No invocation carries an option that relaxes approvals, permissions, trust or sandboxing.

**Adding an agent.** An agent joins the catalog only if it meets the admission criteria of [Feature 013](../../specs/013-agent-catalog/spec.md) (F013-FR-003), with evidence; the [admission record](../../specs/013-agent-catalog/research.md) lists every candidate evaluated and why it was admitted or not. GitHub Copilot CLI, Amp, Goose, Forge, Grok Build, IBM Bob and DeepSeek Harness are excluded because their executable names collide with other widely used programs (for example, AWS Copilot CLI also installs `copilot`), so ai-dev could not tell them apart by name; Grok Build and IBM Bob also need options that relax their approvals.

The instruction arrives as an argument **or** through non-interactive stdin, never both at once. `ai-dev` does not raise permissions or bypass the agent's sandbox or approvals. An instruction that starts with `-` is never read as an agent option (002, amendment 1; 013, amendment A1).

The result distinguishes three outcomes:
- `agent_succeeded`: the agent finished successfully.
- `agent_failed`: the agent ran and finished with an unsuccessful result.
- `execution_failed`: `ai-dev` could not start or supervise it.

```mermaid
sequenceDiagram
    actor U as Operator
    participant A as ai-dev agent run
    participant I as instruction
    participant R as execution.Runner
    participant AD as Invocation (catalog)
    participant L as system.Launcher
    participant P as Agent process

    U->>A: agent run claude-code "…"
    A->>I: Resolve(arg, stdin)
    I-->>A: instruction (or usage error → exit 2)
    A->>R: Run(request)
    R->>AD: Command(instruction)
    AD-->>R: executable + argv
    R->>L: Launch (inherited stdio)
    L->>P: start
    P-->>L: exit status
    L-->>R: status
    R->>AD: Classify(exit code)
    AD-->>R: agent_succeeded | agent_failed
    R-->>A: ExecutionReport
    A-->>U: report + exit 0 / 1
```
