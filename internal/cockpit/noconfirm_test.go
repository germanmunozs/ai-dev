package cockpit

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestNoInputStartsACommandWithoutConfirm proves F018-FR-015, FR-017 and
// SC-004: from every mode reachable on the fixture, no key and no click or
// wheel event on any cell starts a command, except Enter sent in a review
// whose Confirm is already focused.
func TestNoInputStartsACommandWithoutConfirm(t *testing.T) {
	type state struct {
		area string
		keys []string
	}
	states := map[string]state{
		"palette":           {"Features", []string{":"}},
		"form run-agent":    {"Features", []string{"enter", "enter"}},
		"form approve":      {"Features", []string{"enter", "j", "enter"}},
		"review setup":      {"Agents", []string{"enter", "enter"}},
		"review run-agent":  {"Features", []string{"enter", "enter", "x", "enter"}},
		"review focused":    {"Features", []string{"enter", "enter", "x", "enter", "tab"}},
		"review advise ask": {"Advisor", []string{"enter", "j", "j", "enter", "c", "o", "d", "e", "x", "-", "c", "l", "i", "enter"}},
	}
	for _, area := range areaOrder {
		states["browse "+area] = state{area, nil}
		states["detail "+area] = state{area, []string{"enter"}}
		states["filter "+area] = state{area, []string{"/"}}
		states["help "+area] = state{area, []string{"?"}}
	}
	for _, focus := range []string{"0", "6"} {
		states["browse ["+focus+"]"] = state{"Features", []string{focus}}
	}
	keys := []string{"enter", "tab", "shift+tab", "esc", "up", "down", "ctrl+p", "space"}
	for r := rune(33); r < 127; r++ {
		keys = append(keys, string(r))
	}

	base, _ := newLoaded(t, defaultSource())
	cases, confirmed := 0, 0
	for _, size := range [][2]int{{100, 30}, {90, 26}} {
		sized, _ := update(base, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for name, s := range states {
			start, runner := withRunner(goTo(t, sized, s.area))
			start, _ = press(t, start, s.keys...)
			for _, want := range []string{"palette", "form", "review", "detail", "filter", "help"} {
				// As in 012, the Dashboard has no filter, and areas without
				// actions have no detail mode.
				absent := map[string]bool{"filter Dashboard": true, "detail Dashboard": true, "detail Environment": true}
				if strings.HasPrefix(name, want) && start.Mode() != want && !absent[name] {
					t.Fatalf("state %q reached mode %s", name, start.Mode())
				}
			}
			for _, k := range keys {
				confirmable := start.mode == reviewMode && start.review.confirmFocused
				before := len(runner.calls)
				press(t, start, k)
				cases++
				if len(runner.calls) > before {
					if !(confirmable && k == "enter") {
						t.Fatalf("%d×%d %s: key %q started %q", size[0], size[1], name, k, runner.calls)
					}
					confirmed++
				}
			}
			calls := len(runner.calls)
			for y := range size[1] {
				for x := range size[0] {
					for _, msg := range []tea.Msg{click(x, y), wheel(x, y, tea.MouseWheelDown), wheel(x, y, tea.MouseWheelUp)} {
						next, cmd := update(start, msg)
						cases++
						if cmd != nil || len(runner.calls) != calls || next.mode == runningMode {
							t.Fatalf("%d×%d %s: %v at %d,%d acted: %q", size[0], size[1], name, msg, x, y, runner.calls)
						}
					}
				}
			}
		}
	}
	if confirmed == 0 {
		t.Fatal("the confirmation path never ran: the test proves nothing")
	}
	t.Logf("%d states × 2 sizes, %d inputs, %d confirmed by Enter on a focused Confirm", len(states), cases, confirmed)
}
