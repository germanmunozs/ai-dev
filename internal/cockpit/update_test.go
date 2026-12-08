package cockpit

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// withUpdate opens the cockpit at w×h with Config.Update fed by values,
// then closed (nil: no channel).
func withUpdate(t *testing.T, w, h int, ascii bool, values ...string) Model {
	t.Helper()
	var ch chan string
	if values != nil {
		ch = make(chan string, len(values))
		for _, v := range values {
			ch <- v
		}
		close(ch)
	}
	cfg := Config{Context: context.Background(), Source: defaultSource(), Runner: &fakeRunner{},
		Now: func() time.Time { return fixedNow }, Version: "v0.6.0", ASCII: ascii}
	if ch != nil {
		cfg.Update = ch
	}
	m := New(cfg)
	m = drain(t, m, m.Init())
	m, _ = update(m, tea.WindowSizeMsg{Width: w, Height: h})
	return m
}

func bottom(m Model) string {
	lines := strings.Split(screen(m), "\n")
	return lines[len(lines)-1]
}

// TestUpdateNoticeInBottomLine proves F019-FR-017 and amendment A2.
func TestUpdateNoticeInBottomLine(t *testing.T) {
	m := withUpdate(t, 120, 40, false, "v0.7.0")
	line := bottom(m)
	if !strings.HasSuffix(strings.TrimRight(line, " "), "ai-dev v0.6.0 · update v0.7.0 available: ai-dev update") {
		t.Fatalf("120×40: %q", line)
	}
	for i, l := range strings.Split(m.View().Content, "\n") {
		if w := ansi.StringWidth(l); w != 120 {
			t.Fatalf("line %d width %d", i, w)
		}
	}

	narrow := bottom(withUpdate(t, 100, 30, false, "v0.7.0"))
	if !strings.Contains(narrow, "ai-dev v0.6.0 · update v0.7.0 available") || ansi.StringWidth(narrow) != 100 {
		t.Fatalf("100×30: %q", narrow)
	}
	full := bottom(withUpdate(t, 100, 30, false))
	keysNarrow := strings.TrimSpace(strings.SplitN(narrow, "ai-dev v0.6.0", 2)[0])
	keysFull := strings.TrimSpace(strings.SplitN(full, "ai-dev v0.6.0", 2)[0])
	if len(keysNarrow) >= len(keysFull) {
		t.Errorf("the key hints were not shortened first: %q vs %q", keysNarrow, keysFull)
	}

	if ascii := bottom(withUpdate(t, 120, 40, true, "v0.7.0")); !strings.Contains(ascii, "ai-dev v0.6.0 - update v0.7.0 available: ai-dev update") ||
		strings.ContainsRune(ascii, '·') {
		t.Fatalf("ASCII: %q", ascii)
	}

	for name, m := range map[string]Model{
		"no channel":       withUpdate(t, 120, 40, false),
		"closed, no value": withUpdate(t, 120, 40, false, []string{}...),
	} {
		if line := bottom(m); strings.Contains(line, "update") || !strings.HasSuffix(strings.TrimRight(line, " "), "ai-dev v0.6.0") {
			t.Errorf("%s: %q", name, line)
		}
	}
}

// TestUpdateNoticeSanitized: the cockpit draws the value as text even if a
// caller passed something else (F012-FR-016).
func TestUpdateNoticeSanitized(t *testing.T) {
	m := withUpdate(t, 120, 40, false, "v0.7.0\x1b]52;c;aGk=\x07")
	if strings.Contains(m.View().Content, "\x1b]52") {
		t.Fatal("an escape sequence reached the screen")
	}
}
