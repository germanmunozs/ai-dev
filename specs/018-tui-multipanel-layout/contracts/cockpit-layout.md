# Contract: `ai-dev tui` multipanel layout

This contract amends `specs/012-terminal-cockpit/contracts/cockpit.md`. The command, its refusals and exit codes, the actions and their argument vectors, and the review are unchanged.

## Full layout (≥ 100×30)

```text
┌ [1] Status──────────────────┐┌ [0] Detail──────────────────────────────────┐
│Features   ready  18 feat…   ││ 018-tui-multipanel-layout                    │
│Environment ready  …         ││ state: planned  next: tasks  agent: …        │
│…                            ││                                              │
│evaluated 10:42:07           ││ Actions                                      │
└─────────────────────────────┘│ > Run the agent of the next step (available) │
┌>[2] Features─────────────────┐│   Approve (available)                        │
│> 018-tui-multipanel-layout  ││                                              │
│  017-project-initializer    │└──────────────────────────────────────────────┘
└──────────────────── 1 of 18─┘┌ [6] Command log──────────────────────────────┐
┌ [3] [Environment] Agents────┐│ 10:40:12  ai-dev workflow approve … 018 …    │
┌ [4] Repository──────────────┐│           exit 0                             │
┌ [5] Advisor─────────────────┐└──────────────────────────────────────────────┘
Tab panel · 0-6 jump · j/k move · Enter open · / filter · : palette · ? help · q quit   ai-dev v0.6.0
```

The drawing is illustrative; the geometry is research R-03's.

- The cockpit opens with [2] Features focused.
- Titles: ` [N] Name`, focused `>[N] Name`. Panel 3 shows its sub-tabs with the current one in brackets.
- The focused panel's border is highlighted (colour and bold) in addition to `>`.
- A list panel whose rows exceed its height shows `K of N` in its bottom border, K the selected row.
- Features shows FEATURE and STATE, then NEXT, AGENT, AVAILABILITY, SOURCE while each fits whole; [0] shows the selected feature's every column as `label: value`.
- With `ASCII` true, borders are `+`, `-`, `|`, and `…`/`×` become `...`/`x`.

## Single layout (80×24 to below 100×30)

```text
  0  1 >2  3  4  5  6   Features
┌>[2] Features──────────────────────────────────────────────────────────────┐
│> 018-tui-multipanel-layout  planned   tasks   …                            │
└────────────────────────────────────────────────────────────── 1 of 18─────┘
Tab panel · 0-6 jump · j/k move · Enter open · ? help · q quit   ai-dev v0.6.0
```

Each number takes three cells, so a click on it focuses that panel. In detail, form, review, palette and help modes the panel drawn is [0], and the line names it (`Detail`, `Form`, `Review`, `Palette`, `Help`) while the marker stays on the focused number.

## Below 80×24

Unchanged (F012-FR-003): `Terminal too small: W×H, need 80×24.`

## Keys (adds to 012's)

| Key | Modes | Effect |
|---|---|---|
| `0`–`6` | browse, detail | focus that panel; return to browse |
| `Tab` / `Shift-Tab` | browse | next / previous panel, in the order 0…6 |
| `]` / `[` | browse, detail | next / previous sub-tab of the focused panel |
| `j`/`k`, `↑`/`↓` | browse, [0] or [6] focused | scroll that panel |
| any of the above | filter, form, palette | entered as text, or the mode's own meaning; focus unchanged |

Every other key keeps 012's meaning; "area" reads "panel".

## Mouse

| Event | Modes | Effect |
|---|---|---|
| left click on a panel | browse, detail | focus it |
| left click on a row | browse, detail | focus the panel and select the row |
| left click on a sub-tab name | browse, detail | select that sub-tab |
| left click on an action | detail | select it (does not start it) |
| left click on `[ Back ]` / `[ Confirm ]` | review | focus that button (does not press it) |
| wheel up / down | every mode but running | scroll the panel under the pointer by one line |
| any other event, or any event in filter, form, palette, help, running or too small | — | ignored |

Mouse reporting (`ESC[?1002h ESC[?1006h`) is on while the cockpit draws and off (`ESC[?1002l ESC[?1003l ESC[?1006l`) while a command runs and after every exit.

## Command log line

```text
HH:MM:SS  <command as the review showed it>
          <outcome>
```

`<outcome>` is one of `exit 0`, `exit N`, `terminated by a signal`, `could not be launched`. When entries were dropped, the first line is `(N older entries dropped)`. An empty log shows `No command has run in this session.`
