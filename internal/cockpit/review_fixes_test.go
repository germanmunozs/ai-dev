package cockpit

import (
	"errors"
	"strings"
	"testing"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// Regression tests for the findings of the T038 review (/code-review,
// 2026-12-06). Each one failed before its fix.

// F1, F4: in ASCII mode every row keeps the window's width and only ASCII
// reaches the screen, in every mode, with lines long enough to be cut.
func TestASCIIModeInEveryMode(t *testing.T) {
	source := defaultSource()
	source.repo = lines(strings.Repeat("x", 300))
	source.rows[0].Detail = append(source.rows[0].Detail, Sanitize(strings.Repeat("y", 300)+"\xff"))
	base, _ := newLoaded(t, source)
	base.cfg.ASCII = true
	for _, keys := range [][]string{nil, {"enter"}, {":"}, {"?"}, {"/"}, {"enter", "enter"}, {"enter", "enter", "x", "enter"}, {"4"}} {
		for _, size := range [][2]int{{100, 30}, {80, 24}} {
			m, _ := update(base, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			m, _ = press(t, m, keys...)
			assertFits(t, m)
			for _, r := range screen(m) {
				if r > unicode.MaxASCII {
					t.Fatalf("%v at %d×%d: non-ASCII %q:\n%s", keys, size[0], size[1], r, screen(m))
				}
			}
		}
	}
}

// F2, F9: the review's buttons stay visible whichever button is focused, and
// a detail line that happens to start with "> " does not steal the anchor.
func TestMarkedLineStaysVisible(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m, _ = update(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	m = openRunAgentReview(t, m, strings.Repeat("long words ", 80))
	for _, key := range []string{"tab", "shift+tab", "tab"} {
		m, _ = press(t, m, key)
		if !strings.Contains(panelText(m, mainPanel), "[ Confirm ]") {
			t.Fatalf("after %s the buttons are not shown:\n%s", key, panelText(m, mainPanel))
		}
	}
	source := defaultSource()
	for range 40 {
		source.rows[0].Detail = append(source.rows[0].Detail, Sanitize("> a quoted line, not a selection"))
	}
	d, _ := newLoaded(t, source)
	d, _ = update(d, tea.WindowSizeMsg{Width: 80, Height: 24})
	d, _ = press(t, d, "enter", "j")
	if main := panelText(d, mainPanel); !strings.Contains(main, "> Approve the feature") {
		t.Fatalf("the selected action is not shown:\n%s", main)
	}
}

// F3: the wheel never moves a list's selection under a review, a form, the
// palette or the help.
func TestWheelKeepsTheSelectionUnderAPendingAction(t *testing.T) {
	base, _ := newLoaded(t, defaultSource())
	for _, keys := range [][]string{{"enter", "enter", "x", "enter"}, {"enter", "enter"}, {":"}, {"?"}} {
		m, _ := press(t, base, keys...)
		x, y := find(t, m, "002-done")
		m, _ = update(m, wheel(x, y, tea.MouseWheelDown))
		if m.SelectedFeature() != "001-alpha" {
			t.Fatalf("%v: the wheel moved the selection to %s", keys, m.SelectedFeature())
		}
	}
}

// F5: the wheel over another list leaves the detail panel's scroll alone.
func TestWheelKeepsTheDetailScroll(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m.mainScroll = 2
	r := layout(m.width, m.height, m.focus, m.mode).rects[repositoryPanel]
	m, _ = update(m, wheel(r.x+2, r.y+2, tea.MouseWheelDown))
	if m.mainScroll != 2 || m.focus != featuresPanel || m.AreaName() != "Features" {
		t.Fatalf("scroll %d focus %d area %s", m.mainScroll, m.focus, m.AreaName())
	}
}

// F6: an active filter stays visible, and the cursor's line is the first
// scrolled line, as in 012.
func TestFilterLineStaysVisible(t *testing.T) {
	source := defaultSource()
	source.repo = lines("a1", "a2", "a3", "a4", "a5")
	m, _ := newLoaded(t, source)
	m = goTo(t, m, "Repository")
	m, _ = press(t, m, "/", "a", "enter", "j", "j")
	text := panelText(m, repositoryPanel)
	if !strings.HasPrefix(text, "filter: a") || !strings.Contains(text, "\na3") || strings.Contains(text, "a2") {
		t.Fatalf("panel:\n%s", text)
	}
}

// F7: a scroll left from longer content never leaves the detail panel blank.
func TestStaleDetailScroll(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m.mainScroll = 400
	if strings.TrimSpace(panelText(m, mainPanel)) == "" {
		t.Fatal("the detail panel is blank")
	}
}

// F8: the status line and the log classify a command's end once, alike.
func TestStatusAndLogAgree(t *testing.T) {
	for _, c := range []struct {
		err             error
		status, outcome string
	}{
		{nil, "The command exited with code 0.", "exit 0"},
		{CommandExit{Code: 3}, "The command exited with code 3.", "exit 3"},
		{CommandExit{Signaled: true}, "The command was terminated by a signal.", "terminated by a signal"},
		{errors.New("no such file"), "The command could not be run: no such file", "could not be launched"},
	} {
		status, outcome := classify(c.err)
		if status != c.status || outcome != c.outcome {
			t.Errorf("%v: %q, %q", c.err, status, outcome)
		}
	}
}
