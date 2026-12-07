package cockpit

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// toAdvisor focuses the Advisor panel.
func toAdvisor(t *testing.T, m Model) Model {
	t.Helper()
	return goTo(t, m, "Advisor")
}

// shownCommand is the review's command as shown, with its wrapping undone.
func shownCommand(m Model) string {
	view := panelText(m, mainPanel)
	start, end := strings.Index(view, "Command:\n"), strings.Index(view, "\n\nChanges:")
	if start < 0 || end < start {
		return ""
	}
	return strings.ReplaceAll(view[start+len("Command:\n"):end], "\n  ", "")
}

// A1, R-13: the Advisor area follows Repository (and is the last panel of
// the left column, F018-FR-001), and the Dashboard counts the missing
// recommendations by priority.
func TestAdvisorPlacementAndSummary(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m = goTo(t, m, "Dashboard")
	if i := slices.Index(areaOrder, "Advisor"); areaOrder[i-1] != "Repository" || i != len(areaOrder)-1 {
		t.Fatalf("order %v", areaOrder)
	}
	if view := screen(m); !strings.Contains(view, "Advisor") || !strings.Contains(view, "1 missing: 1 high") {
		t.Fatalf("dashboard:\n%s", view)
	}
	source := defaultSource()
	source.advisor = AdvisorView{Lines: lines("No recommendations.")}
	if m, _ := newLoaded(t, source); !strings.Contains(screen(goTo(t, m, "Dashboard")), "no missing recommendations") {
		t.Fatalf("empty:\n%s", screen(m))
	}
	source = defaultSource()
	source.advisor = AdvisorView{High: 2, Medium: 1, Low: 3}
	if m, _ := newLoaded(t, source); !strings.Contains(screen(goTo(t, m, "Dashboard")), "6 missing: 2 high, 1 medium, 3 low") {
		t.Fatalf("counts:\n%s", screen(m))
	}
}

// The area shows the advise report the source gives, sanitized; a failure
// is shown as failed.
func TestAdvisorAreaShowsTheReport(t *testing.T) {
	source := defaultSource()
	source.advisor.Lines = append(source.advisor.Lines, Sanitize("evidence: \x1b[31mred"))
	m := toAdvisor(t, func() Model { m, _ := newLoaded(t, source); return m }())
	view := screen(m)
	if !strings.Contains(view, "[high] guard-authority-files/claude-code  hook  create  missing") || strings.Contains(view, "\x1b[31m") ||
		!strings.Contains(view, "Enter: actions for this area") {
		t.Fatalf("advisor:\n%s", view)
	}
	failing := defaultSource()
	failing.advisorErr = errBoom
	m = toAdvisor(t, func() Model { m, _ := newLoaded(t, failing); return m }())
	if view := screen(m); !strings.Contains(view, "failed: this view cannot be evaluated") || strings.Contains(view, "\x1b]52") {
		t.Fatalf("failure:\n%s", view)
	}
	if source.advisorLoads != 1 {
		t.Fatalf("%d loads", source.advisorLoads)
	}
}

// The plan action asks for the identifiers and the output path, both empty,
// shows the exact command and runs it only after confirmation.
func TestAdvisorPlanAction(t *testing.T) {
	m, runner := newLoaded(t, defaultSource())
	m = toAdvisor(t, m)
	m, _ = press(t, m, "enter")
	view := screen(m)
	for _, title := range []string{"Plan extensions", "Apply an extension plan", "Ask an agent for ideas"} {
		if !strings.Contains(view, title+" (available)") {
			t.Fatalf("missing %q:\n%s", title, view)
		}
	}
	m, _ = press(t, m, "enter")
	if m.Mode() != "form" || m.form.inputs[0].value() != "" || m.form.inputs[1].value() != "" {
		t.Fatalf("form %s %+v", m.Mode(), m.form)
	}
	m, _ = press(t, m, "tab")
	m = typeText(t, m, "/tmp/p.json")
	m, _ = press(t, m, "enter")
	if !strings.Contains(screen(m), "refused: the selection is required") {
		t.Fatalf("no refusal:\n%s", screen(m))
	}
	m, _ = press(t, m, "shift+tab")
	m = typeText(t, m, "  ")
	m, _ = press(t, m, "tab", "enter")
	if m.Mode() != "form" || !strings.Contains(screen(m), "refused: the selection names no recommendation") {
		t.Fatalf("blank identifiers accepted:\n%s", screen(m))
	}
	m, _ = press(t, m, "shift+tab", "ctrl+u")
	m = typeText(t, m, "review-subagent/claude-code tests-skill/codex-cli")
	m, _ = press(t, m, "tab", "enter")
	if m.Mode() != "review" || !strings.Contains(shownCommand(m), "ai-dev advise plan --select=review-subagent/claude-code --select=tests-skill/codex-cli --output=/tmp/p.json") {
		t.Fatalf("review:\n%s", screen(m))
	}
	if len(runner.calls) != 0 {
		t.Fatal("ran before confirmation")
	}
	m, _ = press(t, m, "tab", "enter")
	want := []string{"advise", "plan", "--select=review-subagent/claude-code", "--select=tests-skill/codex-cli", "--output=/tmp/p.json"}
	if len(runner.calls) != 1 || !slices.Equal(runner.calls[0], want) {
		t.Fatalf("calls %q", runner.calls)
	}
}

// Owner decision 3: the apply action asks for the plan path and the digest,
// neither filled in, even right after a plan action showed the digest.
func TestAdvisorApplyActionNeverFillsTheDigest(t *testing.T) {
	m, runner := newLoaded(t, defaultSource())
	m = toAdvisor(t, m)
	m, _ = press(t, m, "enter", "enter")
	m = typeText(t, m, "review-subagent/claude-code")
	m, _ = press(t, m, "tab")
	m = typeText(t, m, "/tmp/p.json")
	m, _ = press(t, m, "enter", "tab", "enter")
	m = drain(t, m, func() tea.Msg { return execDoneMsg{} })
	if m.AreaName() != "Advisor" || m.Mode() != "detail" {
		t.Fatalf("after the plan: %s %s", m.AreaName(), m.Mode())
	}
	m, _ = press(t, m, "j", "enter")
	if m.Mode() != "form" || m.form.action.ID != AdviseApply || m.form.inputs[0].value() != "" || m.form.inputs[1].value() != "" {
		t.Fatalf("apply form %s %+v", m.Mode(), m.form)
	}
	digest := "sha256:" + strings.Repeat("a", 64)
	m = typeText(t, m, "/tmp/p.json")
	m, _ = press(t, m, "tab")
	m = typeText(t, m, digest)
	m, _ = press(t, m, "enter")
	if !strings.Contains(shownCommand(m), "ai-dev advise apply --plan=/tmp/p.json --confirm-plan="+digest) {
		t.Fatalf("review:\n%s", screen(m))
	}
	m, _ = press(t, m, "tab", "enter")
	if len(runner.calls) != 2 || !slices.Equal(runner.calls[1], []string{"advise", "apply", "--plan=/tmp/p.json", "--confirm-plan=" + digest}) {
		t.Fatalf("calls %q", runner.calls)
	}
}

// The ask action lets the person choose a catalog agent and runs advise
// --ask through the hand-over after confirmation.
func TestAdvisorAskAction(t *testing.T) {
	m, runner := newLoaded(t, defaultSource())
	m = toAdvisor(t, m)
	m, _ = press(t, m, "enter", "j", "j", "enter")
	if m.Mode() != "form" || m.form.action.ID != AdviseAsk || !strings.Contains(screen(m), "claude-code, codex-cli, opencode") {
		t.Fatalf("ask form:\n%s", screen(m))
	}
	m = typeText(t, m, "nope")
	m, _ = press(t, m, "enter")
	if m.Mode() != "form" || !strings.Contains(screen(m), "refused: not a catalog agent") {
		t.Fatalf("unknown agent accepted:\n%s", screen(m))
	}
	m, _ = press(t, m, "ctrl+u")
	m = typeText(t, m, "opencode")
	m, _ = press(t, m, "enter")
	if m.Mode() != "review" || !strings.Contains(shownCommand(m), "ai-dev advise --ask=opencode") {
		t.Fatalf("review:\n%s", screen(m))
	}
	m, _ = press(t, m, "tab", "enter")
	if len(runner.calls) != 1 || !slices.Equal(runner.calls[0], []string{"advise", "--ask=opencode"}) || m.Mode() != "running" {
		t.Fatalf("calls %q mode %s", runner.calls, m.Mode())
	}
}
