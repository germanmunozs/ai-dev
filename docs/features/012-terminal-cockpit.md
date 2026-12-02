# 012 · Terminal Cockpit

**English** · [Español](012-terminal-cockpit.es.md)

`ai-dev tui` opens a keyboard-only terminal workspace with the state of the project and of each feature. From there you can launch the existing actions without typing commands. It needs an interactive terminal of at least 80×24; without one it refuses and exits with 2.

| Area | Shows exactly what this prints |
|---|---|
| Dashboard | a summary of the other areas |
| Features | `ai-dev workflow state` and `ai-dev workflow guide` for each `specs/*` (state, next step, agent, availability and source) |
| Environment | `ai-dev doctor` |
| Agents | `ai-dev setup show` |
| Repository | `ai-dev init inspect` |
| Help | every key |

| Key | Effect |
|---|---|
| `Tab` / `Shift-Tab` | next or previous area |
| `j`/`k` or arrows | move |
| `Enter` | open the item or choose the action |
| `/` | filter the list (`Esc` clears the filter) |
| `:` or `Ctrl-P` | palette with every area and action |
| `?` | help |
| `r` | evaluate everything again |
| `Esc` | back or close |
| `q`, `Ctrl-C` | quit (`q` from the top level; `Ctrl-C` from anywhere except while a command is running) |

- **The actions are the usual commands:** run the next step's agent (`agent run`), approve (`workflow approve`), abandon (`workflow abandon`), configure agents (`setup`), initialize the repository (`init`) and validate a commit message (`git commit validate`). The cockpit asks for the values (it never fills in the approver, target state, reason or instruction), shows the exact command and runs it only after `Enter` on the Confirm button, which can be reached only with `Tab`. It then hands the terminal to the command, shows its exit code, waits for `Enter` and evaluates everything again.
- **No authority of its own:** it writes no files and keeps no state. Each action leaves exactly the same evidence as the typed command, and the agent's output arrives unchanged (002).
- **Inert text:** everything that comes from files, the environment or the commands is shown sanitized. Escape sequences, OSC (clipboard, hyperlinks), C0/C1 controls and bidirectional controls appear visibly escaped and never reach the terminal.
- **Signals:** `Ctrl-C` inside a command interrupts the command, not the cockpit. The terminal is always restored on exit: 0 with `q` or `Ctrl-C`, 130 with an external `SIGINT` and 143 with `SIGTERM`.
- **Dependencies:** it uses Bubble Tea v2.1.1 and Lip Gloss v2.1.0, the project's first third-party dependencies; the policy is in [Development and quality](../development.md#development-and-quality).
