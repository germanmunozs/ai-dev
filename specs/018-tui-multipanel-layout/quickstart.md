# Quickstart: validate the multipanel cockpit

## Prerequisites

- Go as declared in `go.mod`; macOS or Linux; a terminal emulator with mouse reporting.
- From the repository root: `go build -o /tmp/ai-dev ./cmd/ai-dev` (any output path).

## Automated gates

Run the gates of [plan.md](plan.md#quality-gates). The feature's evidence is in:

- `internal/cockpit`: layout boundaries, keys, mouse hit-tests, the no-confirm property, resize preservation, hostile strings, the command log (research R-09).
- `internal/app`: the PTY tests for mouse-mode set and reset on every exit path and around a command run.

## Manual checks (owner)

1. **Full layout.** In a 120×40 window, in this repository, run `/tmp/ai-dev tui`. Expect the seven panels and bottom line of [contracts/cockpit-layout.md](contracts/cockpit-layout.md); `[2] Features` focused with `>`.
2. **Keys.** Press `1`…`6`, `0`, `Tab`, `Shift-Tab`; focus moves accordingly. Focus `3` and press `]`, `[`: the sub-tab changes between Environment and Agents.
3. **Text, not navigation.** Press `/` in Features, type `01`: the filter reads `01`, focus stays on [2]. `Esc`.
4. **Mouse.** Click [4]: it gets the focus. Click a feature row in [2]: it is selected and [0] shows it. Wheel over [3]: it scrolls, focus unchanged.
5. **No click confirms.** Select a feature, `Enter`, choose Approve, fill the form, reach the review. Click `[ Confirm ]` several times: nothing runs. Press `Esc` to leave.
6. **Command log.** Run "Initialize repository" (or any harmless action) through review and `Tab`, `Enter`. After it returns and a key is pressed, [6] shows the time, the command and its exit code. Quit and reopen: [6] says no command has run.
7. **Small terminal.** Resize to 90×26: one panel and the panel number line. Press `2`, `0`, `6`. Resize to 120×40 in the middle of a form: the form and its values are still there. Resize to 70×20: the size notice.
8. **No colour, no Unicode.** `NO_COLOR=1 LANG=C /tmp/ai-dev tui`: ASCII borders, `>` marks the focus, statuses are words.
9. **Terminal restored.** After `q`, `Ctrl-C`, and `kill -TERM` of the process from another terminal: clicking in the shell prints no escape garbage, and text selection works.
