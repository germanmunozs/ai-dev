# 018 · TUI Multipanel Layout

**English** · [Español](018-tui-multipanel-layout.es.md)

Feature 018 redraws the cockpit of [012](012-terminal-cockpit.md) as numbered, bordered panels, so the project's features, environment, agents, repository and advisor are visible at once, with the detail of the selection beside them. It adds no fact, action or authority: every view, action, review and confirmation of 012 is unchanged.

- **Layout:** from 100×30, the left column stacks [1] Status, [2] Features, [3] Environment - Agents, [4] Repository and [5] Advisor; on the right, [0] Detail above [6] Command log; at the bottom, the keys of the current mode and the version, followed by `update vX.Y.Z available: ai-dev update` when a newer release exists ([019](019-self-update.md#new-version-notice)). Between 80×24 and 100×30, one panel at a time, chosen with the same keys; below 80×24, the size notice of 012.
- **Keys:** `0`–`6` focus a panel, `[`/`]` switch the Environment and Agents sub-tabs, and every 012 key keeps its meaning. In a filter, a form or the palette, digits and brackets are text.
- **Mouse:** a click focuses or selects, and the wheel scrolls. A click on Confirm only focuses it: a command runs only after `Enter` on the focused Confirm. Mouse reporting is off while a command runs and after the cockpit exits.
- **Command log:** each command run in the session, with the time it ended, the command as its review showed it, and its exit code, or that it could not be launched. It keeps the newest 200 entries and is never written anywhere.
- **Without colour or Unicode:** the focus is also a `>` in the title, every status is a word, and without a UTF-8 locale the borders are ASCII.

The specification, plan, contract and tasks are in [`specs/018-tui-multipanel-layout/`](../../specs/018-tui-multipanel-layout/).
