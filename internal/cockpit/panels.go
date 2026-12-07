package cockpit

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// panelContent is what one panel draws inside its border: the lines, the
// row each line shows (-1 for others, so a click maps to a row, R-03), the
// line to keep visible, and the first line to show when none is selected.
type panelContent struct {
	tabs     []string
	tab      int
	lines    []string
	rowOf    []int
	selected int // line index, -1 for none
	offset   int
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

// start is the first line drawn in a panel of height rows: enough to show
// the selected line, or the offset.
func (c panelContent) start(height int) int {
	if c.selected >= 0 {
		return max(0, c.selected-height+1)
	}
	return c.offset
}

func plain(lines []string) panelContent {
	rowOf := make([]int, len(lines))
	for i := range rowOf {
		rowOf[i] = -1
	}
	return panelContent{lines: lines, rowOf: rowOf, selected: -1}
}

func (m Model) panelContent(p panelID, w, h int) panelContent {
	switch p {
	case mainPanel:
		c := plain(wrapped(m.mainLines(w, h), w))
		// The marked line (the palette entry, the action, the field or the
		// review's buttons) is the last that starts with "> ".
		for i, line := range c.lines {
			if strings.HasPrefix(ansi.Strip(line), "> ") {
				c.selected = i
			}
		}
		c.offset = m.mainScroll
		return c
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
	for _, line := range m.visibleLines(id) {
		out = append(out, line.String())
	}
	c := plain(out)
	c.offset = min(m.cursor[id], max(len(out)-1, 0))
	return c
}

// mainLines are the main panel's: the command's outcome, then the detail
// and actions of the current area, or the form, review, palette or help
// (F018-FR-010).
func (m Model) mainLines(w, h int) []string {
	sub := m.sized(w, h)
	sub.wrap = true
	var out []string
	if m.status.String() != "" {
		out = append(out, m.status.String(), "")
	}
	switch m.mode {
	case helpMode:
		return append(out, sub.helpBody()...)
	case paletteMode:
		return append(out, sub.paletteBody()...)
	case formMode:
		return append(out, sub.formBody()...)
	case reviewMode:
		return append(out, sub.reviewBody()...)
	case runningMode:
		return append(out, "The command is running in this terminal.")
	}
	switch m.area {
	case dashboardArea:
		rows := sub.dashboardBody()
		return append(out, rows[1:len(rows)-2]...)
	case featuresArea:
		row := m.selectedRow()
		if row == nil {
			return append(out, "No feature is selected.")
		}
		for i, cell := range featureCells(*row) {
			name := featureColumns[i]
			out = append(out, fmt.Sprintf("%s: %s", strings.ToUpper(name[:1])+strings.ToLower(name[1:]), cell))
		}
		out = append(out, sub.actionsBody(row)...)
		out = append(out, "")
		for _, line := range row.Detail {
			out = append(out, line.String())
		}
	default:
		if len(m.areaActions()) > 0 {
			out = append(out, sub.actionsBody(nil)...)
			out = append(out, "")
		}
		for _, line := range m.visibleLines(m.area) {
			out = append(out, line.String())
		}
	}
	if m.mode == browseMode && len(m.areaActions()) > 0 {
		out = append(out, "", faintStyle.Render("Enter: actions for this area"))
	}
	return out
}
