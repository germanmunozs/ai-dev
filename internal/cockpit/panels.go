package cockpit

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// panelContent is what one panel draws inside its border: the lines, the
// row each line shows (-1 for others, so a click maps to a row, R-03), the
// leading lines that never scroll (a filter, a header), the line to keep
// visible, and the first line to show when none is selected.
type panelContent struct {
	tabs     []string
	tab      int
	lines    []string
	rowOf    []int
	fixed    int
	selected int // line index, -1 for none
	offset   int
	// origin is, for the main panel, the body line each drawn line wraps;
	// actions and buttons are the body lines of the first action and of
	// the review's buttons, -1 when absent (review F9).
	origin           []int
	actions, buttons int
	// position and total are drawn as "K of N" (F018-FR-007); total 0
	// draws nothing.
	position, total int
}

// sized is m as the 012 bodies see it inside a panel of w×h cells: they
// fit and wrap to the model's size, so they are reused unchanged.
func (m Model) sized(w, h int) Model {
	m.width, m.height = w, h
	return m
}

// wrapped splits lines that wrapping turned into several.
func wrapped(lines []string, w int) []string {
	var out []string
	for _, line := range lines {
		out = append(out, strings.Split(ansi.Wrap(line, w, ""), "\n")...)
	}
	return out
}

// start is the first scrolled line drawn in a panel of height rows, after
// the fixed ones: enough to show the selected line, or the offset.
func (c panelContent) start(height int) int {
	if c.selected >= 0 {
		return max(c.fixed, c.selected-(height-c.fixed)+1)
	}
	return max(c.fixed, c.offset)
}

// at is the index of the line drawn on row i of a panel of height rows, or
// -1 when that row is empty.
func (c panelContent) at(i, height int) int {
	if i >= c.fixed {
		i = c.start(height) + i - c.fixed
	}
	if i >= len(c.lines) {
		return -1
	}
	return i
}

func plain(lines []string) panelContent {
	rowOf := make([]int, len(lines))
	for i := range rowOf {
		rowOf[i] = -1
	}
	return panelContent{lines: lines, rowOf: rowOf, selected: -1, actions: -1, buttons: -1}
}

func (m Model) panelContent(p panelID, w, h int) panelContent {
	switch p {
	case mainPanel:
		return m.mainContent(w, h)
	case logPanel:
		return m.logContent(h)
	case statusPanel:
		return plain(m.statusLines(w))
	case featuresPanel:
		return m.featuresContent(w)
	case envAgentsPanel:
		c := m.linesContent(m.envAgentsArea(), w)
		c.tabs, c.tab = []string{"Environment", "Agents"}, m.subTab
		return c
	case repositoryPanel:
		return m.linesContent(repositoryArea, w)
	case advisorPanel:
		return m.linesContent(advisorArea, w)
	}
	return plain(nil)
}

func (m Model) envAgentsArea() areaID {
	if m.subTab == 1 {
		return agentsArea
	}
	return environmentArea
}

// statusLines are the Dashboard rows of 012 and the evaluation time, without
// the blank line and the key hint, which the bottom line replaces (F018 U1).
func (m Model) statusLines(w int) []string {
	rows := m.sized(w, 0).dashboardBody()
	rows = rows[1 : len(rows)-2]
	evaluated := "evaluating…"
	if !m.evaluatedAt.IsZero() && !m.loading() {
		evaluated = "evaluated " + m.evaluatedAt.Format("15:04:05")
	}
	return append(rows, ansi.Truncate(evaluated, w, "…"))
}

// featureColumns are the 012 Features columns in their order.
var featureColumns = []string{"FEATURE", "STATE", "NEXT", "AGENT", "AVAILABILITY", "SOURCE"}

func featureCells(row FeatureRow) []string {
	return []string{row.Name.String(), row.State.String(), row.Next.String(), row.Agent.String(),
		row.Availability.String(), row.Source.String()}
}

// featuresContent shows each feature's name and state, then the further
// columns only while each fits whole (F018-FR-009, analysis A1).
func (m Model) featuresContent(w int) panelContent {
	switch m.featureStatus {
	case loading:
		return plain([]string{"evaluating…"})
	case failed:
		return plain(wrapped([]string{"failed: the features cannot be evaluated", m.featureErr.String()}, w))
	}
	if len(m.features) == 0 {
		return plain(wrapped([]string{"No features under specs/.",
			"A feature is created with Spec Kit (/speckit-specify), which writes specs/NNN-name/spec.md."}, w))
	}
	visible := m.visibleRows()
	var table []string
	for n := 2; n <= len(featureColumns); n++ {
		rows := [][]string{featureColumns[:n]}
		for _, index := range visible {
			rows = append(rows, featureCells(m.features[index])[:n])
		}
		aligned := alignColumns(rows)
		if n > 2 && widest(aligned)+2 > w {
			break
		}
		table = aligned
	}
	c := plain(nil)
	if line := m.filterLine(featuresArea); line != "" {
		c.lines, c.rowOf = append(c.lines, line), append(c.rowOf, -1)
	}
	c.lines, c.rowOf = append(c.lines, faintStyle.Render("  "+table[0])), append(c.rowOf, -1)
	c.fixed = len(c.lines)
	if len(visible) == 0 {
		c.lines, c.rowOf = append(c.lines, "No feature matches the filter."), append(c.rowOf, -1)
		return c
	}
	selected := min(m.cursor[featuresArea], len(visible)-1)
	for i := range visible {
		line := "  " + table[i+1]
		if i == selected {
			c.selected = len(c.lines)
			line = selectedStyle.Render(ansi.Truncate("> "+table[i+1], w, "…"))
		}
		c.lines, c.rowOf = append(c.lines, line), append(c.rowOf, i)
	}
	c.position, c.total = selected+1, len(visible)
	return c
}

func widest(lines []string) int {
	n := 0
	for _, line := range lines {
		n = max(n, ansi.StringWidth(line))
	}
	return n
}

// linesContent is a 012 line area: its filter and its lines, scrolled by
// its cursor as in 012.
func (m Model) linesContent(id areaID, w int) panelContent {
	a := m.lineAreas[id]
	switch a.status {
	case loading:
		return plain([]string{"evaluating…"})
	case failed:
		return plain(wrapped([]string{"failed: this view cannot be evaluated", a.err.String()}, w))
	}
	var out []string
	if line := m.filterLine(id); line != "" {
		out = append(out, line)
	}
	fixed := len(out)
	for _, line := range m.visibleLines(id) {
		out = append(out, line.String())
	}
	// The filter stays in view and the cursor's line is the first scrolled
	// one, as in 012 (review F6).
	c := plain(out)
	c.fixed = fixed
	c.offset = fixed + min(m.cursor[id], max(len(out)-fixed-1, 0))
	return c
}

// mainView is the main panel before wrapping: its lines, the line to keep
// visible, and the first action's and the buttons' lines, -1 when absent.
type mainView struct {
	lines                      []string
	selected, actions, buttons int
}

// mainContent wraps the main view to w, keeping, for each drawn line, the
// body line it comes from, so the marked line and the clicks are found by
// index, never by text (review F2, F9).
func (m Model) mainContent(w, h int) panelContent {
	v := m.mainLines(w, h)
	c := plain(nil)
	for i, line := range v.lines {
		for _, part := range strings.Split(ansi.Wrap(line, w, ""), "\n") {
			c.lines, c.rowOf, c.origin = append(c.lines, part), append(c.rowOf, -1), append(c.origin, i)
			if i == v.selected {
				c.selected = len(c.lines) - 1 // the marked line's last part
			}
		}
	}
	c.actions, c.buttons = v.actions, v.buttons
	c.offset = max(0, min(m.mainScroll, len(c.lines)-h)) // review F7
	return c
}

// mainLines are the main panel's: the command's outcome, then the detail
// and actions of the current area, or the form, review, palette or help
// (F018-FR-010).
func (m Model) mainLines(w, h int) mainView {
	sub := m.sized(w, h)
	sub.wrap = true
	v := mainView{selected: -1, actions: -1, buttons: -1}
	if m.status.String() != "" {
		v.lines = append(v.lines, m.status.String(), "")
	}
	// add appends a body and its marked line, if any.
	add := func(body []string, selected int) {
		if selected >= 0 {
			v.selected = len(v.lines) + selected
		}
		v.lines = append(v.lines, body...)
	}
	actions := func(row *FeatureRow) {
		body, selected := sub.actionsBody(row)
		v.actions = len(v.lines) + 2 // after the blank line and the title
		add(body, selected)
	}
	switch m.mode {
	case helpMode:
		add(sub.helpBody(), -1)
		return v
	case paletteMode:
		add(sub.paletteBody())
		return v
	case formMode:
		add(sub.formBody())
		return v
	case reviewMode:
		body := sub.reviewBody()
		v.buttons = len(v.lines) + len(body) - 1
		add(body, len(body)-1)
		return v
	case runningMode:
		add([]string{"The command is running in this terminal."}, -1)
		return v
	}
	switch m.area {
	case dashboardArea:
		rows := sub.dashboardBody()
		add(rows[1:len(rows)-2], -1)
		return v
	case featuresArea:
		row := m.selectedRow()
		if row == nil {
			add([]string{"No feature is selected."}, -1)
			return v
		}
		for i, cell := range featureCells(*row) {
			name := featureColumns[i]
			v.lines = append(v.lines, fmt.Sprintf("%s: %s", strings.ToUpper(name[:1])+strings.ToLower(name[1:]), cell))
		}
		actions(row)
		v.lines = append(v.lines, "")
		for _, line := range row.Detail {
			v.lines = append(v.lines, line.String())
		}
	default:
		if len(m.areaActions()) > 0 {
			actions(nil)
			v.lines = append(v.lines, "")
		}
		for _, line := range m.visibleLines(m.area) {
			v.lines = append(v.lines, line.String())
		}
	}
	if m.mode == browseMode && len(m.areaActions()) > 0 {
		v.lines = append(v.lines, "", faintStyle.Render("Enter: actions for this area"))
	}
	return v
}
