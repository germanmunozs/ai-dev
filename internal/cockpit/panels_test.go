package cockpit

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func stripped(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = strings.TrimRight(ansi.Strip(line), " ")
	}
	return out
}

// TestStatusPanelIsTheDashboard proves F018-FR-008 and analysis U1: the five
// Dashboard rows of 012, then the evaluation time; no blank line, no hint.
func TestStatusPanelIsTheDashboard(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	got := stripped(m.panelContent(statusPanel, 60, 6).lines)
	rows := m.sized(60, 0).dashboardBody()
	want := append(stripped(rows[1:6]), "evaluated 15:04:05")
	if !slices.Equal(got, want) {
		t.Fatalf("status\n%q\nwant\n%q", got, want)
	}
}

// TestLinePanelsAreTheAreas proves F018-FR-009 and SC-003 for panels 3–5: the
// lines of 012's area, unchanged, and panel 3 on each sub-tab.
func TestLinePanelsAreTheAreas(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	source := defaultSource()
	for _, c := range []struct {
		panel  panelID
		subTab int
		want   []Text
	}{
		{envAgentsPanel, 0, source.env}, {envAgentsPanel, 1, source.agents},
		{repositoryPanel, 0, source.repo}, {advisorPanel, 0, source.advisor.Lines},
	} {
		m.subTab = c.subTab
		content := m.panelContent(c.panel, 120, 10)
		var want []string
		for _, line := range c.want {
			want = append(want, line.String())
		}
		if !slices.Equal(content.lines, want) {
			t.Errorf("panel %d tab %d:\n%q\nwant\n%q", c.panel, c.subTab, content.lines, want)
		}
	}
	m.subTab = 0
	if c := m.panelContent(envAgentsPanel, 40, 4); !slices.Equal(c.tabs, []string{"Environment", "Agents"}) || c.tab != 0 {
		t.Fatalf("tabs %q %d", c.tabs, c.tab)
	}
}

// TestFeaturesPanelColumns proves F018-FR-009 and analysis A1: name and state
// always; NEXT, AGENT, AVAILABILITY, SOURCE in order, only while whole; at a
// wide panel, 012's table.
func TestFeaturesPanelColumns(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	for _, c := range []struct {
		w    int
		cols []string
	}{
		{32, featureColumns[:2]}, {50, featureColumns[:3]}, {120, featureColumns},
	} {
		content := m.panelContent(featuresPanel, c.w, 10)
		lines := stripped(content.lines)
		header := strings.Fields(lines[0])
		if !slices.Equal(header, c.cols) {
			t.Errorf("width %d: columns %q, want %q", c.w, header, c.cols)
		}
		for i, line := range lines {
			if strings.Contains(line, "…") || ansi.StringWidth(line) > c.w {
				t.Errorf("width %d: line %d cut or too wide: %q", c.w, i, line)
			}
		}
		for _, row := range m.features {
			if !slices.ContainsFunc(lines, func(l string) bool {
				return strings.Contains(l, row.Name.String()) && strings.Contains(l, row.State.String())
			}) {
				t.Errorf("width %d: no line with %s and %s", c.w, row.Name, row.State)
			}
		}
		if !slices.Equal(content.rowOf, []int{-1, 0, 1, 2}) || content.selected != 1 || content.position != 1 || content.total != 3 {
			t.Errorf("width %d: rowOf %v selected %d position %d of %d", c.w, content.rowOf, content.selected, content.position, content.total)
		}
	}
	rows := [][]string{featureColumns}
	for _, row := range m.features {
		rows = append(rows, featureCells(row))
	}
	if got, want := stripped(m.panelContent(featuresPanel, 120, 10).lines)[0], "  "+alignColumns(rows)[0]; got != want {
		t.Fatalf("wide header %q, want 012's %q", got, want)
	}
}

// TestPanelsSayWhenLoadingOrFailed proves F018 User Story 1 scenario 2: each
// panel reports its own state in its frame.
func TestPanelsSayWhenLoadingOrFailed(t *testing.T) {
	m := New(Config{Context: context.Background(), Source: defaultSource(), Runner: &fakeRunner{}, Now: func() time.Time { return fixedNow }})
	m, _ = update(m, tea.WindowSizeMsg{Width: 160, Height: 50})
	for _, p := range []panelID{featuresPanel, envAgentsPanel, repositoryPanel, advisorPanel} {
		if text := panelText(m, p); text != "evaluating…" {
			t.Errorf("panel %d while loading: %q", p, text)
		}
	}
	if text := panelText(m, statusPanel); !strings.HasSuffix(text, "evaluating…") {
		t.Errorf("status while loading: %q", text)
	}
	source := defaultSource()
	source.featErr, source.repoErr = errBoom, errBoom
	m, _ = newLoaded(t, source)
	if text := panelText(m, featuresPanel); !strings.Contains(text, "failed: the features cannot be evaluated") {
		t.Errorf("features failure: %q", text)
	}
	if text := panelText(m, repositoryPanel); !strings.Contains(text, "failed: this view cannot be evaluated") {
		t.Errorf("repository failure: %q", text)
	}
}

// TestMainPanelFollowsTheFocus proves F018-FR-010 and analysis I1.
func TestMainPanelFollowsTheFocus(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	main := panelText(m, mainPanel)
	for _, want := range []string{"Feature: 001-alpha", "State: draft", "Next: step_recommended", "Agent: claude-code",
		"Availability: available", "Source: built_in", `outcome=state_reported feature="001-alpha"`,
		"Run the agent of the next step (available)", "Approve the feature (available)"} {
		if !strings.Contains(main, want) {
			t.Errorf("feature detail lacks %q:\n%s", want, main)
		}
	}
	m = goTo(t, m, "Repository")
	if main := panelText(m, mainPanel); !strings.Contains(main, "Initialize repository (available)") {
		t.Errorf("repository actions:\n%s", main)
	}
	m.setFocus(logPanel)
	if main := panelText(m, mainPanel); !strings.Contains(main, "Initialize repository (available)") {
		t.Errorf("[6] does not keep the area:\n%s", main)
	}
}

// TestMainPanelShowsTheModes proves F018-FR-010 for the form, review,
// palette and help, and that the review's command is wrapped, never cut,
// at the panel's width (F012-FR-009).
func TestMainPanelShowsTheModes(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	form, _ := press(t, m, "enter", "enter")
	if main := panelText(form, mainPanel); !strings.Contains(main, "instruction (required)") {
		t.Errorf("form:\n%s", main)
	}
	instruction := strings.Repeat("word ", 40) + "END"
	review := typeText(t, form, instruction)
	review, _ = press(t, review, "enter")
	main := panelText(review, mainPanel)
	if !strings.Contains(main, "[ Confirm ]") || !strings.Contains(strings.ReplaceAll(main, "\n  ", ""), instruction) {
		t.Errorf("review does not show the whole command:\n%s", main)
	}
	palette, _ := press(t, m, ":")
	if main := panelText(palette, mainPanel); !strings.Contains(main, "Go to Agents") {
		t.Errorf("palette:\n%s", main)
	}
	help, _ := press(t, m, "?")
	if main := panelText(help, mainPanel); !strings.Contains(main, "Keys") {
		t.Errorf("help:\n%s", main)
	}
}

// TestMainPanelKeepsTheSelectionVisible: with more lines than rows, the
// marked line (here the review's buttons) is drawn.
func TestMainPanelKeepsTheSelectionVisible(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m, _ = update(m, tea.WindowSizeMsg{Width: 100, Height: 30})
	m, _ = press(t, m, "enter", "enter")
	m = typeText(t, m, strings.Repeat("long instruction ", 60))
	m, _ = press(t, m, "enter")
	if main := panelText(m, mainPanel); !strings.Contains(main, "[ Confirm ]") {
		t.Fatalf("the buttons scrolled away:\n%s", main)
	}
}
