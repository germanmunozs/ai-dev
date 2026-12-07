# Feature Specification: TUI Multipanel Layout

**Feature Branch**: `feature/018-tui-multipanel-layout`

**Feature ID**: `018`

**Created**: 2026-12-06

**Status**: Implemented (PRs #96–#105), released in v0.6.0. The owner's manual check (T039) passed on 2026-12-06 ("hice la comprobación manual, todo funciona bien"). History: approved for planning. The owner asked for this redesign on 2026-12-06 ("ayudame a agregar un nuevo feature para rediseñar el tui de ai-dev como el de la imagen"), with a reference screenshot of a multipanel terminal interface, chose the scope from proposals presented with alternatives the same day (see Clarifications), and approved it as written, including Required Amendments A1–A3, the same day ("si, apruebo la 018, haz el commit y ejecuta /speckit-plan"). This is a declared, unauthenticated assertion.

**Input**: The cockpit of Feature 012 (`ai-dev tui`) shows one area at a time, chosen from a row of tabs, in a single column. To compare a feature's state with the environment, the agents or the advisor, the person switches areas and loses sight of the previous one; the detail of a feature replaces its list; and nothing on screen recalls which commands were run during the session or how they ended. The reference screenshot shows a denser, widely familiar arrangement: numbered, bordered panels stacked on the left, a large panel on the right that shows the detail of whatever is selected, a log of the commands run, and a bar of keys along the bottom. This feature redesigns the cockpit's presentation into that arrangement. It adds no new fact, action or authority: every view, action, review, confirmation and safety rule of Feature 012 (and of its amendments by 014 and 016) is kept. The redesign takes the layout idea only, not the name, texts, branding or keymap of any other tool.

## Clarifications

### Session 2026-12-06

- **Authority record.** German Munoz, repository owner, chose the options below on 2026-12-06, from proposals presented with alternatives. This is a declared, unauthenticated assertion.
- Q: Does the multipanel layout replace the current one, or live beside it behind an option? → A: **It replaces it.** `ai-dev tui` keeps taking no argument (F012-FR-001 unchanged).
- Q: What happens on small terminals? → A: **Degrade to one panel.** From the full-layout threshold up, every panel is shown; between the minimum 80×24 and that threshold, the focused panel fills the screen and the same keys apply; below 80×24 the size notice of F012-FR-003 stays.
- Q: Which extras of the reference are in scope? → A: **All four**: number keys to jump to a panel, sub-tabs inside a panel switched with `[` and `]`, a command log, and mouse support.
- **Review notes that shaped this specification.**
  - The owner's description lists branch and "active feature" in the Status panel. No capability of 001–017 reports an "active feature", and F012-FR-005 forbids the cockpit from inferring a fact. The Status panel therefore shows the Dashboard's existing summaries (F012-FR-004) and the time of the last evaluation; it shows a branch only as a line the Repository view (`ai-dev init inspect`) already reports. Adding an "active feature" would need its own capability first.
  - The Help area of 012 becomes the help overlay that `?` already opens; it is no longer a panel.
  - A mouse click must never become a confirmation: F012-FR-012 and F012-FR-013 forbid any single input from approving, abandoning or starting an agent.
  - While a command runs, the terminal is handed over to it (F012-FR-008); mouse reporting must therefore be off during the run, or the command would receive mouse sequences it never asked for.

### Session 2026-12-06 (after `/speckit-analyze`)

- **Authority record.** German Munoz, repository owner, asked on 2026-12-06 for the analysis findings C1, A1, U1, I1 and U2 to be applied as proposed ("si, aplícalos directamente y haz el commit"). This is a declared, unauthenticated assertion.
- **A1:** the Features table of 012 has six columns and does not fit the left column. The Features panel shows the feature name and its state always, then the further columns in 012's order only while each fits whole; the selected feature's full row is in the main panel (F018-FR-009, FR-010).
- **I1:** the cockpit opens with [2] Features focused (User Story 1).
- **C1, U1, U2** change the plan's artifacts and tasks only: the palette keeps one entry per area, Environment and Agents included (F012-FR-014); the Status panel shows the Dashboard's five rows and the evaluation time, without 012's blank line and key hint; the locale check is a pure function.

### Session 2026-12-07 (amended by Feature 019, A2)

- Feature 019 (`specs/019-self-update/spec.md`), approved by the owner on 2026-12-07 ("si, apruebo la 019, haz el commit y ejecuta /speckit-plan"), amends F018-FR-001. This is a declared, unauthenticated assertion. Once Feature 019 is implemented, the bottom line may also say, in words, that an update is available and name the version (F019-FR-017). The cockpit still neither polls, nor uses the network or files (F012-FR-006, F012-FR-017 unchanged).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See the whole project at a glance (Priority: P1)

A developer opens the cockpit and sees, on one screen, the project's status, its features, the environment and agents, the repository and the advisor, each in its own numbered, bordered panel, with the detail of the selected item in the main panel on the right.

**Why this priority**: It is the redesign itself; it removes the switching between areas that hides one view while the person looks at another.

**Independent Test**: In a pseudo-terminal of 120×40 with the fixture projects of Feature 012, open the cockpit and check that every panel is drawn with its number and title, that each panel's content equals what the same area showed in 012 for the same inputs, and that the main panel shows the detail of the selected feature.

**Acceptance Scenarios**:

1. **Given** a terminal at or above the full-layout threshold, **When** the cockpit opens, **Then** [2] Features has the focus, the left column shows the panels [1] Status, [2] Features, [3] Environment - Agents, [4] Repository and [5] Advisor, the right side shows the main panel [0] above the [6] Command log, and the bottom line shows the keys of the current mode and the ai-dev version.
2. **Given** the panels are being evaluated, **Then** each says so in its own frame, and the keyboard keeps responding (F012-FR-007).
3. **Given** the Features panel is focused and a feature is selected, **Then** the main panel shows the same detail and the same actions, with availability and reason, that 012's feature detail shows.
4. **Given** the focus moves to another panel, **Then** the main panel shows the detail of that panel's selected item, and the focused panel is marked both by a highlighted border and by a textual marker in its title.
5. **Given** a terminal without colour or Unicode, **Then** panels are drawn with plain characters, the focused panel is still identified by its textual marker, and every status is still a word (F012-FR-019).

---

### User Story 2 - Move between panels quickly (Priority: P1)

A developer moves the focus with the number of a panel, with `Tab`/`Shift-Tab`, or with a click, and switches the sub-tabs of a panel with `[` and `]`.

**Why this priority**: A multipanel layout is only faster if reaching a panel takes one key.

**Independent Test**: Press `1` to `5`, `0`, `Tab`, `Shift-Tab`, `[` and `]` in every mode and check the focus, the sub-tab and the mode after each key; check that typing digits in a filter, a form or the palette enters text and moves nothing.

**Acceptance Scenarios**:

1. **Given** browse mode, **When** the person presses `1`…`6`, **Then** the focus moves to that panel; `0` moves it to the main panel.
2. **Given** browse mode, **When** the person presses `Tab` or `Shift-Tab`, **Then** the focus cycles through the panels in number order, as the areas cycled in 012.
3. **Given** the Environment - Agents panel is focused, **When** the person presses `]` or `[`, **Then** it shows the next or previous sub-tab, and its title shows which sub-tab is current.
4. **Given** a filter, a form field or the palette has the input, **When** the person types a digit, `[` or `]`, **Then** the character is entered as text and the focus does not move.
5. **Given** the person returns from an action, a review or the help, **Then** the focus, the sub-tab and the selected item are the ones they left (F012-FR-015).

---

### User Story 3 - Run an action from the main panel and see it in the command log (Priority: P1)

A developer chooses an action of the selected item; its form, review and confirmation appear in the main panel; after the command returns, the command log shows the command and its exit code.

**Why this priority**: Actions are how the cockpit moves work forward, and the log is the only reminder, within the session, of what was run.

**Independent Test**: With fake commands, run each action of F012-FR-008 (and those of 014 and 016) from the main panel and compare the command run, its arguments, its effects and its exit code with 012's; check the log entry for each, including a refused command and a command that could not be launched.

**Acceptance Scenarios**:

1. **Given** an available action, **When** the person chooses it, **Then** its form and its review, with the exact command, are shown in the main panel, and the command runs only after the explicit confirmation of F012-FR-009.
2. **Given** the command ends, **Then** the cockpit shows its exit code and waits for a key, as in F012-FR-010, and after it restores its screen the command log's newest entry shows the time, the command as shown in its review, and its exit code, or that it could not be launched.
3. **Given** more entries than the log panel can show, **Then** the newest is visible at the bottom and older ones can be scrolled to when the log is focused.
4. **Given** the cockpit quits and is opened again, **Then** the command log is empty: nothing is kept between runs (F012-FR-017).

---

### User Story 4 - Use the mouse (Priority: P2)

A developer clicks a panel to focus it, clicks a row to select it, and scrolls a panel with the wheel.

**Why this priority**: A convenience for people who expect it in a panelled interface; every function remains reachable by keyboard alone.

**Independent Test**: Send click and wheel events to every panel, row, sub-tab title, action and button in every mode, and check focus, selection and scroll, and that no event, or sequence of events, runs a command.

**Acceptance Scenarios**:

1. **Given** browse mode, **When** the person clicks a panel, **Then** it gets the focus; clicking a row also selects that row; clicking a sub-tab name in a panel title shows that sub-tab.
2. **Given** the pointer is over a panel, **When** the wheel turns, **Then** that panel scrolls, without changing the focus.
3. **Given** a review, **When** the person clicks Back or Confirm, **Then** the click only focuses that button; the command runs only when the person then presses `Enter` on the focused Confirm (F012-FR-009, F012-FR-012).
4. **Given** a command runs, **Then** mouse reporting is off for its whole run and back on when the cockpit restores its screen; the terminal's mouse mode is also restored on every exit path (F012-FR-002).

---

### User Story 5 - Keep working on a small terminal (Priority: P2)

A developer with a terminal between 80×24 and the full-layout threshold keeps every function: the focused panel fills the screen, and the same keys move between panels.

**Why this priority**: 80×24 is the supported minimum of 012; the redesign must not drop users who work there.

**Independent Test**: In pseudo-terminals of 80×24, 99×29, the threshold itself, and resizes across it in every mode, check which layout is drawn and that focus, selection, filter, form values and review are kept across each resize.

**Acceptance Scenarios**:

1. **Given** a terminal at least 80×24 and below the threshold, **Then** only the focused panel is drawn, full screen, with a title line that names it and lists the panel numbers, and the bottom key line; the main panel and the Command log are reached with `0` and `6`, as panels of their own.
2. **Given** the window crosses the threshold in either direction, **Then** the layout switches with no loss of focus, selection, filter, form values or review state.
3. **Given** a terminal below 80×24, **Then** the size notice of F012-FR-003 is shown and no input confirms anything.

### Edge Cases

- **A panel's content is longer than its frame**: it scrolls within its frame; the frame shows the position, for example `3 of 42`, as a word-and-number, not only as a scroll bar.
- **A hostile string (escape, operating-system-command, hyperlink, clipboard, bidirectional or control sequence) reaches a panel title, a row, the main panel or the command log**: it is shown as inert visible text (F012-FR-016); a string can never draw or break a border.
- **A wide (CJK, emoji) or zero-width character at a panel's edge**: the text is cut at the edge's display width; the border stays aligned.
- **The person clicks while a view is being evaluated**: focus and selection change as usual; the click never waits on the evaluation.
- **Mouse events arrive in a filter, a form or the palette**: clicking outside the input does not discard typed text; it only moves the focus where the mode allows it.
- **A terminal that does not report mouse events**: the cockpit works by keyboard alone, unchanged.
- **Mouse capture prevents the terminal's own text selection**: most terminals select with a modifier (for example Shift) held; the help states this.
- **The command log grows during a long session**: it keeps at most the most recent 200 entries; older entries are dropped and the log says how many.
- **The window is resized while a command runs**: the cockpit does not draw until the command returns, then draws at the new size.
- **No feature exists under `specs/`**: the Features panel says so and how features are created, as in 012.

## Requirements *(mandatory)*

### Functional Requirements

**Layout**

- **FR-001**: At or above 100 columns and 30 rows (the full-layout threshold), the cockpit MUST draw these bordered panels: in the left column, stacked, [1] Status, [2] Features, [3] Environment - Agents, [4] Repository and [5] Advisor; on the right, the main panel [0] above the [6] Command log; and below all of them, one line with the keys of the current mode and the ai-dev version as `ai-dev version` reports it (Feature 009).
- **FR-002**: Every panel title MUST show the panel's number in brackets and its name; a panel with sub-tabs MUST list them and mark the current one by more than colour.
- **FR-003**: Exactly one panel has the focus. The focused panel MUST be marked both by a highlighted border and by a textual marker in its title that does not depend on colour or on Unicode.
- **FR-004**: Between 80×24 and the full-layout threshold, the cockpit MUST draw only the focused panel, full screen, with a title line that names it and lists the panel numbers, and the bottom key line. Every panel, including the main panel and the Command log, MUST be reachable in this layout. Below 80×24 the notice of F012-FR-003 applies unchanged.
- **FR-005**: Crossing the threshold in either direction MUST keep the focus, the sub-tab, the selection, the filters, the form values and the review state.
- **FR-006**: When panels are drawn without colour or without Unicode support, borders MUST use plain characters, and every status, focus, selection and sub-tab MUST remain identifiable by words or plain markers.
- **FR-007**: Content longer than its panel MUST scroll inside that panel, and a list panel MUST show the selected position and the total as numbers.

**Panels and content**

- **FR-008**: The Status panel MUST show the rows of 012's Dashboard (F012-FR-004, with the Advisor summary of Feature 016) and the time of the last evaluation (F012-FR-006). It MUST NOT show any fact no capability reports.
- **FR-009**: The Features, Environment, Agents, Repository and Advisor content MUST be exactly what the corresponding 012 area shows for the same inputs (F012-FR-005); Environment and Agents are the two sub-tabs of panel [3]. Where 012's Features table is wider than the panel, the panel MUST show each feature's name and state, and further columns in 012's order only while each fits whole, never a cut word; the main panel MUST show every column of the selected feature.
- **FR-010**: The main panel MUST show the detail of the item selected in the panel that last had the focus among [1]–[5], with that item's actions and their availability and reason (F012-FR-011); for a feature, this includes every column of its 012 row, each as `label: value`. The forms, reviews, palette and help of Feature 012 MUST be shown in the main panel, or, in the single-panel layout, full screen.
- **FR-011**: The Command log MUST list, for each command the cockpit ran in the current session, oldest first and newest at the bottom, the local time it ended, the command exactly as its review showed it (sanitized as in F012-FR-016), and its exit code, or that it could not be launched. It MUST record only what the command itself reported (F012-FR-010), MUST keep at most the 200 most recent entries and say how many were dropped, and MUST exist only in memory: nothing is written and it is empty at each start (F012-FR-017).
- **FR-012**: No panel MAY contain a credential, token, secret or environment value (F012-FR-018); the Command log shows only values the person typed into a form or that the review already showed.

**Keyboard**

- **FR-013**: Every key of F012-FR-013 MUST keep its meaning, with "area" read as "panel". In addition, in browse and detail modes: `1`–`6` MUST focus the panel of that number and `0` the main panel; `]` and `[` MUST show the next or previous sub-tab of the focused panel. These keys MUST be listed in the help and, where they apply, in the bottom key line.
- **FR-014**: While a filter, a form field or the palette has the input, digits, `[` and `]` MUST be entered as text and MUST NOT move the focus.
- **FR-015**: No single key or key sequence MAY approve, abandon or start an agent without the review and explicit confirmation of F012-FR-009 (F012-FR-013 unchanged).

**Mouse**

- **FR-016**: When the terminal reports mouse events, a click on a panel MUST focus it, a click on a row MUST also select it, a click on a sub-tab name MUST show that sub-tab, and the wheel MUST scroll the panel under the pointer without moving the focus.
- **FR-017**: A click on a review button or on an action MUST only focus or select it. No mouse event, nor any sequence of them, MAY confirm a review, start a command, approve, abandon or start an agent; only `Enter` on the focused Confirm button does (F012-FR-009, F012-FR-012).
- **FR-018**: Mouse reporting MUST be off while a command runs and MUST be restored together with the cockpit's screen; on every exit path (quit, failure, interrupt, termination signal) the terminal's mouse mode MUST be restored along with its mode, screen and cursor (F012-FR-002).
- **FR-019**: Every function MUST remain reachable by keyboard alone; in a terminal that reports no mouse events the cockpit MUST behave exactly as with the keyboard.

**Unchanged**

- **FR-020**: Every other requirement of Feature 012, as amended by Features 014 and 016, MUST hold unchanged: entry and refusal (FR-001), terminal restoration (FR-002), evaluation without polling (FR-006, FR-007), actions and hand-over (FR-008 to FR-012), the palette (FR-014), returning to where the person was (FR-015), sanitization (FR-016), no authority (FR-017), no secrets (FR-018), words for every status (FR-019), and the command catalog (FR-020). No other command's behavior, output or exit code changes.

### Required Amendments

**Approved and applied (2026-12-06)** with this specification. Feature 012's specification records the decision in a Clarifications session dated 2026-12-06. Until Feature 018 is implemented, the cockpit behaves as before.

| # | Specification | Change |
|---|---|---|
| A1 | 012 Terminal Cockpit | F012-FR-003: between 80×24 and 100×30 the cockpit draws one panel at a time (F018-FR-004); the notice below 80×24 is unchanged |
| A2 | 012 Terminal Cockpit | F012-FR-004: the areas become the panels of F018-FR-001; the Dashboard becomes the Status panel; Environment and Agents become sub-tabs of one panel; Help becomes the `?` overlay only |
| A3 | 012 Terminal Cockpit | F012-FR-013: adds `0`–`6`, `[`, `]` and mouse input (F018-FR-013, F018-FR-016, F018-FR-017); "no single key approves, abandons or starts an agent" is extended to mouse events |
| — | 001–011, 013–017 | No change: the views use their capabilities unchanged, and the actions run the same commands |

### Key Entities

- **Panel**: one bordered region with a number, a name, optional sub-tabs, a scroll position and, for lists, a selected item. It holds no domain fact; its content is the content of a 012 area.
- **Focus**: which panel receives the keys; it decides what the main panel shows.
- **Layout**: full (every panel) or single (the focused panel only), decided by the window size alone.
- **Command Log Entry**: time ended, command as reviewed, exit code or "could not be launched". It exists only while the cockpit runs.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: At 120×40 with a project of 50 features, a person sees the state of every feature, the environment readiness, the agents, the repository findings and the advisor summary without pressing any key, on one screen.
- **SC-002**: Reaching any panel from any other takes one key press (or one click), and the response to every navigation key or click is visible within 50 ms with a project of 50 features (as F012 SC-001).
- **SC-003**: For 100% of the fixture states used by 012's SC-002, the content of each panel equals what 012's corresponding area showed for the same inputs.
- **SC-004**: In tests that send every key of the default keymap and every click and wheel event on every panel, row, action and button, in every mode, 0 approvals, abandonments or agent runs happen without the review and the explicit `Enter` on the focused Confirm.
- **SC-005**: Across every exit path in a pseudo-terminal, the terminal's mode, screen, cursor and mouse mode are restored in 100% of runs.
- **SC-006**: For the hostile-string fixture set of 012's SC-005, 0 sequences reach the terminal as instructions and 0 panel borders are broken, in panels, titles and the Command log.
- **SC-007**: Across resizes between 80×24 and 160×50 in every mode, 0 losses of focus, selection, filter, form value or review state.
- **SC-008**: The regression suites of Features 001–017 pass, with only the cockpit expectations named in the Required Amendments updated.

## Assumptions

- The full-layout threshold is 100×30, derived from the owner's "~100×30": below it the left column cannot keep each panel useful alongside a readable main panel. The plan may refine the panel proportions, not the threshold, without an amendment.
- The cockpit stays in English, like the rest of the CLI.
- Supported platforms are those of Feature 012: macOS and Linux terminals with at least 16 colours; usable without colour or Unicode.
- The cockpit reads `NO_COLOR` as the rest of its rendering library already does; no new configuration is introduced.
- The look is original: borders, numbering and a log panel are common conventions of panelled terminal interfaces; no name, text, branding, colour scheme or keymap of another tool is copied.
- Out of scope: configurable layouts, themes or keys; resizing panels by dragging; Git status, diffs and branches as panels of their own (excluded by 012 until a Git domain feature exists); an "active feature" indicator (no capability reports one); persisting the Command log.
- Release: the next minor version after v0.5.x; the plan confirms it.
