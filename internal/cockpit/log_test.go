package cockpit

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// runReviewed confirms the run-agent review and delivers the command's end.
func runReviewed(t *testing.T, m Model, err error) Model {
	t.Helper()
	m = openRunAgentReview(t, m, "x y")
	m, _ = press(t, m, "tab", "enter")
	if m.Mode() != "running" {
		t.Fatalf("mode %s", m.Mode())
	}
	m, _ = update(m, execDoneMsg{err: err})
	return m
}

// TestLogRecordsTheCommandAndItsOutcome proves F018-FR-011, FR-012 and User
// Story 3 scenario 2: the time, the command exactly as the review showed it,
// and the command's own outcome.
func TestLogRecordsTheCommandAndItsOutcome(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{
		{nil, "exit 0"},
		{CommandExit{Code: 3}, "exit 3"},
		{CommandExit{Signaled: true}, "terminated by a signal"},
		{errors.New("no such file"), "could not be launched"},
	} {
		m, runner := newLoaded(t, defaultSource())
		review := openRunAgentReview(t, m, "x y")
		shown := strings.TrimSpace(shownCommand(review))
		m = runReviewed(t, m, c.err)
		if len(m.log) != 1 {
			t.Fatalf("%v: %d entries", c.err, len(m.log))
		}
		e := m.log[0]
		if e.Command.String() != Sanitize(runner.Preview(runner.calls[0])).String() || e.Command.String() != shown {
			t.Errorf("%v: command %q, review showed %q", c.err, e.Command, shown)
		}
		if e.Outcome.String() != c.want || !e.Ended.Equal(fixedNow) {
			t.Errorf("%v: outcome %q at %v", c.err, e.Outcome, e.Ended)
		}
		text := panelText(m, logPanel)
		if !strings.Contains(text, "15:04:05  "+shown) || !strings.Contains(text, "          "+c.want) {
			t.Errorf("%v: log panel:\n%s", c.err, text)
		}
	}
}

// TestLogIgnoresStrayReturns: an execDoneMsg outside running mode adds
// nothing.
func TestLogIgnoresStrayReturns(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m, _ = update(m, execDoneMsg{})
	if len(m.log) != 0 || !strings.Contains(panelText(m, logPanel), "No command has run in this session.") {
		t.Fatalf("log %v:\n%s", m.log, panelText(m, logPanel))
	}
}

// TestLogKeepsTheNewestAndScrollsToIt proves the 200-entry cap, the dropped
// count, the order and that the newest is visible.
func TestLogKeepsTheNewestAndScrollsToIt(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	for i := range 205 {
		m.running = Sanitize(fmt.Sprintf("ai-dev command %03d", i))
		m.appendLog("exit 0")
	}
	if len(m.log) != 200 || m.logDropped != 5 || m.log[0].Command.String() != "ai-dev command 005" {
		t.Fatalf("%d entries, %d dropped, first %q", len(m.log), m.logDropped, m.log[0].Command)
	}
	if first := m.panelContent(logPanel, 80, 1000).lines[0]; first != "(5 older entries dropped)" {
		t.Fatalf("first line %q", first)
	}
	text := panelText(m, logPanel)
	if !strings.Contains(text, "ai-dev command 204") || strings.Contains(text, "ai-dev command 005") {
		t.Fatalf("the newest is not shown at the bottom:\n%s", text)
	}
	m, _ = press(t, m, "6", "k", "k") // one entry is two lines
	if !strings.Contains(panelText(m, logPanel), "ai-dev command 203") || strings.Contains(panelText(m, logPanel), "ai-dev command 204") {
		t.Fatalf("k does not scroll back from the newest:\n%s", panelText(m, logPanel))
	}
}

// TestLogIsEmptyAtEachStart proves User Story 3 scenario 4 (F012-FR-017).
func TestLogIsEmptyAtEachStart(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m = runReviewed(t, m, nil)
	again, _ := newLoaded(t, defaultSource())
	if len(m.log) != 1 || len(again.log) != 0 {
		t.Fatalf("logs %d and %d", len(m.log), len(again.log))
	}
}
