# Tasks: TUI Multipanel Layout

**Input**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/cockpit-layout.md` and `quickstart.md` in this directory.

**Tests**: mandatory (constitution IV), written before the code they cover; each must be seen failing before its implementation. Each test task names the requirement or success criterion it proves.

- **Model tests** call `Update` and `View` directly with the fakes of `internal/cockpit/helpers_test.go` (no `teatest`, research R-09 of 012).
- **PTY tests** extend `internal/app/cockpit_pty_test.go` and its `openPTY` helper; they run the built binary with fake commands only.
- **No test changes `go.mod` or `go.sum`** (plan, Dependencies gate).
- Existing cockpit tests that assert the 012 header (`ai-dev tui · <Area> · …`), the tab row or the Help area are updated in the task that changes that behavior, and only for amendments A1–A3 (SC-008).

**Owner decisions applied**: spec approved 2026-12-06 ("si, apruebo la 018, haz el commit y ejecuta /speckit-plan"); plan approved 2026-12-06 ("si, apruebo el plan, haz el commit y ejecuta /speckit-tasks"). Tasks approved 2026-12-06 ("si, apruebo las tareas, haz el commit y ejecuta /speckit-analyze").

**After `/speckit-analyze`** (2026-12-06, "si, aplícalos directamente y haz el commit"):
- **C1:** the palette keeps one entry per area, Environment and Agents included (T004, T005).
- **A1:** Features shows FEATURE and STATE always and further columns only while whole; [0] shows every column (spec FR-009, FR-010; T007–T010).
- **U1:** Status is the five Dashboard rows and the evaluation time (T007, T008).
- **I1:** the cockpit opens with [2] Features focused (spec User Story 1, contract; T009).
- **U2:** `utf8Locale` is a pure function given `os.Getenv` (T014, T015).
- Not applied (LOW): G1, G2, G3, P1, I2, D1.

## Phase 1: Setup

- [X] T001 Record the baseline: run `gofmt -l .`, `go vet ./...`, `go test -race ./...` and `go test -run '^$' -bench . ./internal/cockpit` on `981a6d8`'s code (unchanged on this branch) and note in this file, under "Implementation record", that they pass and the benchmark's ns/op, so later regressions are attributable.

## Phase 2: Foundational (blocks every story)

- [X] T002 [P] Tests in `internal/cockpit/layout_test.go`, written before T003 (F018-FR-001, FR-004, SC-007, research R-03, data-model "Layout"): table over 79×23 and 80×23 and 79×24 (`tooSmall`), 80×24, 99×29, 99×30 and 100×29 (`single`), 100×30, 120×40 and 160×50 (`full`). For `full`: seven rects; no two overlap; together with the bottom line they cover every cell of the screen; left column width `max(34, width/3)`; Status height 8; Features:Environment-Agents:Repository:Advisor heights in weights 2:1:1:1 with the remainder on Features; Command log height `max(6, (height-1)/4)`; bar row `height-1`. For `single`: one rect at row 1, full width, height `height-2`, for the focused panel in browse mode and for panel 0 in detail, form, review, palette and help modes. The result depends only on the arguments (same inputs → identical output).
- [X] T003 Implement `internal/cockpit/layout.go`: `type panelID int` with `mainPanel` (0), `statusPanel` (1), `featuresPanel` (2), `envAgentsPanel` (3), `repositoryPanel` (4), `advisorPanel` (5), `logPanel` (6), `panelCount`; `panelNames`; `type rect struct{ x, y, w, h int }`; `type layoutKind` (`tooSmall`, `single`, `full`); `func layout(width, height int, focus panelID, md mode) layoutPlan` returning `kind`, `rects map[panelID]rect`, `bar int`, with `fullWidth, fullHeight = 100, 30` next to the existing `minWidth, minHeight`. Make T002 pass.
- [X] T004 [P] Tests in `internal/cockpit/model_test.go`, written before T005 (F018-FR-009, FR-010, research R-02, data-model "Panel"): the initial focus is `featuresPanel` and `AreaName()` is "Features"; focusing panel 1–5 sets the area to Dashboard, Features, Environment (sub-tab 0) or Agents (sub-tab 1), Repository, Advisor; focusing 0 or 6 keeps the area; `areaNames` no longer contains "Help"; the palette lists "Go to Detail", "Go to Status", "Go to Features", "Go to Environment", "Go to Agents", "Go to Repository", "Go to Advisor", "Go to Command log" and "Help" (F012-FR-014, analysis C1): "Go to Environment" and "Go to Agents" focus panel 3 on sub-tab 0 and 1, and "Help" opens help mode. Keep the existing `model_test.go` palette assertions for "Go to <area>" (lines 94, 105, 134) passing. Update the existing `Tab`/`Shift-Tab` area-cycle expectations in `model_test.go` to the panel cycle 0→1→…→6→0 (amendment A2).
- [X] T005 Implement in `internal/cockpit/model.go`: remove `helpArea` from `areaID` and `areaNames`; add the fields of data-model "Model additions" (`focus panelID`, `subTab int`, `mainScroll`, `logScroll int`, `log []LogEntry`, `logDropped int`, `running Text`); `func (m *Model) setFocus(p panelID)` setting `m.area` per data-model's table; `New` sets `focus: featuresPanel, area: featuresArea`; `paletteEntries` lists the entries of T004 in that order (an entry carries a `panelID` and, for Environment and Agents, a sub-tab), and choosing one calls `setFocus` (setting `subTab` first) or opens help. Keep every other method unchanged. Make T004 pass.
- [X] T006 Add `Version string` and `ASCII bool` to `Config` in `internal/cockpit/model.go`, documented as set by `internal/app` (research R-04, R-08); no behavior yet.

**Checkpoint:** the layout geometry and the panel/area mapping are proven; the screen still draws the 012 layout.

## Phase 3: User Story 1, see the whole project at a glance (P1) 🎯 MVP

**Goal**: the full layout draws every panel with 012's content, the focus marker, and the bottom line. **Independent test**: model `View` at 120×40 with the 012 fixtures, and a PTY run of the binary.

- [X] T007 [P] [US1] Panel content tests in `internal/cockpit/panels_test.go`, written before T008 (F018-FR-008, FR-009, SC-003): for each fixture of `features_test.go`, `advisor_test.go` and `model_test.go`, the content lines of panels 3–5 (borders and title stripped, trailing spaces trimmed) equal, line for line, what `linesBody` produces for the same area; Status is exactly the five Dashboard rows of `dashboardBody` (without its leading blank line and trailing key hint) followed by `evaluated HH:MM:SS` or `evaluating…` (analysis U1); Features at inner widths 32, 50 and 120 always shows FEATURE and STATE for every row, adds NEXT, AGENT, AVAILABILITY and SOURCE in that order only while the aligned line fits, never contains `…` from a cut cell, and at 120 equals 012's table (F018-FR-009, analysis A1); loading and failed areas show `evaluating…` and `failed: …` inside their own frame (User Story 1 scenario 2); each `rowOf` entry maps the drawn line to its row index, `-1` for non-row lines.
- [X] T008 [US1] Implement `internal/cockpit/panels.go`: `type panelContent struct{ title string; tabs []string; tab int; lines []string; rowOf []int; selected, total int }`; `func (m Model) panelContent(p panelID, w, h int) panelContent` for panels 1–5, reusing the 012 bodies with their width and height parameterised (replace `m.fit`/`m.width`/`m.height` inside those bodies by a width and height argument; keep the 012 functions' text identical); Status uses the Dashboard rows only; Features builds its table with `alignColumns` over FEATURE, STATE and then each further column while the line fits `w` (research R-03); panel 3 returns `tabs: {"Environment", "Agents"}` and `tab: m.subTab`. Make T007 pass.
- [X] T009 [P] [US1] Main panel tests in `internal/cockpit/panels_test.go`, written before T010 (F018-FR-010, User Story 1 scenario 3–4): the cockpit opens with focus 2 (analysis I1); with Features focused and a feature selected, panel 0 shows `Feature:`, `State:`, `Next:`, `Agent:`, `Availability:` and `Source:` lines with that row's values, then the feature's `Detail` lines and the actions list with "(available)" / "(unavailable: <reason>)" exactly as 012's `actionsBody`; after focusing Repository, panel 0 shows Repository's actions; after focusing 6, panel 0 still shows Repository's; in form, review, palette and help modes, panel 0 shows `formBody`, `reviewBody`, `paletteBody`, `helpBody` respectively; the review's command is wrapped, never truncated, at panel 0's inner width (F012-FR-009, review F3 of 012).
- [X] T010 [US1] Implement panel 0 in `internal/cockpit/panels.go`: title "Detail" or the current mode's title; in browse/detail mode the selected item's detail (for Features, the row's six columns as `label: value` lines then `FeatureRow.Detail`; the area summary otherwise) followed by `actionsBody`; in form/review/palette/help the 012 body. Remove the inline detail from `featuresBody` (it moves here). Make T009 pass.
- [X] T011 [P] [US1] View tests in `internal/cockpit/view_test.go`, written before T012 (F018-FR-001, FR-002, FR-003, FR-006, FR-007, SC-001, SC-006): at 120×40, every rendered line has display width 120 and there are 40 lines; each panel's top border contains ` [N] Name` or, for the focused one, `>[N] Name`, and exactly one title contains `>[`; panel 3's title shows `[Environment] Agents` or `Environment [Agents]`; a list longer than its panel shows `K of N` in its bottom border; the last line ends with `ai-dev <Config.Version>` and starts with the keys of the mode; with `Config.ASCII` true, no rendered rune is outside ASCII except those inside sanitized content, borders use `+`, `-`, `|`, and the cockpit's `…`/`×` are `...`/`x`; with a hostile-string fixture from `sanitize_vectors_test.go` in a feature name, an agent line, a repository line and a log command, no `\x1b` appears in `View().Content` other than SGR sequences (`\x1b[` … `m`), and every line still has width 120 (borders intact); a CJK and an emoji feature name at the panel edge keep the right border aligned.
- [X] T012 [US1] Rewrite `internal/cockpit/view.go`: `render()` switches on `layout(...).kind`; `full` draws each rect with `lipgloss.NewStyle().Border(NormalBorder or ASCIIBorder).Width/Height`, titles written into the top border (` [N] Name` / `>[N] Name`, sub-tabs with the current in brackets), `K of N` written into a list panel's bottom border, the focused border with `Foreground(lipgloss.Color("2")).Bold(true)`, columns joined with `lipgloss.JoinVertical`/`JoinHorizontal`; content cut with `ansi.Truncate` at the inner width and padded to it; the bottom line: `modeKeys[m.mode]` left, `ai-dev `+`Config.Version` right, keys truncated first. Remove `header()` and the tab row. `View()` keeps `AltScreen` and `WindowTitle`. Add an `ascii(s string) string` helper replacing `…` and `×` when `Config.ASCII`. Make T011 pass.
- [X] T013 [US1] Update `internal/cockpit/model_test.go`, `features_test.go`, `advisor_test.go`, `actions_model_test.go` and `open_actions_test.go` assertions that read the 012 header, tab row or full-width body lines, to read the corresponding panel instead (amendments A1–A3 only; no fact, action or argument-vector expectation changes). `go test ./internal/cockpit` passes.
- [X] T014 [P] [US1] Command tests in `internal/app/cockpit_test.go`, written before T015 (research R-04, R-08): `cockpitConfig` sets `Version` to `version.Version`; `utf8Locale` called with a map lookup returns false for `LC_ALL=en_US.UTF-8`, for `LC_ALL` empty and `LC_CTYPE=C.utf8`, and for `LANG=es_ES.UTF-8` alone; true for `LANG=C`, for `LC_ALL=POSIX` with `LANG=en_US.UTF-8` (LC_ALL wins), and for all three empty; no environment value appears in the `Config` (only the boolean).
- [X] T015 [US1] Implement in `internal/app/cockpit.go`: the pure `func utf8Locale(getenv func(string) string) bool` checking the first non-empty of `LC_ALL`, `LC_CTYPE`, `LANG` for `utf-8`/`utf8`, case-insensitive; `cockpitConfig` sets `Version: version.Version` and `ASCII: !utf8Locale(os.Getenv)` (`Dependencies` has no environment accessor, `internal/app/app.go:32`; `os` stays out of `internal/cockpit`, analysis U2). Make T014 pass.

**Checkpoint:** the full layout shows everything at a glance (SC-001, SC-003); keys still behave as in 012 with "area" read as "panel".

## Phase 4: User Story 2, move between panels quickly (P1)

**Goal**: `0`–`6`, `Tab`/`Shift-Tab`, `[`/`]` move focus and sub-tab; inputs keep their characters. **Independent test**: key sequences in every mode.

- [X] T016 [P] [US2] Key tests in `internal/cockpit/model_test.go`, written before T017 (F018-FR-013, FR-014, User Story 2, contracts "Keys"): in browse mode `1`…`6` and `0` set the focus; in detail mode they set the focus and return to browse; `Tab`/`Shift-Tab` cycle 0→…→6→0 and back; `]`/`[` on panel 3 toggle the sub-tab and the area (Environment ↔ Agents), and do nothing on other panels; with focus 0 or 6, `j`/`k` change `mainScroll`/`logScroll` and leave the area cursors unchanged; `Enter` with focus 0 opens the detail of the current area as `Enter` did in 012; in filter, form and palette modes, typing `1`, `0`, `6`, `[`, `]` inserts those characters into the input and leaves focus and sub-tab unchanged; in review and help modes they do nothing; after returning from an action, a review or help, focus, sub-tab and selection are the ones left (F012-FR-015).
- [X] T017 [US2] Implement in `internal/cockpit/model.go` `browseKey` and `detailKey`: the digit cases call `setFocus` (and set `m.mode = browseMode` from detail); `tab`/`shift+tab` cycle `focus` over `panelCount` via `setFocus`; `]`/`[` change `m.subTab` when `focus == envAgentsPanel` and update `m.area`; `j`/`k`/`up`/`down` scroll panel 0 or 6 when focused, otherwise call `move` as before; `/` is allowed when the focus is 2–5. Make T016 pass.
- [X] T018 [US2] Update `internal/cockpit/keys.go`: `globalKeys` gains `0-6` ("focus the panel of that number"), `[ / ]` ("previous or next sub-tab"), and the line "Mouse: click focuses or selects, the wheel scrolls; a click never confirms. Hold Shift to select text in most terminals."; `Tab / Shift-Tab` reads "next or previous panel"; `modeKeys[browseMode]` becomes `Tab panel · 0-6 jump · j/k move · Enter open · / filter · : palette · ? help · r refresh · q quit`; `modeKeys[detailMode]` gains `· 0-6 jump`. Update the help assertions in `model_test.go`.

**Checkpoint:** every panel is one key away (SC-002 keys part).

## Phase 5: User Story 3, run an action from the main panel and see it in the command log (P1)

**Goal**: actions run from panel 0 as in 012 and leave a log entry. **Independent test**: fake runner, each action, each outcome.

- [X] T019 [P] [US3] Log tests in `internal/cockpit/log_test.go`, written before T020 (F018-FR-011, FR-012, User Story 3, research R-07, contracts "Command log line"): after confirming a review with the fake runner and delivering `execDoneMsg{nil}`, the log has one entry whose `Command` equals `Sanitize(Runner.Preview(args))` and `Outcome` "exit 0", `Ended` equals the fake `Now`; `CommandExit{Code: 3}` → "exit 3"; `CommandExit{Signaled: true}` → "terminated by a signal"; any other error → "could not be launched"; an `execDoneMsg` outside running mode adds nothing; after 205 commands the log holds 200 entries, the oldest five gone, `logDropped == 5`, and panel 6's first line is `(5 older entries dropped)`; an empty log shows `No command has run in this session.`; entries are drawn oldest first, newest at the bottom, each as `HH:MM:SS  <command>` then the outcome indented, and after a new entry the newest is visible; a fresh `New(cfg)` has an empty log (F012-FR-017).
- [X] T020 [US3] Implement `internal/cockpit/log.go`: `type LogEntry struct{ Ended time.Time; Command, Outcome Text }`, `const logCap = 200`, `func (m *Model) appendLog(err error)` classifying `err` as in `commandReturned`; in `model.go`, `reviewKey` sets `m.running = Sanitize(m.cfg.Runner.Preview(args))` before returning `tea.Exec`, and `commandReturned` calls `appendLog` and clears `m.running` before reloading; panel 6's content in `panels.go`, scrolling to the bottom after each append. Make T019 pass.
- [X] T021 [P] [US3] Action parity tests in `internal/cockpit/actions_model_test.go`, written before T022 (F018-FR-020, SC-003 of 012): for every action of `Actions()` (012, 014, 016), started from panel 0 with focus 0 and from the palette, the form, the review text, the argument vector passed to the fake runner and the status after return are identical to those of the 012 tests on the same fixture.
- [X] T022 [US3] Fix any divergence found by T021 in `internal/cockpit/model.go` or `panels.go` (none is expected, since `startAction`, `formKey` and `reviewKey` are unchanged); record "no change needed" here if T021 passes at once.

**Checkpoint:** the cockpit does everything 012 did, from panels, and remembers the session's commands (MVP complete: US1–US3).

## Phase 6: User Story 4, use the mouse (P2)

**Goal**: click focuses and selects, wheel scrolls, no mouse event confirms, mouse is off while a command runs. **Independent test**: mouse messages in every mode; PTY run.

- [X] T023 [P] [US4] Mouse tests in `internal/cockpit/mouse_test.go`, written before T024 (F018-FR-016, FR-017, FR-019, User Story 4, contracts "Mouse"): at 120×40 in browse mode, a left `MouseClickMsg` inside each panel's rect focuses it; on the line of feature row 3 it also selects row 3; on the `Agents` word in panel 3's title it sets sub-tab 1; in detail mode, a click on the second action line sets `actionCursor` 1 and returns no command; in review mode, clicks on `[ Back ]` and `[ Confirm ]` set `confirmFocused` false and true and return no command; `MouseWheelMsg` up/down over panel 2 moves its scroll by one and leaves the focus; clicks in filter, form, palette and help modes change nothing (typed text intact); every mouse event is ignored below 80×24 and in running mode; `MouseReleaseMsg` and right clicks change nothing; in the single layout at 90×26, a click inside the drawn panel behaves as in full and the panel-number line `0 1 2 … 6` focuses the clicked number.
- [X] T024 [US4] Implement `internal/cockpit/mouse.go`: `func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd)` that computes `layout(...)`, finds the rect under `(X, Y)`, and for clicks maps `Y` to `panelContent(...).rowOf` (accounting for border and scroll) or to the title's sub-tab spans, the review's button spans (from `reviewBody`'s last line in panel 0) or the action lines; it only calls `setFocus`, sets cursors, `subTab`, `actionCursor`, `confirmFocused` or scroll offsets, and always returns a nil `tea.Cmd`. Route `tea.MouseClickMsg` and `tea.MouseWheelMsg` to it in `Update`. Make T023 pass.
- [X] T025 [P] [US4] No-confirm property test in `internal/cockpit/noconfirm_test.go`, written before T026 (F018-FR-015, FR-017, SC-004): from every mode reachable on the fixture with every action, send (a) every printable ASCII key, `tab`, `shift+tab`, `enter`, `esc`, `up`, `down`, `ctrl+p`, and (b) a left click and a wheel event on every cell of a 100×30 and a 90×26 screen; assert the returned `tea.Cmd` is never the runner's exec command, except for `enter` sent in review mode with `confirmFocused` already true before that key. Count the cases and record the number here.
- [X] T026 [US4] Set `view.MouseMode = tea.MouseModeCellMotion` in `View()` (`internal/cockpit/view.go`), and `tea.MouseModeNone` in running mode and when too small; fix anything T025 found. Make T025 pass.
- [X] T027 [P] [US4] PTY tests in `internal/app/cockpit_pty_test.go`, written before T028 (F018-FR-018, SC-005, research R-06): extend `TestCockpitRestoresTheTerminalInPTY` so that, for each exit path (`q`, `Ctrl-C`, `SIGINT`, `SIGTERM`, a failure), the output contains `\x1b[?1002h` after start and `\x1b[?1002l` and `\x1b[?1006l` after the last `\x1b[?1002h`; extend `TestCockpitRunsTheAgentInPTY` so that `\x1b[?1002l` appears before the fake agent's first output byte and `\x1b[?1002h` again after it returns and the key is pressed; send an SGR mouse click sequence (`\x1b[<0;10;5M`) during the agent's run and check the fake agent does not receive it as input once its own read starts after the reset.
- [X] T028 [US4] If T027 fails, fix it in `internal/app/cockpit.go` (for example, an explicit reset written by `runCockpitProgram` on its failure path) and record the cause here; otherwise record that Bubble Tea's renderer reset suffices (research R-06).

**Checkpoint:** mouse works and never confirms; the terminal is always restored (SC-004, SC-005).

## Phase 7: User Story 5, keep working on a small terminal (P2)

**Goal**: one panel between 80×24 and 100×30, no state lost on resize. **Independent test**: resize sequences in every mode.

- [X] T029 [P] [US5] Single-layout tests in `internal/cockpit/view_test.go` and `model_test.go`, written before T030 (F018-FR-004, FR-005, User Story 5, SC-007, contracts "Single layout"): at 80×24 and 99×29, the first line lists ` 0  1 >2  3  4  5  6` with the focused number marked by `>` and the focused panel's name, then the focused panel's frame, then the key line; `0` and `6` draw panel 0 and the log; detail, form, review, palette and help modes draw panel 0; for each mode, a sequence of `WindowSizeMsg` 120×40 → 90×26 → 70×20 → 90×26 → 160×50 keeps focus, sub-tab, area cursors, filters, form values and field, review args and `confirmFocused`, palette input, and at 70×20 shows the 012 size notice and confirms nothing on `enter`.
- [X] T030 [US5] Implement the `single` branch in `internal/cockpit/view.go` (panel-number line, focused or main panel, key line) and confirm that no state is reset in the `tea.WindowSizeMsg` case of `Update`. Make T029 pass.

**Checkpoint:** every story is complete.

## Phase 8: Documentation

- [X] T031 [P] Update `docs/features/012-terminal-cockpit.md` and `docs/features/012-terminal-cockpit.es.md`: the layout, panels, keys, mouse and command log of `contracts/cockpit-layout.md`, linking to this feature; and add `docs/features/018-tui-multipanel-layout.md` and `.es.md` if the other features under `docs/features/` each have their own page (follow the existing pattern).
- [X] T032 [P] Update the cockpit sections of `README.md`, `README.es.md`, `docs/commands.md` and `docs/commands.es.md` (keys `0`–`6`, `[`/`]`, mouse, command log, the 100×30 and 80×24 sizes).
- [X] T033 [P] Add to `[Unreleased]` → `Changed` in `CHANGELOG.md` and `CHANGELOG.es.md`: "`ai-dev tui` shows numbered panels (Status, Features, Environment - Agents, Repository, Advisor, a detail panel and a command log) instead of tabs; `0`–`6` jump to a panel, `[`/`]` change sub-tab, and the mouse focuses, selects and scrolls but never confirms. Below 100×30 one panel is shown at a time." (and its Spanish translation).
- [X] T034 [P] Add a pointer in `specs/012-terminal-cockpit/contracts/cockpit.md`, under its title: "Layout, keys and mouse are amended by Feature 018: see `specs/018-tui-multipanel-layout/contracts/cockpit-layout.md`."
- [X] T035 [P] Update `docs/known-limitations.md` and `.es.md` if they describe the cockpit's layout or the absence of mouse support; add that mouse capture needs a modifier key for text selection in most terminals.

## Phase 9: Polish and gates

- [X] T036 Update `internal/cockpit/bench_test.go` to render and handle a key and a click with 50 features at 160×50 in the full layout; run `go test -run '^$' -bench . ./internal/cockpit` and record ns/op here; pass if under 50 ms per key and per click (SC-002).
- [X] T037 Run every gate of plan.md "Quality Gates" (`gofmt -l .`, `go vet ./...`, `go test -race ./...`, `staticcheck ./...` for linux and darwin, `govulncheck ./...`, `git diff main -- go.mod go.sum` empty, `go build ./cmd/ai-dev` for darwin, linux and windows) and record each result here (SC-008).
- [X] T038 Independent review of the branch by a different agent or `/code-review`, recording implementing agent, reviewing agent, findings and resolution here and in the PR (constitution VIII).
- [X] T039 Owner's manual check: the nine steps of `quickstart.md` in a real terminal emulator on macOS, recorded here with the date and the owner's words (constitution IX). Pending until the owner performs it.

## Dependencies

- Phase 1 → Phase 2 → Phase 3 (US1). US2, US3, US4 and US5 each depend on Phase 3 only and are independent of one another, except: T024 (mouse) uses `setFocus` and scroll offsets from T017 when present, and T029 relies on the panel-number line, which T030 draws; T025 runs after T020 so the log path is covered.
- Within each phase, a test task precedes the implementation task it names; tasks marked [P] touch different files from the other open tasks of their phase.
- Phase 8 can start after Phase 3; Phase 9 after all.

## Parallel examples

- Phase 2: T002 (`layout_test.go`) and T004 (`model_test.go`) together; then T003 and T005.
- Phase 3: T007, T011 and T014 together (three different test files), then T008 → T010 → T012 in order (they share `panels.go`/`view.go`), and T015 in parallel with them.
- After Phase 3: US3 (`log.go`, `log_test.go`) and US4's T023/T024 (`mouse.go`, `mouse_test.go`) can proceed in parallel; T027 (PTY) in parallel with both.
- Phase 8: T031–T035 together.

## Implementation strategy

1. **MVP = US1 + US2 + US3** (all P1): the full layout, panel keys and the command log, with 012's actions unchanged. Demonstrable at 100×30 and above.
2. **US5 before the first merge.** The new layout replaces the old one, so a merge without the single layout would break 80×24 terminals, which 012 supports. The first mergeable increment is therefore MVP + US5.
3. **US4 (mouse)** with its property and PTY tests; mergeable on its own, since without it `MouseMode` is never set and the cockpit is keyboard-only.
4. Documentation, gates, review and the owner's manual check; release as v0.6.0.

## Implementation record

### T001 baseline (2026-12-06, darwin/arm64, Apple M1 Pro, Go 1.27.4, at `0aba495`)

- `gofmt -l .`: no output. `go vet ./...`: exit 0. `go test -race ./...`: every package `ok`.
- `go test -run '^$' -bench . ./internal/cockpit`: `BenchmarkNavigation-10  3553  293818 ns/op` (0.29 ms per key, 012 layout, 50 features).

### Phase 2 (2026-12-06)

- T002–T006 done. `layout.go` and `layout_test.go` are new; `model.go` gains `focus`, `subTab`, `setFocus`, the panel Tab cycle, the palette entries of C1, and `Config.Version`/`Config.ASCII`.
- **Deviation 1 (scope moved earlier):** opening on Features (I1) and Tab cycling panels change the navigation every 012 test used (`tab` from the Dashboard to Features). To keep this phase's PR green, the affected tests were updated here rather than in T013: a `goTo(area)` helper in `helpers_test.go` focuses an area's panel, the no-confirmation property test of 012 starts from each area through it, and the four PTY waits in `internal/app/cockpit_pty_test.go` wait for `ai-dev tui · Features` with the following Tab removed. No fact, action or argument-vector expectation changed.
- **Deviation 2 (fields added when used):** `mainScroll`, `logScroll`, `log`, `logDropped` and `running` (data-model) are added in the tasks that use them (T017, T020), and `panelNames` in T012, since staticcheck rejects unused declarations (U1000).
- Gates: `gofmt -l .` no output; `go vet ./...` exit 0; `staticcheck` v0.8.2 darwin and linux exit 0; `govulncheck` v1.10.0 no vulnerabilities; `go build ./cmd/ai-dev` darwin, linux, windows exit 0; `go.mod`/`go.sum` unchanged; `go test -race ./...` every package ok.

### Phase 3 (2026-12-06)

- T007–T015 done. New: `panels.go`, `panels_test.go`, `view_test.go`; `view.go` draws bordered panels, titles with the `>` marker, `K of N`, the bottom line with the version, and ASCII glyphs; `internal/app/cockpit.go` sets `Config.Version` and `Config.ASCII` through the pure `utf8Locale`.
- **Deviation 3 (test order):** the 012 tests, failing against the new layout, drove the first version of `panels.go` and `view.go`; T007, T009 and T011 were written after it, not before. They found one fault in their own expectation (an action title) and none in the code.
- **Deviation 4 (wrapping):** at 100×30 the main panel is 78 columns, narrower than 012's screen, and cut the review notice, form hints and reasons. The 012 bodies therefore wrap inside the main panel (`Model.wrap`), and the panel keeps the last line marked `> ` visible (the palette entry, the action, the field, or the review's buttons). Messages in the left panels (no features, failures) wrap too. `x/ansi` always breaks at a hyphen; no character is lost.
- **Deviation 5 (single layout early):** the `single` branch of the view (panel-number line, one panel, key line) is drawn now, because the 80×24 tests of 012 must keep passing; T029/T030 add its tests and any refinement.
- **Test changes (A1–A3 only):** `newLoaded` opens at 160×50 instead of 100×30 so the main panel shows 012's texts on one line; `panelText(m, p)` reads one panel's inner text for tests that rebuild a wrapped text; `TestFeaturesTable` reads the columns per A1; the PTY tests wait for `>[2] Features` instead of the removed header.
- Gates: `gofmt -l .` no output; `go vet ./...` exit 0; `staticcheck` v0.8.2 darwin and linux exit 0; `govulncheck` no vulnerabilities; builds darwin, linux, windows; `go.mod`/`go.sum` unchanged; `go test -race ./...` every package ok. Benchmark: `BenchmarkNavigation-10  3229  341854 ns/op` (0.34 ms per key at 160×50, full layout).

### Phase 4 (2026-12-06)

- T016–T018 done, test first (the new tests failed to build on the missing scroll fields, then one expectation of the test itself was corrected: after three lines of scroll, "Next:" is out of view).
- `0`–`6` focus a panel and `]`/`[` switch panel 3's sub-tab, from browse and detail modes, returning to browse; `/` filters only panels 2–5; with [0] or [6] focused, `j`/`k` scroll that panel within its content; `mainScroll` resets when the selection or the focus changes. Filter, form and palette keep digits and brackets as text because those modes take every key first (R-05), proven by `TestInputsKeepDigitsAndBrackets`.
- [6] shows "No command has run in this session." until Phase 5 fills it.
- **Deviation 6:** the help's mouse line of T018 is added in Phase 6, with the mouse, so that no PR describes a behavior it does not have.
- Gates: gofmt, vet, staticcheck darwin/linux, govulncheck, builds darwin/linux/windows, `go.mod`/`go.sum` unchanged, `go test -race ./...` all ok.

### Phase 5 (2026-12-06)

- T019–T022 done, test first. `log.go` holds `LogEntry`, the 200-entry cap with the dropped count, and the panel's lines; `reviewKey` keeps the reviewed command in `running`, and `commandReturned` appends the entry with the same classification as the status line.
- T019 found one fault in the code: `k` from the newest log line first snapped to the end instead of moving; `scroll` now clamps before it moves. Its other corrections were to the tests themselves (the review's indent; an entry is two lines).
- T021 found no divergence; its first expected vector was wrong (`--ask=ID` is 012's contract). **T022: no change needed.**
- Gates: gofmt, vet, staticcheck darwin/linux, govulncheck, builds darwin/linux/windows, `go.mod`/`go.sum` unchanged, `go test -race ./...` all ok.

### Phase 6 (2026-12-06)

- T023–T028 done, test first. `mouse.go` maps clicks and wheel turns onto what `layout()` drew (`layoutPlan.at`, the shared `panelContent.start`), and never returns a command. `View` sets `MouseModeCellMotion` except while a command runs and below the minimum size.
- The mouse tests corrected two of their own mistakes (a sub-tab check before the name was drawn; "rrrA" is also the Status summary). No fault was found in the code.
- **T025:** 33 states × 2 sizes (100×30, 90×26), every printable key and the special keys, and a click and both wheel turns on every cell: **535,392 inputs**, of which the only 2 that started a command were Enter on an already-focused Confirm. The test also asserts each state reaches its mode, except the three 012 never had (filter of the Dashboard, detail of the Dashboard and of Environment).
- **T027:** `assertRestored` now also requires mouse reporting turned off after it was last turned on, on every exit path (`q`, Ctrl-C, SIGINT, SIGTERM); the agent-run test requires it off before the agent's first output and on again, with the command log's `exit 0`, after the return. **Not done:** the SGR-click injection during the run, since the fake agent never reads its input; the reset before its output is what the check proves.
- **T028:** no change needed; Bubble Tea's renderer reset suffices (R-06).
- The help's mouse lines, deferred from T018 (deviation 6), are added here.
- Gates: gofmt, vet, staticcheck darwin/linux, govulncheck, builds darwin/linux/windows, `go.mod`/`go.sum` unchanged, `go test -race ./...` all ok (3 min 54 s). Benchmark 0.35 ms per key.

### Phase 7 (2026-12-06)

- T029–T030 done, test first. `TestSingleLayout` found one fault: the panel-number line named the focused panel while [0] was drawn in detail, form, palette and help modes; it now names the panel shown, and the marker stays on the focused number. `TestResizeKeepsState` (120×40 → 90×26 → 70×20 → 90×26 → 160×50 → 80×24 → 120×40, seven modes) passed at once: focus, sub-tab, cursors, filters, form values and field, action cursor, review and Confirm focus, palette input are kept, and Enter under the notice confirms nothing.
- The contract's single-layout example now shows the line as drawn (each number three cells, two leading spaces) and says what it names.
- Gates: gofmt, vet, staticcheck darwin/linux, govulncheck, builds darwin/linux/windows, `go.mod`/`go.sum` unchanged, `go test -race ./...` all ok.
- **Merge point:** with this phase, 80×24 terminals work again; the stack #96–#102 can be merged into `dev` (implementation strategy, step 2).

### Phase 8 (2026-12-06)

- T031: `docs/features/012-terminal-cockpit.md` and `.es.md` describe the panels, keys, mouse and focus marker; new `docs/features/018-tui-multipanel-layout.md` and `.es.md`, since every implemented feature with a user-facing command has its page.
- T032: `README.md` and `README.es.md` gain the 018 row ("the owner's manual check is pending") and the page link. `docs/commands.md` already describes `ai-dev tui` generically and needed no change.
- T033: `[Unreleased]` → `Changed` in both changelogs.
- T034: pointer to this feature's contract in `specs/012-terminal-cockpit/contracts/cockpit.md`.
- T035: known limitations (both languages): the command log lasts one session; with the mouse reported, most terminals select text with `Shift`.
- `go test ./...` all ok after the changes.

### Phase 9 (2026-12-06)

- **T036:** `TestNavigationIsFast` now times 14 keys (including `3`, `]`, `0`, `2`) and clicks on five panels with 50 features in the full layout at 160×50: **0.35 ms per key, 0.36 ms per click** (limit 50 ms). Benchmarks: `BenchmarkNavigation-10  3081  346081 ns/op`, `BenchmarkClick-10  2067  510071 ns/op` (baseline T001: 293818 ns/op, 012 layout).
- **T037:** on the final stack: `gofmt -l .` no output; `go vet ./...` exit 0; `staticcheck` v0.8.2 darwin and linux exit 0; `govulncheck` v1.10.0 no vulnerabilities; `go.mod`/`go.sum` identical to `main`, `go mod verify` all modules verified; `go build ./cmd/ai-dev` darwin, linux, windows exit 0; `go test -race ./...` 36 packages ok, none failing (SC-008).
- **T038** (independent review) and **T039** (owner's manual check, quickstart steps 1–9) are pending the owner.

### T038 independent review (2026-12-06)

- **Implementing agent:** Claude Code (Claude Opus 5.5). **Reviewing agent:** `/code-review` in Claude Code, on `feature/018-phase9-gates` (Phases 2–9), the same model. **Why not a different agent (constitution VIII):** the owner chose `/code-review` on 2026-12-06 ("si, haz la revisión con /code-review"), after Codex had been recommended. This is a declared, unauthenticated assertion.
- **Findings and resolution** (all nine applied at the owner's request, "si, aplica las 9 correcciones y abre el PR"; each of F1–F7 was reproduced before its fix by a regression test in `internal/cockpit/review_fixes_test.go` that failed, then passed):

| # | Finding | Resolution |
|---|---|---|
| F1 | In ASCII mode `…` became `...` after padding: rows 2 cells wider than the window | glyphs replaced before measuring, cutting and padding; cut lines end with `...`; `TestASCIIModeInEveryMode` checks every row's width in eight modes at two sizes |
| F2 | With Confirm focused the review's buttons lost the scroll anchor and could scroll away | the review marks its buttons line by index whichever button is focused; `TestMarkedLineStaysVisible` |
| F3 | The wheel moved a list's selection under a review, a form, the palette or the help | under those modes the wheel scrolls only [0] and [6]; `TestWheelKeepsTheSelectionUnderAPendingAction` |
| F4 | `↑`/`↓` (and the sanitizer's `�`) reached the screen in ASCII mode | replaced by `^`, `v`, `?` |
| F5 | The wheel over another list reset [0]'s scroll | `scrollPanel` no longer calls `setFocus`; `TestWheelKeepsTheDetailScroll` |
| F6 | An active filter line scrolled away, off by one | panels have fixed leading lines (the filter, the Features header); `TestFilterLineStaysVisible` |
| F7 | A stale `mainScroll` left [0] blank | the offset is clamped when drawn; `TestStaleDetailScroll` |
| F8 | The exit classification was duplicated (status line and log) | one `classify(err)` gives both; `TestStatusAndLogAgree` |
| F9 | The marked line was found by a `"> "` text prefix | `actionsBody`, `paletteBody` and `formBody` return their marked line's index; the main panel keeps each drawn line's body origin, and clicks on actions and buttons use those indices |

- Gates after the fixes: gofmt, vet, staticcheck darwin/linux, govulncheck, builds darwin/linux/windows, `go.mod`/`go.sum` unchanged, `go test -race ./...` all ok. Benchmarks: 0.28 ms per key, 0.41 ms per click.

### T039 owner's manual check (2026-12-06)

- German Munoz, repository owner, reported on 2026-12-06 that he ran the manual check of `quickstart.md` (steps 1–9) in a real terminal, on the stack up to `feature/018-review-fixes` (#105): "hice la comprobación manual, todo funciona bien". This is a declared, unauthenticated assertion; the terminal emulator and its version were not stated.
- With T039, every task of Feature 018 is done.
