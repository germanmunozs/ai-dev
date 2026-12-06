# Research: TUI Multipanel Layout

Every decision below was checked against the code of `internal/cockpit` and `internal/app/cockpit.go` at `981a6d8`, and against the module sources of `charm.land/bubbletea/v2@v2.1.2` and `charm.land/lipgloss/v2@v2.1.1` in the module cache.

## R-01 No new dependency

- **Decision:** Build the layout with the two libraries 012 already pins: Lip Gloss v2 for borders (`NormalBorder`, `ASCIIBorder`), sizes and joins (`JoinHorizontal`, `JoinVertical`), and Bubble Tea v2 for mouse input (`View.MouseMode`, `MouseClickMsg`, `MouseWheelMsg`).
- **Rationale:** Both exist in the pinned versions (`lipgloss/v2 borders.go:223,277`, `join.go:28,116`; `bubbletea/v2 mouse.go:71–113`, `cursed_renderer.go:152`). Constitution III and the 012 dependency policy (R-01 of 012) are satisfied with no change to `go.mod`.
- **Alternatives considered:** `bubbles/viewport` and `bubbles/list` for scrolling panels. They would add a module for behavior the cockpit already has (cursor and scroll per area), and their key handling would compete with F012-FR-013's keymap. Rejected.

## R-02 Panels are a presentation over the existing areas

- **Decision:** Keep `areaID`, the area data (`features`, `lineAreas`, `advisor`), the per-area `cursor` and `filters`, the modes, `Source`, `Runner` and `Action` unchanged. Add a `panelID` (0–6) with a `focus`, and a fixed mapping from panel to area: [1]→Dashboard, [2]→Features, [3]→Environment or Agents (by sub-tab), [4]→Repository, [5]→Advisor. `m.area` keeps its meaning, "the area whose detail and actions apply", and becomes the area of the last focused list panel ([1]–[5]); focusing [0] or [6] leaves it as it is. Help stops being an area: `?` already opens the help overlay, and the palette's "Help" entry opens it too. The palette keeps one "Go to" entry per remaining area, Environment and Agents included (each focuses [3] on its sub-tab), plus "Go to Detail" and "Go to Command log" (F012-FR-014, analysis C1).
- **Rationale:** F018-FR-009 and FR-020 require the content and the actions to be 012's unchanged. Keeping `m.area` as the "detail source" makes F018-FR-010 ("the main panel shows the item selected in the panel that last had the focus among [1]–[5]") a consequence of the existing code: `areaActions`, `selectedRow`, the palette, `startAction` and the review keep working unmodified, and so do their tests.
- **Alternatives considered:** Replacing `areaID` by `panelID` everywhere. It touches every action, filter and test for no user-visible gain. Rejected.

## R-03 One pure layout function serves drawing and mouse

- **Decision:** `layout(width, height int, focus panelID) layoutPlan` computes, from the window size alone, whether the layout is full or single and the rectangle of every visible panel. `View` draws with it; `Update` hit-tests mouse events with the same function and the same model, so a click maps to exactly what is drawn. Each panel renderer returns its lines together with the row index each line shows (`-1` for non-row lines) and its scroll offset, so a click on a line selects the row drawn there.
- **Geometry (full layout, ≥100×30):** one bottom line for keys and version; left column width `max(34, width/3)`; right column the rest. Left heights: Status 8 rows (6 content lines: the five 012 Dashboard rows and the evaluation time, without `dashboardBody`'s leading blank line and trailing key hint, which the bottom line replaces); the remaining rows are split among Features, Environment - Agents, Repository and Advisor with weights 2:1:1:1, remainder to Features. Right heights: Command log `max(6, (height-1)/4)` rows, main panel the rest. Every height includes the two border rows.
- **Geometry (single layout, 80×24 to below 100×30):** one title line naming the focused panel and listing `0`–`6` with the focused number marked, the focused panel full width below it, and the bottom key line. In detail, form, review, palette and help modes the main panel is drawn, whatever the focus, because that is where those modes live (F018-FR-010).
- **Initial focus (analysis I1):** [2] Features.
- **Rationale:** A pure function is unit-testable with table tests at the boundaries (99×29, 100×30, 80×24) and makes SC-007 a property of the model (nothing depends on the previous size). Fixed weights are the simplest arrangement that keeps four 2-line panels and an 8-line feature list at 100×30.
- **Features columns (analysis A1):** the panel's table is 012's `alignColumns` over FEATURE and STATE, then NEXT, AGENT, AVAILABILITY, SOURCE added one at a time while the aligned line still fits the inner width; a column is never cut. The main panel shows the selected row as `label: value` lines before `Detail`.
- **Alternatives considered:** Expanding the focused left panel (as some panelled tools do). It moves every panel on each focus change, which breaks click targets between a draw and the next click. Rejected; it can be revisited without a spec change, since F018's assumption allows refining proportions.

## R-04 Focus marker without colour or Unicode

- **Decision:** The focused panel's border uses colour 2 (green) and bold, and its title begins with `>`: `>[2] Features`; an unfocused title is ` [2] Features`. The current sub-tab is shown in brackets inside the title, `[3] [Environment] Agents`. Borders are `NormalBorder` by default and `ASCIIBorder` when `Config.ASCII` is true.
- **Rationale:** F018-FR-003 and FR-006 need a marker that is not colour and not Unicode; `>` is already the cockpit's selection marker. Colour is downsampled or removed by Bubble Tea's colour profile detection, which already honours `NO_COLOR` and dumb terminals, so the cockpit needs no colour switch of its own.
- **ASCII detection:** `internal/app` sets `Config.ASCII` when none of `LC_ALL`, `LC_CTYPE`, `LANG` (first non-empty, in that order, as POSIX resolves the locale) names UTF-8 (case-insensitive `utf-8` or `utf8`). The cockpit itself may not read the environment (boundary test, `forbiddenImports` includes `os`), and only a boolean crosses the boundary, never an environment value (F012-FR-018). In ASCII mode, the cockpit's own `…` and `×` are written `...` and `x`. The check is a pure function `utf8Locale(getenv func(string) string) bool`; `cockpitConfig` passes `os.Getenv` and tests pass a map lookup (analysis U2).
- **Alternatives considered:** Querying the terminal for Unicode support. No portable query exists. Rejected.

## R-05 Keys

- **Decision:** In browse and detail modes, `0`–`6` focus that panel and return to browse mode; `]` and `[` change the sub-tab of the focused panel (only [3] has sub-tabs; elsewhere they do nothing). `Tab`/`Shift-Tab` cycle the focus 0→1→…→6→0. When [0] is focused, `j`/`k` scroll the main panel and `Enter` opens the detail of `m.area` exactly as before; when [6] is focused, `j`/`k` scroll the log. In filter, form and palette modes these keys stay text, because those modes route every key to their input before the browse switch is reached (`handleKey`, model.go), which already satisfies F018-FR-014; tests prove it.
- **Rationale:** No key in 012's keymap uses digits or brackets, so nothing is rebound (checked in `keys.go` and `browseKey`/`detailKey`). The cycle order equals the panel numbers, as F018 User Story 2 asks.

## R-06 Mouse

- **Decision:** `View.MouseMode` is `MouseModeCellMotion` in every mode except running, where it is `MouseModeNone`. Handled events: left `MouseClickMsg` and `MouseWheelMsg` (up/down); `MouseReleaseMsg` and motion are ignored.
  - browse/detail: a click focuses the panel under the pointer; on a row line it also selects the row; on a sub-tab name in a title it selects that sub-tab; in detail mode, a click on an action line moves `actionCursor` only.
  - review: a click on `[ Back ]` or `[ Confirm ]` sets `confirmFocused` only. Running still requires `Enter` with Confirm focused (`reviewKey`).
  - filter, form, palette, help: clicks are ignored, so typed text is never discarded.
  - wheel: scrolls the panel under the pointer by one line per event, focus unchanged.
  - too small or width 0: every mouse event is ignored, as keys are.
- **Restoration:** Bubble Tea's renderer writes `ESC[?1002l ESC[?1003l ESC[?1006l` when it stops (`cursed_renderer.go:223–229`), which happens on `tea.Exec` (`releaseTerminal`) and on exit, and re-enables the mode from the last view when it restarts (`cursed_renderer.go:152–157`). F018-FR-018 is therefore met by the library; the PTY test proves it on the real binary (R-09).
- **Rationale:** F018-FR-017 makes a click a focus change only; reusing `reviewKey` as the sole path to `tea.Exec` keeps 012's single-entry guarantee (R-06 of 012) intact. Cell-motion mode reports clicks and wheel without the traffic of all-motion mode.
- **Alternatives considered:** A double click to confirm. Forbidden by F018-FR-017. Rejected.

## R-07 Command log

- **Decision:** A slice of at most 200 entries plus a dropped counter, held in the model. Before `tea.Exec`, `reviewKey` keeps the sanitized `Runner.Preview(args)` in the model; `commandReturned` appends `{Ended: cfg.Now(), Command, Outcome}` where the outcome is `exit 0`, `exit N` (`CommandExit.Code`), `terminated by a signal` (`CommandExit.Signaled`) or `could not be launched` (any other error), the same classification `commandReturned` already makes for the status line. The log is drawn oldest first, newest at the bottom, and scrolls to the newest after each entry.
- **Rationale:** F018-FR-011 and F012-FR-017: memory only, the command's own outcome, the text the review already showed. No new authority, no file.

## R-08 Version in the key line

- **Decision:** `Config.Version` is set by `internal/app` from `internal/version.Version`, the value `ai-dev version` reports, and drawn right-aligned on the bottom line as `ai-dev <version>`; when the line is too narrow, the keys are truncated first, then the version.
- **Rationale:** The cockpit cannot import `internal/` (boundary test).

## R-09 Testing

- **Model tests** (`internal/cockpit`): table tests of `layout` at 79×23, 80×24, 99×29, 99×30, 100×29, 100×30, 160×50; focus and sub-tab keys in every mode; digits and brackets as text in filter, form and palette; mouse hit-tests for every panel, row, sub-tab and review button; a property test that sends every key and every click/wheel position, in every mode, over the fixture actions, and asserts no `tea.Exec` command is returned except by `Enter` with Confirm focused (SC-004); resize sequences preserving state (SC-007); hostile-string fixtures in titles, rows and log entries, asserting no escape byte reaches `View().Content` except Lip Gloss's own SGR, and every rendered line has the window's display width (SC-006); log cap and outcomes.
- **Content parity** (SC-003): the existing 012 fixture tests compare each area's lines with the panel's content (borders stripped), so 012's parity evidence carries over.
- **PTY test** (`internal/app`): extend `TestCockpitRestoresTheTerminalInPTY` to check `ESC[?1002h` is written at start and `ESC[?1002l` and `ESC[?1006l` on every exit path; extend `TestCockpitRunsTheAgentInPTY` to check the reset appears before the fake agent's output and the set after it returns (SC-005).
- **Performance:** keep `bench_test.go`'s 50-feature benchmark under 50 ms per key, now with the full layout at 160×50 (SC-002).
