package cockpit

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Styles only emphasize: every status and selection is also a word or a
// marker (F012-FR-019).
var (
	titleStyle    = lipgloss.NewStyle().Bold(true)
	selectedStyle = lipgloss.NewStyle().Reverse(true)
	faintStyle    = lipgloss.NewStyle().Faint(true)
)

// reviewNotice is the fixed line of every review (contracts/cockpit.md).
const reviewNotice = "This runs the command above in this terminal. Nothing happens until you confirm."

// View renders the cockpit in the alternate screen.
func (m Model) View() tea.View {
	var content string
	switch {
	case m.width == 0:
		content = ""
	case m.tooSmall():
		content = m.glyphs(fmt.Sprintf("Terminal too small: %d×%d, need %d×%d.", m.width, m.height, minWidth, minHeight))
	default:
		content = m.render()
	}
	view := tea.NewView(content)
	// Mouse reporting is off while a command owns the terminal and while
	// the size notice is shown (F018-FR-018, R-06).
	if m.width != 0 && !m.tooSmall() && m.mode != runningMode {
		view.MouseMode = tea.MouseModeCellMotion
	}
	view.AltScreen = true
	view.WindowTitle = "ai-dev tui"
	return view
}

// asciiGlyphs replace the cockpit's few non-ASCII glyphs, and the
// sanitizer's replacement character, when the locale is not UTF-8
// (F018-FR-006, R-04, review F4).
var asciiGlyphs = strings.NewReplacer("…", "...", "×", "x", "·", "-", "▏", "|", "↑", "^", "↓", "v", "�", "?")

// glyphs is applied to every line before it is measured, cut and padded, so
// a replacement never changes a line's width after the fact (review F1).
func (m Model) glyphs(s string) string {
	if m.cfg.ASCII {
		return asciiGlyphs.Replace(s)
	}
	return s
}

// tail ends a cut line.
func (m Model) tail() string {
	if m.cfg.ASCII {
		return "..."
	}
	return "…"
}

// render draws the panels of layout() and the bottom line (F018-FR-001,
// FR-004). Every line is exactly the window's width.
func (m Model) render() string {
	plan := layout(m.width, m.height, m.focus, m.mode)
	rows := make([]string, m.height)
	if plan.kind == single {
		for p := range plan.rects {
			rows[0] = m.panelNumbers(p)
		}
	}
	ids := make([]panelID, 0, len(plan.rects))
	for p := range panelCount {
		if _, ok := plan.rects[p]; ok {
			ids = append(ids, p)
		}
	}
	// Panels are drawn left to right, so a row is the concatenation of the
	// panels that cover it in that order.
	slices.SortStableFunc(ids, func(a, b panelID) int { return plan.rects[a].x - plan.rects[b].x })
	for _, p := range ids {
		r := plan.rects[p]
		for i, line := range m.drawPanel(p, r) {
			rows[r.y+i] += line
		}
	}
	rows[plan.bar] = m.bottomLine()
	if plan.kind == single {
		rows[0] = pad(m.glyphs(rows[0]), m.width, m.tail())
	}
	return strings.Join(rows, "\n")
}

// fit truncates a plain line to the window width, or wraps it inside the
// main panel.
func (m Model) fit(line string) string {
	if m.wrap {
		return ansi.Wrap(line, m.width, "")
	}
	return ansi.Truncate(line, m.width, "…")
}

// pad cuts or fills line to exactly w cells.
func pad(line string, w int, tail string) string {
	line = ansi.Truncate(line, w, tail)
	return line + strings.Repeat(" ", max(0, w-ansi.StringWidth(line)))
}

var focusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true)

// panelTitle is " [N] Name" or, focused, ">[N] Name" (F018-FR-002, FR-003,
// R-04); sub-tabs show the current one in brackets.
func (m Model) panelTitle(p panelID, c panelContent) string {
	marker := " "
	if p == m.focus {
		marker = ">"
	}
	name := panelNames[p]
	if p == mainPanel {
		name = mainTitles[m.mode]
	}
	if len(c.tabs) > 0 {
		tabs := make([]string, len(c.tabs))
		for i, tab := range c.tabs {
			tabs[i] = tab
			if i == c.tab {
				tabs[i] = "[" + tab + "]"
			}
		}
		name = strings.Join(tabs, " ")
	}
	return fmt.Sprintf("%s[%d] %s", marker, p, name)
}

// mainTitles name the main panel by what it shows.
var mainTitles = map[mode]string{browseMode: "Detail", detailMode: "Detail", filterMode: "Detail", paletteMode: "Palette",
	formMode: "Form", reviewMode: "Review", runningMode: "Running", helpMode: "Help"}

// drawPanel draws p's border, title, position and content in r.
func (m Model) drawPanel(p panelID, r rect) []string {
	border := lipgloss.NormalBorder()
	if m.cfg.ASCII {
		border = lipgloss.ASCIIBorder()
	}
	edge := func(s string) string { return s }
	if p == m.focus {
		edge = func(s string) string { return focusStyle.Render(s) }
	}
	inner, height := r.w-2, r.h-2
	c := m.panelContent(p, inner, height)

	title := ansi.Truncate(m.glyphs(m.panelTitle(p, c)), inner, m.tail())
	top := edge(border.TopLeft) + edge(title) + edge(strings.Repeat(border.Top, inner-ansi.StringWidth(title))+border.TopRight)
	label := ""
	if c.total > 0 {
		label = fmt.Sprintf(" %d of %d ", c.position, c.total)
		if ansi.StringWidth(label)+1 > inner {
			label = ""
		}
	}
	fill := inner - ansi.StringWidth(label)
	bottom := edge(border.BottomLeft + strings.Repeat(border.Bottom, max(0, fill-1)) + label + strings.Repeat(border.Bottom, min(1, fill)) + border.BottomRight)

	out := []string{top}
	for i := range height {
		line := ""
		if at := c.at(i, height); at >= 0 {
			line = c.lines[at]
		}
		out = append(out, edge(border.Left)+pad(m.glyphs(line), inner, m.tail())+edge(border.Right))
	}
	return append(out, bottom)
}

// panelNumbers is the single layout's first line: every panel number, the
// focused one marked, and the name of the panel shown, which is [0] in the
// modes that live there (F018-FR-004).
func (m Model) panelNumbers(shown panelID) string {
	var b strings.Builder
	for p := range panelCount {
		if p == m.focus {
			fmt.Fprintf(&b, " >%d", p)
		} else {
			fmt.Fprintf(&b, "  %d", p)
		}
	}
	name := panelNames[shown]
	if shown == mainPanel {
		name = mainTitles[m.mode]
	}
	return b.String() + "   " + name
}

// minKeysWidth is the room the key hints keep before the update notice
// drops its ": ai-dev update" (F019 contract).
const minKeysWidth = 40

// bottomLine shows the mode's keys and, right-aligned, the version; the
// keys are cut first (R-08).
func (m Model) bottomLine() string {
	version := "ai-dev"
	if m.cfg.Version != "" {
		version += " " + m.cfg.Version
	}
	if u := m.update.String(); u != "" {
		// Glyphs are replaced before measuring, so ASCII mode decides on
		// the width it draws.
		available := m.glyphs(version + " · update " + u + " available")
		version = available + ": ai-dev update"
		if m.width-ansi.StringWidth(version) < minKeysWidth {
			version = available
		}
	}
	keysWidth := max(0, m.width-ansi.StringWidth(version))
	keys := ansi.Truncate(m.glyphs(modeKeys[m.mode]), max(0, keysWidth-1), m.tail())
	return faintStyle.Render(pad(keys, keysWidth, m.tail())) + pad(version, m.width-keysWidth, m.tail())
}

func (m Model) loading() bool {
	if m.featureStatus == loading {
		return true
	}
	for _, id := range []areaID{environmentArea, agentsArea, repositoryArea, advisorArea} {
		if m.lineAreas[id].status == loading {
			return true
		}
	}
	return false
}

func (m Model) dashboardBody() []string {
	row := func(name, status, summary string) string {
		return m.fit(fmt.Sprintf("%-12s %-12s %s", name, status, summary))
	}
	var summary string
	switch m.featureStatus {
	case ready:
		summary = featureSummary(m.features)
	case failed:
		summary = m.featureErr.String()
	}
	out := []string{"", row("Features", m.featureStatus.String(), summary)}
	for _, id := range []areaID{environmentArea, agentsArea, repositoryArea, advisorArea} {
		a := m.lineAreas[id]
		summary = ""
		switch {
		case a.status == failed:
			summary = a.err.String()
		case a.status == ready && id == advisorArea:
			summary = advisorSummary(m.advisor)
		case len(a.lines) > 0 && id == environmentArea:
			summary = lastNonEmpty(a.lines)
		case len(a.lines) > 0:
			summary = a.lines[0].String()
		}
		out = append(out, row(areaNames[id], a.status.String(), summary))
	}
	return append(out, "", m.fit("Tab or Shift-Tab moves between areas; : or Ctrl-P opens the palette; ? shows every key."))
}

// featureSummary counts features by their reported state word.
func featureSummary(rows []FeatureRow) string {
	if len(rows) == 0 {
		return "no features under specs/"
	}
	counts := map[string]int{}
	var order []string
	for _, row := range rows {
		state := row.State.String()
		if counts[state] == 0 {
			order = append(order, state)
		}
		counts[state]++
	}
	slices.Sort(order)
	parts := make([]string, 0, len(order))
	for _, state := range order {
		parts = append(parts, fmt.Sprintf("%d %s", counts[state], state))
	}
	noun := "features"
	if len(rows) == 1 {
		noun = "feature"
	}
	return fmt.Sprintf("%d %s: %s", len(rows), noun, strings.Join(parts, ", "))
}

// advisorSummary counts the missing recommendations by priority (R-13).
func advisorSummary(v AdvisorView) string {
	total := v.High + v.Medium + v.Low
	if total == 0 {
		return "no missing recommendations"
	}
	var parts []string
	for _, p := range []struct {
		n    int
		name string
	}{{v.High, "high"}, {v.Medium, "medium"}, {v.Low, "low"}} {
		if p.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", p.n, p.name))
		}
	}
	return fmt.Sprintf("%d missing: %s", total, strings.Join(parts, ", "))
}

func lastNonEmpty(lines []Text) string {
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i].String()) != "" {
			return lines[i].String()
		}
	}
	return ""
}

// alignColumns pads each column to its widest cell.
func alignColumns(rows [][]string) []string {
	widths := make([]int, len(rows[0]))
	for _, row := range rows {
		for i, cell := range row {
			widths[i] = max(widths[i], ansi.StringWidth(cell))
		}
	}
	out := make([]string, len(rows))
	for r, row := range rows {
		var line strings.Builder
		for i, cell := range row {
			line.WriteString(cell)
			if i < len(row)-1 {
				line.WriteString(strings.Repeat(" ", widths[i]-ansi.StringWidth(cell)+2))
			}
		}
		out[r] = strings.TrimRight(line.String(), " ")
	}
	return out
}

func (m Model) filterLine(id areaID) string {
	if m.mode == filterMode {
		return m.fit("filter: " + m.filterInput.render(true, m.width-len("filter: ")))
	}
	if m.filters[id] != "" {
		return m.fit("filter: " + Sanitize(m.filters[id]).String() + "  (/ to change, Esc in the filter clears)")
	}
	return ""
}

// actionsBody lists the area's actions with their availability, and the
// index of the line of the chosen one in detail mode, or -1.
func (m Model) actionsBody(row *FeatureRow) ([]string, int) {
	out, selected := []string{"", titleStyle.Render("Actions")}, -1
	for i, action := range m.areaActions() {
		ok, reason := action.Available(row)
		state := "available"
		if !ok {
			state = "unavailable: " + reason
		}
		line := fmt.Sprintf("%s (%s)", action.Title, state)
		if m.mode == detailMode && i == m.actionCursor {
			selected = len(out)
			out = append(out, selectedStyle.Render(m.fit("> "+line)))
		} else {
			out = append(out, m.fit("  "+line))
		}
	}
	return out, selected
}

func (m Model) helpBody() []string {
	out := []string{titleStyle.Render("Keys")}
	for _, k := range globalKeys {
		out = append(out, m.fit(fmt.Sprintf("  %-16s %s", k.keys, k.does)))
	}
	out = append(out, "", titleStyle.Render("In a review"))
	for _, k := range reviewKeys {
		out = append(out, m.fit(fmt.Sprintf("  %-16s %s", k.keys, k.does)))
	}
	if m.mode == helpMode {
		out = append(out, "", m.fit("Keys of the "+modeNames[m.back]+" mode: "+modeKeys[m.back]))
	}
	return append(out, "", m.fit("Actions run the ai-dev command itself, after you review and confirm it."))
}

// paletteBody returns the palette and the index of its chosen entry, or -1.
func (m Model) paletteBody() ([]string, int) {
	out, selected := []string{m.fit("> " + m.paletteInput.render(true, m.width-2)), ""}, -1
	for i, entry := range m.paletteEntries() {
		line := entry.title
		if entry.action != nil {
			if entry.available {
				line += " (available)"
			} else {
				line += " (unavailable: " + entry.reason + ")"
			}
		}
		if i == m.paletteCursor {
			selected = len(out)
			out = append(out, selectedStyle.Render(m.fit("> "+line)))
		} else {
			out = append(out, m.fit("  "+line))
		}
	}
	return out, selected
}

// formBody returns the form and the index of the current field's line.
func (m Model) formBody() ([]string, int) {
	out, selected := []string{titleStyle.Render(m.fit(m.form.action.Title))}, -1
	if m.form.action.Feature {
		out = append(out, m.fit("feature: "+m.form.row.Name.String()))
	}
	out = append(out, "")
	for i, field := range m.form.action.Fields {
		label := field.Label
		if field.Required {
			label += " (required)"
		}
		marker := "  "
		if i == m.form.field {
			marker = "> "
		}
		prefix := marker + label + ": "
		if i == m.form.field {
			selected = len(out)
		}
		out = append(out, m.fit(prefix+m.form.inputs[i].render(i == m.form.field, m.width-ansi.StringWidth(prefix))))
		hint := m.form.action.hintFor(m.form.row, i)
		if m.form.action.ID == AdviseAsk {
			hint = "one of: " + Sanitize(strings.Join(m.advisor.Agents, ", ")).String()
		}
		if hint != "" {
			out = append(out, faintStyle.Render(m.fit("    "+hint)))
		}
	}
	if m.form.err != "" {
		out = append(out, "", m.fit("refused: "+m.form.err))
	}
	return out, selected
}

// reviewBody returns the review; its last line, the buttons, is always the
// one to keep visible, whichever button is focused (review F2).
func (m Model) reviewBody() []string {
	back, confirm := "[ Back ]", "[ Confirm ]"
	if m.review.confirmFocused {
		confirm = selectedStyle.Render("> [ Confirm ] <")
	} else {
		back = selectedStyle.Render("> [ Back ] <")
	}
	// The command is wrapped, never truncated: the review shows all of it
	// (F012-FR-009, review F3).
	preview := Sanitize(m.cfg.Runner.Preview(m.review.args)).String()
	out := []string{titleStyle.Render(m.fit("Review: " + m.review.action.Title)), "", m.fit("Command:")}
	for _, line := range strings.Split(ansi.Hardwrap(preview, m.width-2, true), "\n") {
		out = append(out, "  "+line)
	}
	return append(out,
		"",
		m.fit("Changes: "+m.review.action.Changes),
		"",
		m.fit(reviewNotice),
		"",
		back+"   "+confirm,
	)
}
