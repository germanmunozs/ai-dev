# Data Model: TUI Multipanel Layout

All entities are view state in `internal/cockpit`. They exist only while the cockpit runs, hold no domain fact and no authority (F012-FR-017), and are never written anywhere. The data of 012 (`FeatureRow`, `AdvisorView`, `Text`, `Action`, `area`) is unchanged.

## Panel (`panelID`)

| Value | Number | Title | Content | Area it selects |
|---|---|---|---|---|
| `mainPanel` | 0 | Detail (or the title of the current form, review, palette or help) | detail and actions of `m.area`'s selection; forms, reviews, palette, help | — (keeps `m.area`) |
| `statusPanel` | 1 | Status | the five 012 Dashboard rows (no blank line, no key hint) and the evaluation time | `dashboardArea` |
| `featuresPanel` | 2 | Features | 012 Features list: FEATURE and STATE, further columns only while each fits whole | `featuresArea` |
| `envAgentsPanel` | 3 | Environment - Agents | 012 Environment or Agents lines, by sub-tab | `environmentArea` or `agentsArea` |
| `repositoryPanel` | 4 | Repository | 012 Repository lines | `repositoryArea` |
| `advisorPanel` | 5 | Advisor | 012 Advisor lines | `advisorArea` |
| `logPanel` | 6 | Command log | command log entries | — (keeps `m.area`) |

`helpArea` is removed from the areas; `areaCount` shrinks by one, and `areaNames` loses "Help".

## Model additions

| Field | Type | Rule |
|---|---|---|
| `focus` | `panelID` | Exactly one panel. Initial value `featuresPanel`. Focusing a panel in 1–5 sets `m.area` to its area. |
| `subTab` | `int` | Sub-tab of panel 3: 0 Environment, 1 Agents. Kept across focus changes and resizes. |
| `mainScroll`, `logScroll` | `int` | Scroll offsets of panels 0 and 6. |
| `log` | `[]LogEntry` | At most 200 entries, oldest first. |
| `logDropped` | `int` | Count of entries dropped by the cap. |
| `running` | `Text` | Sanitized preview of the command in flight, set when the review starts it, cleared when it returns. |

## Config additions

| Field | Set by | Meaning |
|---|---|---|
| `Version` | `internal/app`, from `internal/version.Version` | drawn on the bottom line |
| `ASCII` | `internal/app`, from the locale (research R-04) | ASCII borders and ASCII replacements for `…` and `×` |

## LogEntry

| Field | Type | Source |
|---|---|---|
| `Ended` | `time.Time` | `Config.Now()` when `execDoneMsg` arrives |
| `Command` | `Text` | `Sanitize(Runner.Preview(args))`, the text the review showed |
| `Outcome` | `Text` | `exit 0`, `exit N`, `terminated by a signal`, or `could not be launched`, from the `execDoneMsg` error |

## Layout (derived, not stored)

`layout(width, height, focus)` returns:

| Field | Meaning |
|---|---|
| `kind` | `tooSmall` (below 80×24), `single` (80×24 up to below 100×30), `full` (100×30 and above) |
| `rects` | map `panelID` → `{x, y, w, h}` for every visible panel, borders included |
| `bar` | the row of the bottom key line |

Rules: the function depends only on its arguments; in `single`, one rectangle (the focused panel, or panel 0 in detail, form, review, palette and help modes); in `full`, all seven, tiling the screen minus the bottom line without overlap.

## State transitions added to 012's modes

| From | Input | To |
|---|---|---|
| browse, detail | `0`–`6`, `Tab`, `Shift-Tab`, click on a panel | browse, focus changed |
| browse, detail | `[`, `]`, click on a sub-tab name (panel 3) | same mode, `subTab` changed, `m.area` follows if panel 3 is focused |
| detail | click on an action line | detail, `actionCursor` changed |
| review | click on Back or Confirm | review, `confirmFocused` changed; nothing runs |
| review (Confirm focused) | `Enter` | running (unchanged from 012) |
| running | `execDoneMsg` | `back` mode, one `LogEntry` appended (then reload, as in 012) |
| any | mouse wheel | same mode, scroll of the panel under the pointer |
