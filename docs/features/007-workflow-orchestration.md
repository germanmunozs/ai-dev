# 007 · Workflow Orchestration (guided mode)

**English** · [Español](007-workflow-orchestration.es.md)

`ai-dev workflow guide` answers, for one feature, the question "what do I do now?". It brings together in a single read-only report:
- the 005 SDD step (outcome, state, activity and role), identical to `workflow next`'s;
- the agent that role maps to under 003 and its availability (`available`, `unavailable` or `inconsistent`);
- the templates for the next human actions (`agent select`, `agent run`, `workflow transition`, `workflow approve`), or `workflow state` if the feature is terminal;
- a fixed statement: the actions are options for the human, not authorization. Running an agent or a review is not approving.

It runs no template, starts no process, writes nothing and does not read stdin. Its exit codes are `workflow next`'s. The JSON carries `schema_version: "ai-dev.workflow-guide/v1"`. With `--shell powershell`, the default on Windows, the templates are PowerShell and the JSON is `ai-dev.workflow-guide/v2`, which adds `"shell": "powershell"` ([020](020-windows-native.md)); the POSIX templates below are `--shell posix`, the default elsewhere.

```text
$ ai-dev workflow guide 009-search
ai-dev: outcome=step_recommended feature="009-search" state=specified activity=plan role=planning agent=claude-code availability=available note="options for the human only; not authorization. …"
  # select the agent for this role (003)
  ai-dev agent select -- planning
  # run the agent (002)
  ai-dev agent run -- claude-code )instruction(
  # after completing the activity, check the transition (004)
  ai-dev workflow transition -- '009-search' )target-state(
  # then record your decision (006)
  ai-dev workflow approve --approver )approver( -- '009-search' )target-state(
  # replace each )slot( before running; --reason )reason( is optional for approval (006 FR-010)
```

**The templates are for completing, not for pasting as-is:**
- **Human slots:** every value the human decides (`)instruction(`, `)approver(`, `)target-state(`) appears unquoted between inverted parentheses. That `)` which closes nothing is a syntax error in every POSIX shell, so a template pasted without being completed does not invoke `ai-dev` or any agent and touches no file. The tests verify this in sh, dash, bash and zsh, including zsh options such as `emulate sh`, `shglob` or `kshglob`, under which an ordinary `(slot)` would run.
- **Nothing derived:** the guide never fills those slots. It does not infer the target state, the approver or the instruction from the environment, Git or the system user.
- **Feature identifier:** it goes in single quotes after `--`, so names with `;`, `$( )`, spaces or a leading `-` arrive as a single argument. If the identifier contains control or format characters (for example U+202E or U+200B), the report comes out without templates.
- **Labels as comments:** each label goes on its own `#` line, above its command. Pasting a whole line, or the whole report, never runs a word of the label. Only the command lines are meant to be pasted.

```mermaid
flowchart LR
    sdd["sdd.Evaluate (005)"] --> g["guide.Evaluate"]
    sel["003 selector<br/>(LookPath only)"] --> g
    g --> rep["report + templates<br/>with )slot( holes"]
    rep -. "the human completes and runs" .-> cmds["agent select / agent run /<br/>workflow transition / workflow approve"]
```

**Autonomous mode** (chaining agents without intervention) does not exist in the code. Its design is in the specification as a deferred, non-normative section, blocked until it passes its safety gates.
