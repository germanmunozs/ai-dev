package cockpit

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func click(x, y int) tea.MouseClickMsg {
	return tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}
}

func wheel(x, y int, button tea.MouseButton) tea.MouseWheelMsg {
	return tea.MouseWheelMsg{X: x, Y: y, Button: button}
}

// find is the screen position of the first cell of text, or fails.
func find(t *testing.T, m Model, text string) (int, int) {
	t.Helper()
	for y, row := range strings.Split(screen(m), "\n") {
		if i := strings.Index(row, text); i >= 0 {
			return ansi.StringWidth(row[:i]), y
		}
	}
	t.Fatalf("%q not on screen:\n%s", text, screen(m))
	return 0, 0
}

func mouse(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	m, cmd := update(m, msg)
	if cmd != nil {
		t.Fatalf("%v returned a command", msg)
	}
	return m
}

// TestClickFocusesAndSelects proves F018-FR-016 and User Story 4 scenario 1.
func TestClickFocusesAndSelects(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	plan := layout(m.width, m.height, m.focus, m.mode)
	for p := range panelCount {
		r := plan.rects[p]
		m = mouse(t, m, click(r.x+r.w/2, r.y+r.h-2))
		if m.focus != p {
			t.Fatalf("click in panel %d focused %d", p, m.focus)
		}
	}
	m = mouse(t, m, click(find(t, m, "003-broken")))
	if m.focus != featuresPanel || m.SelectedFeature() != "003-broken" || !strings.Contains(panelText(m, mainPanel), "Feature: 003-broken") {
		t.Fatalf("row click: focus %d selection %s", m.focus, m.SelectedFeature())
	}
	x, y := find(t, m, "[Environment] Agents")
	m = mouse(t, m, click(x+len("[Environment] "), y))
	if m.focus != envAgentsPanel || m.subTab != 1 || m.AreaName() != "Agents" {
		t.Fatalf("sub-tab click: focus %d sub-tab %d area %s", m.focus, m.subTab, m.AreaName())
	}
}

// TestClickOnAnActionOnlySelectsIt proves F018-FR-017 in detail mode.
func TestClickOnAnActionOnlySelectsIt(t *testing.T) {
	m, runner := newLoaded(t, defaultSource())
	m, _ = press(t, m, "enter")
	m = mouse(t, m, click(find(t, m, "Approve the feature (available)")))
	if m.Mode() != "detail" || m.actionCursor != 1 || len(runner.calls) != 0 {
		t.Fatalf("mode %s cursor %d calls %q", m.Mode(), m.actionCursor, runner.calls)
	}
	m = mouse(t, m, click(find(t, m, "003-broken")))
	if m.Mode() != "browse" || m.SelectedFeature() != "003-broken" {
		t.Fatalf("click on the list from detail: %s %s", m.Mode(), m.SelectedFeature())
	}
}

// TestClickOnReviewButtonsOnlyFocuses proves F018-FR-017 and User Story 4
// scenario 3.
func TestClickOnReviewButtonsOnlyFocuses(t *testing.T) {
	m, runner := newLoaded(t, defaultSource())
	m = openRunAgentReview(t, m, "go")
	for range 3 {
		m = mouse(t, m, click(find(t, m, "[ Confirm ]")))
		if !m.review.confirmFocused || m.Mode() != "review" || len(runner.calls) != 0 {
			t.Fatalf("confirm click: focused %t mode %s calls %q", m.review.confirmFocused, m.Mode(), runner.calls)
		}
	}
	m = mouse(t, m, click(find(t, m, "[ Back ]")))
	if m.review.confirmFocused || m.Mode() != "review" {
		t.Fatalf("back click: focused %t mode %s", m.review.confirmFocused, m.Mode())
	}
	m = mouse(t, m, click(find(t, m, "[ Confirm ]")))
	press(t, m, "enter")
	if len(runner.calls) != 1 {
		t.Fatalf("Enter on the clicked Confirm: calls %q", runner.calls)
	}
}

// TestWheelScrollsWithoutFocus proves User Story 4 scenario 2.
func TestWheelScrollsWithoutFocus(t *testing.T) {
	source := defaultSource()
	source.repo = nil
	for i := range 30 {
		source.repo = append(source.repo, Sanitize(strings.Repeat("r", 3)+string(rune('A'+i%26))))
	}
	m, _ := newLoaded(t, source)
	x, y := find(t, m, "rrrB") // "rrrA" is also the Status summary
	m = mouse(t, m, wheel(x, y, tea.MouseWheelDown))
	if m.focus != featuresPanel || m.cursor[repositoryArea] != 1 {
		t.Fatalf("wheel down: focus %d scroll %d", m.focus, m.cursor[repositoryArea])
	}
	m = mouse(t, m, wheel(x, y, tea.MouseWheelUp))
	if m.cursor[repositoryArea] != 0 {
		t.Fatalf("wheel up: scroll %d", m.cursor[repositoryArea])
	}
	m, _ = press(t, m, "4")
	x, y = find(t, m, "002-done")
	m = mouse(t, m, wheel(x, y, tea.MouseWheelDown))
	if m.focus != repositoryPanel || m.SelectedFeature() != "002-done" {
		t.Fatalf("wheel over Features: focus %d selection %s", m.focus, m.SelectedFeature())
	}
}

// TestMouseIgnoredWhereItMustBe proves FR-016's limits: inputs keep their
// text, release and right clicks do nothing, too small and running ignore
// every event.
func TestMouseIgnoredWhereItMustBe(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	plan := layout(m.width, m.height, m.focus, m.mode)
	r := plan.rects[repositoryPanel]
	for _, keys := range [][]string{{"/"}, {"enter", "enter"}, {":"}, {"?"}} {
		state, _ := press(t, m, keys...)
		state = typeText(t, state, "ab")
		before := screen(state)
		state = mouse(t, state, click(r.x+2, r.y+2))
		if state.focus != featuresPanel || screen(state) != before {
			t.Fatalf("%v: a click changed the state", keys)
		}
	}
	for _, msg := range []tea.Msg{tea.MouseReleaseMsg{X: r.x + 2, Y: r.y + 2, Button: tea.MouseLeft},
		tea.MouseClickMsg{X: r.x + 2, Y: r.y + 2, Button: tea.MouseRight}} {
		if got := mouse(t, m, msg); got.focus != featuresPanel {
			t.Fatalf("%T focused %d", msg, got.focus)
		}
	}
	small, _ := update(m, tea.WindowSizeMsg{Width: 70, Height: 20})
	if got := mouse(t, small, click(1, 1)); got.focus != featuresPanel {
		t.Fatal("a click acted below the minimum size")
	}
	running := openRunAgentReview(t, m, "go")
	running, _ = press(t, running, "tab", "enter")
	if got := mouse(t, running, click(r.x+2, r.y+2)); got.focus != featuresPanel || got.Mode() != "running" {
		t.Fatal("a click acted while a command runs")
	}
}

// TestClicksInTheSingleLayout: the drawn panel and the panel-number line.
func TestClicksInTheSingleLayout(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m, _ = update(m, tea.WindowSizeMsg{Width: 90, Height: 26})
	m = mouse(t, m, click(find(t, m, "002-done")))
	if m.SelectedFeature() != "002-done" {
		t.Fatalf("selection %s", m.SelectedFeature())
	}
	x, _ := find(t, m, "6")
	m = mouse(t, m, click(x, 0))
	if m.focus != logPanel || !strings.Contains(screen(m), "[6] Command log") {
		t.Fatalf("number line click: focus %d\n%s", m.focus, screen(m))
	}
}

// TestMouseModeFollowsTheMode proves F018-FR-018 in the view.
func TestMouseModeFollowsTheMode(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	if m.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("mouse reporting off while browsing")
	}
	running := openRunAgentReview(t, m, "go")
	running, _ = press(t, running, "tab", "enter")
	if running.View().MouseMode != tea.MouseModeNone {
		t.Fatal("mouse reporting on while a command runs")
	}
	small, _ := update(m, tea.WindowSizeMsg{Width: 70, Height: 20})
	if small.View().MouseMode != tea.MouseModeNone {
		t.Fatal("mouse reporting on below the minimum size")
	}
}
