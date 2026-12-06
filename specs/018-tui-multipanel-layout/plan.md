# Implementation Plan: TUI Multipanel Layout

**Branch**: `feature/018-tui-multipanel-layout` | **Date**: 2026-12-06 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/018-tui-multipanel-layout/spec.md`

## Summary

Redraw the 012 cockpit as seven numbered, bordered panels (Status, Features, Environment - Agents, Repository, Advisor, a main detail panel and an in-memory Command log) with a bottom key line and the version, degrading to one full-screen panel between 80×24 and 100×30. Add panel keys `0`–`6`, sub-tabs with `[`/`]`, and mouse focus, selection and scroll, none of which can confirm a command. The change is confined to the presentation: `internal/cockpit` gains a focus, a pure layout function, panel renderers and a log; `internal/app` passes two new configuration values. Every area's content, every action, the review and the hand-over of 012 are reused unchanged (research R-02).

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)

**Primary Dependencies**: `charm.land/bubbletea/v2` v2.1.2 and `charm.land/lipgloss/v2` v2.1.1, already pinned by 012; no new module (R-01)

**Storage**: N/A. Nothing is written; the Command log lives in memory (F018-FR-011)

**Testing**: `go test -race ./...`; model tests with `Update`/`View` directly, PTY tests for the real binary (R-09)

**Target Platform**: macOS and Linux terminals, ≥16 colours, usable without colour or Unicode; Windows refused as in 012

**Project Type**: CLI with an interactive terminal UI

**Performance Goals**: every navigation key or click answered within 50 ms with 50 features at 160×50 (SC-002)

**Constraints**: `internal/cockpit` imports no `os`, no process, file or network package and no `internal/` package (boundary test); no polling; F012-FR-016 sanitization on every drawn string

**Scale/Scope**: about 600–900 changed lines in `internal/cockpit` (mostly `view.go`, a new `layout.go`, `mouse.go`, `log.go`), about 20 in `internal/app`, tests, docs

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status |
|---|---|
| I. Specification First | PASS: spec approved by the owner on 2026-12-06, Amendments A1–A3 applied to 012's spec (`981a6d8`) |
| II. Architecture Before Framework | PASS: the layout follows from the spec's panels and sizes; the framework stays confined to `internal/cockpit`, and the data, actions and commands are untouched |
| III. Simplicity and YAGNI | PASS: no new dependency (R-01); no widget library; the existing areas, cursors, filters and modes are reused, and the panels are a mapping over them (R-02); one pure layout function serves drawing and mouse (R-03); fixed proportions, no configurable layout |
| IV. Testable by Design | PASS: layout, keys, mouse and log are pure model logic with table and property tests; the PTY tests cover mouse-mode restoration on the real binary (R-09) |
| V. Security by Design | PASS: threats are terminal injection through titles, rows and the log (same sanitizer, F012-FR-016, hostile fixtures in SC-006), action spoofing by mouse (a click never reaches `tea.Exec`, R-06, property test SC-004), leaked mouse mode (library reset, PTY test), environment exposure (only a boolean derived from the locale crosses into the cockpit, R-04) |
| VI. Observability by Design | PASS: evaluation time in Status; every command's text and outcome in the Command log for the session |
| VII. Reproducibility | PASS: no change to `go.mod`/`go.sum`; same CI |
| VIII. AI-Assisted Engineering | PASS: implemented by Claude Code; an independent review before the PR, recorded in the PR with findings and resolution |
| IX. Human Authority | PASS: no new path records a decision; the only path to a command remains `Enter` on the focused Confirm of a review |

Post-design re-check: PASS. No complexity to track.

## Design

### Architecture

```text
internal/app/cockpit.go ── Config{Context, Source, Runner, Now, Version, ASCII}
                                   │
internal/cockpit
  model.go   Model: + focus, subTab, mainScroll, logScroll, log, logDropped, running
             Update: + tea.MouseClickMsg, tea.MouseWheelMsg → mouse.go
             browseKey/detailKey: + 0–6, [, ], Tab over panels
  layout.go  layout(w, h, focus, mode) → kind + rects        (pure, R-03)
  panels.go  one renderer per panel → lines + rowOf + scroll (reuses 012 bodies)
  view.go    draws rects with borders, titles, markers; bottom line; MouseMode
  mouse.go   hit-test with layout + panels; focus/select/scroll only (R-06)
  log.go     LogEntry, append with cap 200, outcome words (R-07)
  keys.go    help and footer texts gain the new keys
```

The 012 body functions (`dashboardBody`, `featuresBody`, `linesBody`, `actionsBody`, `formBody`, `reviewBody`, `paletteBody`, `helpBody`) are kept as the content of the panels, parametrised by the panel's inner width and height instead of `m.width`/`m.height`. `featuresBody`'s inline detail moves to the main panel.

### Key decisions

| Decision | Requirement | Research |
|---|---|---|
| Panels map onto the existing areas; `m.area` = last focused list panel's area | F018-FR-009, FR-010, FR-020 | R-02 |
| One pure `layout` used by `View` and by mouse hit-testing | F018-FR-001, FR-004, FR-005, FR-016 | R-03 |
| `>` title marker plus coloured border; ASCII borders from `Config.ASCII` | F018-FR-003, FR-006 | R-04 |
| Digits and brackets only in browse/detail; inputs keep keys first | F018-FR-013, FR-014 | R-05 |
| Clicks only focus/select; `reviewKey` remains the sole path to `tea.Exec`; mouse off while running | F018-FR-015–FR-019 | R-06 |
| Log entries from `execDoneMsg`, cap 200, memory only | F018-FR-011, FR-012 | R-07 |
| Version passed in `Config` | F018-FR-001 | R-08 |

### Changes outside `internal/cockpit`

- `internal/app/cockpit.go`: set `Config.Version` and `Config.ASCII` (locale check, R-04).
- `specs/012-terminal-cockpit/contracts/cockpit.md`: link to this feature's contract for layout, keys and mouse.
- `README.md`/`README.es.md` (cockpit section) and `CHANGELOG.md`/`CHANGELOG.es.md` (`[Unreleased]`, Changed): describe the new layout, keys and mouse. Release as v0.6.0, a minor version, because the interactive interface changes (the CHANGELOG's policy for 0.x).
- `docs/` pages that show the cockpit, if any, updated in the same way.

## Quality Gates

| Gate | How | Pass condition |
|---|---|---|
| Format | `gofmt -l .` | no output |
| Vet | `go vet ./...` | exit 0 |
| Tests | `go test -race ./...` | exit 0, including the new model, property and PTY tests |
| Static analysis | `staticcheck ./...` for linux and darwin (CI `static-analysis`) | exit 0 |
| Vulnerabilities | `govulncheck ./...` (CI `static-analysis`) | no reachable vulnerability |
| Dependencies | `git diff main -- go.mod go.sum` | empty (no new module) |
| Boundary | cockpit boundary test | pass (no `os`, no `internal/` import) |
| Performance | `go test -bench . ./internal/cockpit` at 160×50, 50 features | under 50 ms per key and per click |
| Build | `go build ./cmd/ai-dev` for darwin, linux, windows | exit 0 |
| Regression | suites of 001–017 | pass, with only cockpit expectations named in A1–A3 updated (SC-008) |
| Manual | [quickstart.md](quickstart.md) steps 1–9 by the owner | recorded in tasks.md |

## Project Structure

### Documentation (this feature)

```text
specs/018-tui-multipanel-layout/
├── spec.md
├── plan.md                    # this file
├── research.md                # R-01 … R-09
├── data-model.md              # panels, model additions, log entry, layout, transitions
├── quickstart.md              # gates and the owner's manual checks
├── contracts/
│   └── cockpit-layout.md      # layout, keys, mouse, log format
├── checklists/
│   └── requirements.md
└── tasks.md                   # /speckit-tasks
```

### Source Code (repository root)

```text
internal/cockpit/
├── model.go          # focus, subTab, scrolls, log, running; key routing
├── layout.go         # new: pure layout function
├── panels.go         # new: panel renderers over the 012 bodies
├── view.go           # borders, titles, markers, bottom line, MouseMode
├── mouse.go          # new: hit-testing and mouse handling
├── log.go            # new: command log
├── keys.go           # help and footer texts
├── layout_test.go    # new
├── mouse_test.go     # new
├── log_test.go       # new
├── noconfirm_test.go # new: SC-004 property test
└── existing tests    # updated for panels instead of tabs
internal/app/
├── cockpit.go        # Version, ASCII
└── cockpit_pty_test.go  # mouse-mode set/reset checks
```

**Structure Decision**: The existing Go module layout is kept; the feature lives in `internal/cockpit` with a two-field change in `internal/app`, as 012 established.

## Complexity Tracking

None.
