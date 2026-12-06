package cockpit

// panelID is one bordered region of the screen (F018-FR-001), numbered as
// its title shows it.
type panelID int

const (
	mainPanel panelID = iota
	statusPanel
	featuresPanel
	envAgentsPanel
	repositoryPanel
	advisorPanel
	logPanel
	panelCount
)

var panelNames = [panelCount]string{"Detail", "Status", "Features", "Environment - Agents", "Repository", "Advisor", "Command log"}

// Below the full-layout threshold one panel is drawn at a time (F018-FR-004).
const fullWidth, fullHeight = 100, 30

type rect struct{ x, y, w, h int }

type layoutKind int

const (
	tooSmall layoutKind = iota
	single
	full
)

// layoutPlan is where every visible panel is drawn, borders included, and
// the row of the bottom key line.
type layoutPlan struct {
	kind  layoutKind
	rects map[panelID]rect
	bar   int
}

// layout depends on its arguments only, so the view and the mouse agree on
// what is where (R-03).
func layout(width, height int, focus panelID, md mode) layoutPlan {
	if width < minWidth || height < minHeight {
		return layoutPlan{kind: tooSmall}
	}
	bar := height - 1
	if width < fullWidth || height < fullHeight {
		shown := focus
		switch md {
		case detailMode, formMode, reviewMode, paletteMode, helpMode:
			shown = mainPanel
		}
		return layoutPlan{kind: single, bar: bar, rects: map[panelID]rect{shown: {x: 0, y: 1, w: width, h: height - 2}}}
	}
	left := max(34, width/3)
	rest := bar - 8
	unit := rest / 5
	rects := map[panelID]rect{statusPanel: {0, 0, left, 8}}
	y := 8
	for _, p := range []struct {
		id panelID
		h  int
	}{{featuresPanel, rest - 3*unit}, {envAgentsPanel, unit}, {repositoryPanel, unit}, {advisorPanel, unit}} {
		rects[p.id] = rect{0, y, left, p.h}
		y += p.h
	}
	logHeight := max(6, bar/4)
	rects[mainPanel] = rect{left, 0, width - left, bar - logHeight}
	rects[logPanel] = rect{left, bar - logHeight, width - left, logHeight}
	return layoutPlan{kind: full, rects: rects, bar: bar}
}
