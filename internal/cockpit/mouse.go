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
		// Under a review, a form, the palette or the help, the wheel only
		// scrolls [0] and [6]: no list's selection changes beneath a
		// pending action (review F3).
		pending := m.mode != browseMode && m.mode != detailMode && m.mode != filterMode
		if ok && !(pending && p != mainPanel && p != logPanel) {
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
	return c, c.at(y-r.y-1, r.h-2)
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
	if i < 0 || c.actions < 0 {
		return
	}
	if n := c.origin[i] - c.actions; n >= 0 && n < len(m.areaActions()) {
		m.actionCursor = n
	}
}

// clickReview focuses the review button under x, y; it never presses it.
func (m *Model) clickReview(r rect, x, y int) {
	c, i := m.line(mainPanel, r, y)
	if i < 0 || c.origin[i] != c.buttons {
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
		// move works on m.area; the detail panel keeps its scroll unless
		// its own selection moved (review F5).
		area, scroll := m.area, m.mainScroll
		m.area = panelArea(p, m.subTab)
		m.move(delta)
		if m.area != area {
			m.mainScroll = scroll
		}
		m.area = area
	}
}

// panelArea is the area panels 1–5 present.
func panelArea(p panelID, subTab int) areaID {
	switch p {
	case statusPanel:
		return dashboardArea
	case envAgentsPanel:
		if subTab == 1 {
			return agentsArea
		}
		return environmentArea
	case repositoryPanel:
		return repositoryArea
	case advisorPanel:
		return advisorArea
	}
	return featuresArea
}
