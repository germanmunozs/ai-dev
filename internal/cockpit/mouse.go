package cockpit

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// handleMouse maps a click or a wheel turn onto what layout() drew there. A
// mouse event only focuses, selects, switches a sub-tab, focuses a review
// button or scrolls: it never returns a command, so nothing can start
// without Enter on a focused Confirm (F018-FR-016, FR-017, R-06).
func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.width == 0 || m.tooSmall() || m.mode == runningMode {
		return m, nil
	}
	ev := msg.Mouse()
	plan := layout(m.width, m.height, m.focus, m.mode)
	p, r, ok := plan.at(ev.X, ev.Y)
	switch msg.(type) {
	case tea.MouseWheelMsg:
		if ok {
			switch ev.Button {
			case tea.MouseWheelDown:
				m.scrollPanel(p, 1)
			case tea.MouseWheelUp:
				m.scrollPanel(p, -1)
			}
		}
		return m, nil
	case tea.MouseClickMsg:
		if ev.Button != tea.MouseLeft {
			return m, nil
		}
	default:
		return m, nil
	}
	switch m.mode {
	case reviewMode:
		if ok && p == mainPanel {
			m.clickReview(r, ev.X, ev.Y)
		}
		return m, nil
	case browseMode, detailMode:
	default:
		return m, nil // filter, form, palette, help: typed text is kept
	}
	if plan.kind == single && ev.Y == 0 {
		if n := ev.X / 3; n < int(panelCount) {
			m.setFocus(panelID(n))
			m.mode = browseMode
		}
		return m, nil
	}
	if !ok {
		return m, nil
	}
	if p == mainPanel && m.mode == detailMode {
		m.clickAction(r, ev.Y)
		return m, nil
	}
	m.mode = browseMode
	if p == envAgentsPanel && ev.Y == r.y {
		m.clickSubTab(r, ev.X)
	}
	m.setFocus(p)
	m.clickRow(p, r, ev.Y)
	return m, nil
}

// at is the panel drawn at x, y, if any.
func (plan layoutPlan) at(x, y int) (panelID, rect, bool) {
	for p, r := range plan.rects {
		if x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h {
			return p, r, true
		}
	}
	return 0, rect{}, false
}

// line is the index into p's content of the line drawn at row y, or -1.
func (m Model) line(p panelID, r rect, y int) (panelContent, int) {
	c := m.panelContent(p, r.w-2, r.h-2)
	if y <= r.y || y >= r.y+r.h-1 {
		return c, -1
	}
	i := c.start(r.h-2) + y - r.y - 1
	if i >= len(c.lines) {
		return c, -1
	}
	return c, i
}

func (m *Model) clickRow(p panelID, r rect, y int) {
	if p != featuresPanel {
		return
	}
	c, i := m.line(p, r, y)
	if i < 0 || c.rowOf[i] < 0 {
		return
	}
	m.cursor[featuresArea] = c.rowOf[i]
	if row := m.selectedRow(); row != nil {
		m.selectedID = row.ID
	}
	m.mainScroll = 0
}

// clickSubTab selects the sub-tab whose name is under x in panel 3's title.
func (m *Model) clickSubTab(r rect, x int) {
	c := m.panelContent(envAgentsPanel, r.w-2, r.h-2)
	title := m.panelTitle(envAgentsPanel, c)
	at := r.x + 1
	for i, tab := range c.tabs {
		start := strings.Index(title, tab)
		if start < 0 {
			continue
		}
		from := at + ansi.StringWidth(title[:start])
		if x >= from && x < from+ansi.StringWidth(tab) {
			m.subTab = i
		}
	}
}

// clickAction moves the detail's action cursor to the action drawn at y.
func (m *Model) clickAction(r rect, y int) {
	c, i := m.line(mainPanel, r, y)
	if i < 0 {
		return
	}
	text := strings.TrimPrefix(strings.TrimPrefix(ansi.Strip(c.lines[i]), "> "), "  ")
	for n, action := range m.areaActions() {
		if strings.HasPrefix(text, action.Title+" (") {
			m.actionCursor = n
		}
	}
}

// clickReview focuses the review button under x, y; it never presses it.
func (m *Model) clickReview(r rect, x, y int) {
	c, i := m.line(mainPanel, r, y)
	if i < 0 {
		return
	}
	text := ansi.Strip(c.lines[i])
	for _, button := range []struct {
		label   string
		confirm bool
	}{{"[ Back ]", false}, {"[ Confirm ]", true}} {
		start := strings.Index(text, button.label)
		if start < 0 {
			continue
		}
		from := r.x + 1 + ansi.StringWidth(text[:start])
		if x >= from && x < from+ansi.StringWidth(button.label) {
			m.review.confirmFocused = button.confirm
		}
	}
}

// scrollPanel moves the panel under the pointer by delta, without moving
// the focus: [0] and [6] scroll, a list moves its cursor.
func (m *Model) scrollPanel(p panelID, delta int) {
	switch p {
	case mainPanel, logPanel:
		focus := m.focus
		m.focus = p
		m.scroll(delta)
		m.focus = focus
	case statusPanel:
	default:
		area, focus := m.area, m.focus
		m.setFocus(p)
		m.move(delta)
		m.area, m.focus = area, focus
	}
}
