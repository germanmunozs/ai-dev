package cockpit

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var areaOrder = []string{"Dashboard", "Features", "Environment", "Agents", "Repository", "Advisor"}

// TestOpensOnFeatures proves F018 User Story 1 scenario 1 (analysis I1).
func TestOpensOnFeatures(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	if m.focus != featuresPanel || m.AreaName() != "Features" {
		t.Fatalf("focus %d area %s", m.focus, m.AreaName())
	}
}

// TestTabCyclesEveryPanel proves F018 User Story 2 scenario 2 and
// F012-FR-013 read with "panel": Tab and Shift-Tab visit 0…6 in order and
// wrap; [0] and [6] keep the area of the last list panel (R-02).
func TestTabCyclesEveryPanel(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	steps := []struct {
		focus panelID
		area  string
	}{
		{envAgentsPanel, "Environment"}, {repositoryPanel, "Repository"}, {advisorPanel, "Advisor"},
		{logPanel, "Advisor"}, {mainPanel, "Advisor"}, {statusPanel, "Dashboard"}, {featuresPanel, "Features"},
	}
	for i, want := range steps {
		m, _ = press(t, m, "tab")
		if m.focus != want.focus || m.AreaName() != want.area {
			t.Fatalf("Tab %d: focus %d area %s, want %d %s", i+1, m.focus, m.AreaName(), want.focus, want.area)
		}
	}
	for i := len(steps) - 2; i >= 0; i-- {
		m, _ = press(t, m, "shift+tab")
		if m.focus != steps[i].focus {
			t.Fatalf("Shift-Tab: focus %d, want %d", m.focus, steps[i].focus)
		}
	}
	m, _ = press(t, m, "shift+tab")
	if m.focus != featuresPanel {
		t.Fatalf("Shift-Tab does not wrap back: %d", m.focus)
	}
}

// TestPanelsSelectTheirArea proves the panel → area mapping of data-model
// "Panel": [3] presents Environment or Agents by its sub-tab, and focusing
// [0] or [6] keeps the area.
func TestPanelsSelectTheirArea(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	for _, c := range []struct {
		panel  panelID
		subTab int
		area   string
	}{
		{statusPanel, 0, "Dashboard"}, {featuresPanel, 0, "Features"}, {envAgentsPanel, 0, "Environment"},
		{envAgentsPanel, 1, "Agents"}, {repositoryPanel, 0, "Repository"}, {advisorPanel, 0, "Advisor"},
		{mainPanel, 0, "Advisor"}, {logPanel, 0, "Advisor"},
	} {
		m.subTab = c.subTab
		m.setFocus(c.panel)
		if m.AreaName() != c.area {
			t.Errorf("panel %d sub-tab %d: area %s, want %s", c.panel, c.subTab, m.AreaName(), c.area)
		}
	}
}

// TestDashboardSummarizesEveryArea proves US1 scenario 1.
func TestDashboardSummarizesEveryArea(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	view := screen(goTo(t, m, "Dashboard"))
	for _, want := range []string{"Features", "3 features", "1 draft", "1 approved", "1 state_invalid",
		"Environment", "Overall: Ready", "Agents", "outcome=not_configured", "Repository", "project:"} {
		if !strings.Contains(view, want) {
			t.Errorf("dashboard lacks %q:\n%s", want, view)
		}
	}
}

// TestMoveAndClamp: j, k and the arrows move the selection and clamp.
func TestMoveAndClamp(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	if m.SelectedFeature() != "001-alpha" {
		t.Fatalf("initial selection %q", m.SelectedFeature())
	}
	m, _ = press(t, m, "j", "down", "j", "j")
	if m.SelectedFeature() != "003-broken" {
		t.Fatalf("after moving down: %q", m.SelectedFeature())
	}
	m, _ = press(t, m, "k", "up", "k", "k")
	if m.SelectedFeature() != "001-alpha" {
		t.Fatalf("after moving up: %q", m.SelectedFeature())
	}
}

// TestFilter: / filters the current list and Esc clears it.
func TestFilter(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m, _ = press(t, m, "/")
	m = typeText(t, m, "brok")
	view := screen(m)
	if strings.Contains(view, "001-alpha") || !strings.Contains(view, "003-broken") {
		t.Fatalf("filter not applied:\n%s", view)
	}
	m, _ = press(t, m, "enter")
	if m.SelectedFeature() != "003-broken" {
		t.Fatalf("selection under filter: %q", m.SelectedFeature())
	}
	m, _ = press(t, m, "/", "esc")
	if !strings.Contains(screen(m), "001-alpha") {
		t.Fatalf("Esc did not clear the filter:\n%s", screen(m))
	}
	m, _ = press(t, goTo(t, m, "Environment"), "/")
	m = typeText(t, m, "Overall")
	if view := screen(m); strings.Contains(view, "[PASS] Git") || !strings.Contains(view, "Overall: Ready") {
		t.Fatalf("line filter not applied:\n%s", view)
	}
}

// TestPaletteListsAreasAndActions proves F012-FR-014 and US1 scenario 3:
// one entry per area, the Environment and Agents included (F018 C1), the
// two panels of their own, the help, and every action.
func TestPaletteListsAreasAndActions(t *testing.T) {
	for _, open := range []string{":", "ctrl+p"} {
		m, _ := newLoaded(t, defaultSource())
		m, _ = press(t, m, open)
		view := screen(m)
		for _, entry := range []string{"Go to Detail", "Go to Status", "Go to Features", "Go to Environment", "Go to Agents",
			"Go to Repository", "Go to Advisor", "Go to Command log", "Help"} {
			if !strings.Contains(view, entry) {
				t.Errorf("%s: palette lacks %q:\n%s", open, entry, view)
			}
		}
		for _, action := range Actions() {
			if !strings.Contains(view, action.Title) {
				t.Errorf("%s: palette lacks action %q:\n%s", open, action.Title, view)
			}
		}
		m = typeText(t, m, "appr")
		view = screen(m)
		if !strings.Contains(view, "Approve the feature") || strings.Contains(view, "Go to Agents") {
			t.Fatalf("palette not filtered:\n%s", view)
		}
		if !strings.Contains(view, "available") {
			t.Fatalf("palette does not show availability:\n%s", view)
		}
	}
}

// TestPaletteShowsUnavailableReasonAndStartsNothing: an unavailable action
// is listed with its reason and cannot be started.
func TestPaletteShowsUnavailableReasonAndStartsNothing(t *testing.T) {
	m, runner := newLoaded(t, defaultSource())
	m, _ = press(t, m, "j") // 002-done, terminal
	m, _ = press(t, m, ":")
	m = typeText(t, m, "approve")
	if !strings.Contains(screen(m), "unavailable: the feature is in a terminal state") {
		t.Fatalf("no reason:\n%s", screen(m))
	}
	m, _ = press(t, m, "enter", "tab", "enter")
	if m.Mode() == "form" || m.Mode() == "review" || len(runner.calls) != 0 {
		t.Fatalf("unavailable action opened: mode %s, calls %q", m.Mode(), runner.calls)
	}
}

// TestPaletteGoesToPanels: each "Go to" entry focuses its panel, Agents on
// sub-tab 1, and "Help" opens the help (F018 C1).
func TestPaletteGoesToPanels(t *testing.T) {
	for _, c := range []struct {
		typed string
		focus panelID
		area  string
		mode  string
	}{
		{"Go to Repo", repositoryPanel, "Repository", "browse"},
		{"Go to Agents", envAgentsPanel, "Agents", "browse"},
		{"Go to Env", envAgentsPanel, "Environment", "browse"},
		{"Go to Status", statusPanel, "Dashboard", "browse"},
		{"Go to Command", logPanel, "Features", "browse"},
		{"Help", featuresPanel, "Features", "help"},
	} {
		m, _ := newLoaded(t, defaultSource())
		m, _ = press(t, m, ":")
		m = typeText(t, m, c.typed)
		m, _ = press(t, m, "enter")
		if m.focus != c.focus || m.AreaName() != c.area || m.Mode() != c.mode {
			t.Errorf("%q: focus %d area %s mode %s", c.typed, m.focus, m.AreaName(), m.Mode())
		}
	}
}

// TestHelpListsKeysAndReturns proves US1 scenario 2 and F012-FR-015.
func TestHelpListsKeysAndReturns(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m, _ = press(t, m, "j", "?")
	view := screen(m)
	for _, want := range []string{"Tab", "Shift-Tab", "next or previous panel", "0-6", "focus the panel of that number",
		"[ / ]", "sub-tab", "a click never confirms", "Shift-drag", "j/k", "Enter", "/", "Ctrl-P", "?", "r", "Esc", "q", "Ctrl-C"} {
		if !strings.Contains(view, want) {
			t.Errorf("help lacks %q:\n%s", want, view)
		}
	}
	m, _ = press(t, m, "esc")
	if m.AreaName() != "Features" || m.SelectedFeature() != "002-done" || m.Mode() != "browse" {
		t.Fatalf("help did not return: %s %s %s", m.AreaName(), m.SelectedFeature(), m.Mode())
	}
}

// TestQuit: q quits from the top level only; Ctrl-C quits outside a
// running command; both exit 0.
func TestQuit(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	if _, cmd := press(t, m, "q"); !quits(cmd) {
		t.Fatal("q did not quit")
	}
	inPalette, _ := press(t, m, ":")
	if _, cmd := press(t, inPalette, "q"); quits(cmd) {
		t.Fatal("q quit from the palette")
	}
	if next, cmd := press(t, inPalette, "ctrl+c"); !quits(cmd) || next.ExitCode() != 0 {
		t.Fatal("Ctrl-C did not quit with 0")
	}
}

// TestSignalsQuitWithTheirCodes (R-04, contracts/cockpit.md).
func TestSignalsQuitWithTheirCodes(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	next, cmd := update(m, SignalMsg{})
	if !quits(cmd) || next.ExitCode() != 130 {
		t.Fatalf("SIGINT: quit=%t code=%d", quits(cmd), next.ExitCode())
	}
	next, cmd = update(m, SignalMsg{Terminate: true})
	if !quits(cmd) || next.ExitCode() != 143 {
		t.Fatalf("SIGTERM: quit=%t code=%d", quits(cmd), next.ExitCode())
	}
}

// TestTooSmall proves F012-FR-003: below 80×24 only the notice renders, and
// no input confirms; growing restores the previous view.
func TestTooSmall(t *testing.T) {
	m, runner := newLoaded(t, defaultSource())
	m, _ = press(t, m, "enter", "enter") // run agent form
	m = typeText(t, m, "go")
	m, _ = press(t, m, "enter", "tab") // review, confirm focused
	if m.Mode() != "review" {
		t.Fatalf("mode %s", m.Mode())
	}
	small, _ := update(m, tea.WindowSizeMsg{Width: 79, Height: 30})
	if got := strings.TrimSpace(screen(small)); got != "Terminal too small: 79×30, need 80×24." {
		t.Fatalf("notice %q", got)
	}
	small, _ = press(t, small, "enter", "enter", "y", "space")
	if len(runner.calls) != 0 {
		t.Fatalf("a key confirmed below the minimum size: %q", runner.calls)
	}
	short, _ := update(small, tea.WindowSizeMsg{Width: 120, Height: 23})
	if !strings.Contains(screen(short), "Terminal too small: 120×23") {
		t.Fatalf("height not checked: %q", screen(short))
	}
	grown, _ := update(short, tea.WindowSizeMsg{Width: 80, Height: 24})
	if grown.Mode() != "review" || !strings.Contains(screen(grown), "Confirm") {
		t.Fatalf("view not restored: %s\n%s", grown.Mode(), screen(grown))
	}
}

// TestStatusesAreWords proves F012-FR-019 for the loading and failed states.
func TestStatusesAreWords(t *testing.T) {
	source := defaultSource()
	source.envErr = errBoom
	m, _ := newLoaded(t, source)
	view := screen(goTo(t, m, "Dashboard"))
	if !strings.Contains(view, "failed") || !strings.Contains(view, "ready") {
		t.Fatalf("statuses not given as words:\n%s", view)
	}
	if strings.Contains(m.View().Content, "\x1b]52") {
		t.Fatal("error rendered raw")
	}
}

// TestViewFitsTheWindow: no rendered line is wider than the window, with
// any panel focused.
func TestViewFitsTheWindow(t *testing.T) {
	source := defaultSource()
	source.repo = lines(strings.Repeat("x", 300))
	m, _ := newLoaded(t, source)
	m, _ = update(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	for range panelCount {
		for _, line := range strings.Split(screen(m), "\n") {
			if w := len([]rune(line)); w > 80 {
				t.Fatalf("panel %d: line of width %d: %q", m.focus, w, line)
			}
		}
		if n := strings.Count(screen(m), "\n") + 1; n > 24 {
			t.Fatalf("panel %d: %d lines", m.focus, n)
		}
		m, _ = press(t, m, "tab")
	}
}

// TestPaletteWithoutMatches is the regression test of review F2: moving and
// choosing in an empty palette does nothing and does not panic.
func TestPaletteWithoutMatches(t *testing.T) {
	m, runner := newLoaded(t, defaultSource())
	m, _ = press(t, m, ":")
	m = typeText(t, m, "zzz")
	m, _ = press(t, m, "down", "ctrl+n", "up", "enter")
	if m.Mode() != "palette" || len(runner.calls) != 0 {
		t.Fatalf("mode %s calls %q", m.Mode(), runner.calls)
	}
	_ = m.View()
}

// TestReviewShowsTheWholeCommand is the regression test of review F3: a
// command wider than the window is wrapped, never cut, and a long input
// keeps its cursor and typed end visible.
func TestReviewShowsTheWholeCommand(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m, _ = update(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	m, _ = press(t, m, "enter", "j", "enter")
	m = typeText(t, m, "Germán")
	m, _ = press(t, m, "enter")
	m = typeText(t, m, "specified")
	m, _ = press(t, m, "enter")
	reason := strings.Repeat("reviewed the plan and everything in it ", 3) + "END"
	m = typeText(t, m, reason)
	if !strings.Contains(screen(m), "END▏") {
		t.Fatalf("the typed end and cursor are hidden:\n%s", screen(m))
	}
	m, _ = press(t, m, "enter")
	joined := strings.ReplaceAll(strings.ReplaceAll(panelText(m, mainPanel), "\n  ", ""), "\n", "")
	if !strings.Contains(joined, "--reason="+reason+" -- 001-alpha specified") {
		t.Fatalf("the review does not show the whole command:\n%s", screen(m))
	}
	for _, line := range strings.Split(screen(m), "\n") {
		if w := len([]rune(line)); w > 80 {
			t.Fatalf("line of width %d: %q", w, line)
		}
	}
}

// TestNumberKeysFocusPanels proves F018-FR-013 and User Story 2 scenario 1:
// 0–6 focus their panel in browse mode, and from detail mode return to
// browse.
func TestNumberKeysFocusPanels(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	for _, c := range []struct {
		key   string
		focus panelID
		area  string
	}{
		{"1", statusPanel, "Dashboard"}, {"4", repositoryPanel, "Repository"}, {"3", envAgentsPanel, "Environment"},
		{"5", advisorPanel, "Advisor"}, {"6", logPanel, "Advisor"}, {"0", mainPanel, "Advisor"}, {"2", featuresPanel, "Features"},
	} {
		m, _ = press(t, m, c.key)
		if m.focus != c.focus || m.AreaName() != c.area || m.Mode() != "browse" {
			t.Fatalf("%s: focus %d area %s mode %s", c.key, m.focus, m.AreaName(), m.Mode())
		}
	}
	m, _ = press(t, m, "enter")
	if m.Mode() != "detail" {
		t.Fatalf("mode %s", m.Mode())
	}
	m, _ = press(t, m, "4")
	if m.focus != repositoryPanel || m.Mode() != "browse" {
		t.Fatalf("from detail: focus %d mode %s", m.focus, m.Mode())
	}
}

// TestBracketsChangeTheSubTab proves User Story 2 scenario 3: ] and [ on
// panel 3 switch Environment and Agents; elsewhere they do nothing.
func TestBracketsChangeTheSubTab(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m, _ = press(t, m, "]")
	if m.subTab != 0 || m.AreaName() != "Features" {
		t.Fatalf("] outside panel 3: sub-tab %d area %s", m.subTab, m.AreaName())
	}
	m, _ = press(t, m, "3", "]")
	if m.subTab != 1 || m.AreaName() != "Agents" || !strings.Contains(screen(m), ">[3] Environment [Agents]") {
		t.Fatalf("]: sub-tab %d area %s\n%s", m.subTab, m.AreaName(), screen(m))
	}
	m, _ = press(t, m, "[")
	if m.subTab != 0 || m.AreaName() != "Environment" {
		t.Fatalf("[: sub-tab %d area %s", m.subTab, m.AreaName())
	}
	m, _ = press(t, m, "]", "2", "3")
	if m.AreaName() != "Agents" {
		t.Fatalf("the sub-tab was not kept: %s", m.AreaName())
	}
}

// TestDetailAndLogPanelsScroll: with [0] or [6] focused, j and k scroll that
// panel and move no selection.
func TestDetailAndLogPanelsScroll(t *testing.T) {
	source := defaultSource()
	for i := range 80 {
		source.rows[0].Detail = append(source.rows[0].Detail, Sanitize(fmt.Sprintf("detail line %02d", i)))
	}
	m, _ := newLoaded(t, source)
	m, _ = press(t, m, "0", "j", "j", "j")
	if m.mainScroll != 3 || m.SelectedFeature() != "001-alpha" {
		t.Fatalf("scroll %d selection %s", m.mainScroll, m.SelectedFeature())
	}
	if main := panelText(m, mainPanel); strings.Contains(main, "Next: step_recommended") || !strings.HasPrefix(main, "Agent: claude-code") {
		t.Fatalf("main panel not scrolled:\n%s", main)
	}
	m, _ = press(t, m, "k", "k", "k", "k")
	if m.mainScroll != 0 {
		t.Fatalf("scroll %d", m.mainScroll)
	}
	for range 200 {
		m, _ = press(t, m, "j")
	}
	if main := panelText(m, mainPanel); !strings.Contains(main, "detail line 79") {
		t.Fatalf("cannot scroll to the end:\n%s", main)
	}
	m, _ = press(t, m, "k")
	if !strings.Contains(panelText(m, mainPanel), "detail line 78") {
		t.Fatal("k does not scroll back at once from the end")
	}
	m, _ = press(t, m, "6", "j")
	if m.logScroll != 0 || m.SelectedFeature() != "001-alpha" {
		t.Fatalf("empty log scrolled: %d", m.logScroll)
	}
	m, _ = press(t, m, "0", "enter")
	if m.Mode() != "detail" || m.AreaName() != "Features" {
		t.Fatalf("Enter on [0]: %s %s", m.Mode(), m.AreaName())
	}
}

// TestInputsKeepDigitsAndBrackets proves F018-FR-014.
func TestInputsKeepDigitsAndBrackets(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	filter, _ := press(t, m, "/")
	filter = typeText(t, filter, "0[6]1")
	if filter.focus != featuresPanel || filter.filters[featuresArea] != "0[6]1" {
		t.Fatalf("filter: focus %d text %q", filter.focus, filter.filters[featuresArea])
	}
	form, _ := press(t, m, "enter", "enter")
	form = typeText(t, form, "3]2[")
	if form.focus != featuresPanel || form.form.inputs[0].value() != "3]2[" {
		t.Fatalf("form: focus %d text %q", form.focus, form.form.inputs[0].value())
	}
	palette, _ := press(t, m, ":")
	palette = typeText(t, palette, "5")
	if palette.focus != featuresPanel || palette.paletteInput.value() != "5" {
		t.Fatalf("palette: focus %d text %q", palette.focus, palette.paletteInput.value())
	}
	for _, md := range [][]string{{"?"}, {"enter", "enter", "x", "enter"}} {
		other, _ := press(t, m, md...)
		before := other.Mode()
		other, _ = press(t, other, "4", "]")
		if other.focus != featuresPanel || other.subTab != 0 || other.Mode() != before {
			t.Fatalf("%s: focus %d sub-tab %d mode %s", before, other.focus, other.subTab, other.Mode())
		}
	}
}

// TestReturnKeepsFocusAndSubTab proves User Story 2 scenario 5.
func TestReturnKeepsFocusAndSubTab(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m, _ = press(t, m, "3", "]", "enter", "enter") // Agents: review of setup
	if m.Mode() != "review" {
		t.Fatalf("mode %s", m.Mode())
	}
	m, _ = press(t, m, "esc", "esc", "?", "esc")
	if m.focus != envAgentsPanel || m.subTab != 1 || m.AreaName() != "Agents" || m.Mode() != "browse" {
		t.Fatalf("focus %d sub-tab %d area %s mode %s", m.focus, m.subTab, m.AreaName(), m.Mode())
	}
}
