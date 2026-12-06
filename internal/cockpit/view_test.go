package cockpit

import (
	"regexp"
	"strings"
	"testing"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func sized(t *testing.T, m Model, w, h int) Model {
	t.Helper()
	m, _ = update(m, tea.WindowSizeMsg{Width: w, Height: h})
	return m
}

func assertFits(t *testing.T, m Model) {
	t.Helper()
	rows := strings.Split(screen(m), "\n")
	if len(rows) != m.height {
		t.Fatalf("%d rows, want %d", len(rows), m.height)
	}
	for i, row := range rows {
		if w := ansi.StringWidth(row); w != m.width {
			t.Fatalf("row %d has width %d, want %d: %q", i, w, m.width, row)
		}
	}
}

// TestFullLayoutDrawsEveryPanel proves F018-FR-001, FR-002, FR-003 and
// SC-001: seven titled panels, one focused, and the bottom line.
func TestFullLayoutDrawsEveryPanel(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m.cfg.Version = "v9.9.9"
	m = sized(t, m, 120, 40)
	assertFits(t, m)
	view := screen(m)
	for _, title := range []string{" [0] Detail", " [1] Status", ">[2] Features", " [3] [Environment] Agents",
		" [4] Repository", " [5] Advisor", " [6] Command log"} {
		if !strings.Contains(view, title) {
			t.Errorf("no title %q", title)
		}
	}
	if n := strings.Count(view, ">["); n != 1 {
		t.Errorf("%d focused titles", n)
	}
	rows := strings.Split(view, "\n")
	last := rows[len(rows)-1]
	if !strings.HasPrefix(last, "Tab panel · 0-6 jump · ") || !strings.HasSuffix(last, "ai-dev v9.9.9") {
		t.Errorf("bottom line %q", last)
	}
	if !strings.Contains(view, " 1 of 3 ") {
		t.Errorf("no position in the Features border:\n%s", view)
	}
	m.subTab = 1
	m.setFocus(envAgentsPanel)
	if view := screen(m); !strings.Contains(view, ">[3] Environment [Agents]") {
		t.Errorf("sub-tab not marked:\n%s", view)
	}
}

// TestFocusIsMoreThanColour proves F018-FR-003: the focused border carries
// SGR emphasis and the title the plain ">" marker.
func TestFocusIsMoreThanColour(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	raw := m.View().Content
	if !strings.Contains(raw, focusStyle.Render(">[2] Features")) {
		t.Fatalf("focused title not emphasised:\n%q", raw)
	}
	if !strings.Contains(ansi.Strip(raw), ">[2] Features") {
		t.Fatal("no textual marker")
	}
}

// TestASCIIMode proves F018-FR-006: plain borders, ASCII replacements for
// the cockpit's own glyphs, the same marker.
func TestASCIIMode(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	m.cfg.ASCII = true
	for _, size := range [][2]int{{120, 40}, {90, 26}} {
		m = sized(t, m, size[0], size[1])
		view := screen(m)
		for _, r := range view {
			if r > unicode.MaxASCII {
				t.Fatalf("%d×%d: non-ASCII %q in:\n%s", size[0], size[1], r, view)
			}
		}
		if !strings.Contains(view, "+>[2] Features") && !strings.Contains(view, ">2") {
			t.Fatalf("%d×%d: no marker:\n%s", size[0], size[1], view)
		}
	}
	m = sized(t, m, 79, 30)
	if got := strings.TrimSpace(screen(m)); got != "Terminal too small: 79x30, need 80x24." {
		t.Fatalf("notice %q", got)
	}
}

// sgr matches Select Graphic Rendition, the only sequence the cockpit
// itself writes in its content.
var sgr = regexp.MustCompile(`\x1b\[[0-9;:]*m`)

// TestHostileStringsStayInert proves F018-FR-012, SC-006 and F012-FR-016:
// hostile strings in a feature name, an agent line and a repository line
// reach no sequence to the terminal and break no border.
func TestHostileStringsStayInert(t *testing.T) {
	source := defaultSource()
	hostile := []string{"\x1b[2J", "\x1b]52;c;aGk=\x07", "\x1b]8;;http://x\x1b\\link\x1b]8;;\x1b\\", "\u202ecod.exe", "a\rb\x00c"}
	for i, h := range hostile {
		row := featureRow(string(rune('a'+i))+h, "draft")
		row.Name = Sanitize(row.ID)
		source.rows = append(source.rows, row)
		source.agents = append(source.agents, Sanitize("agent "+h))
		source.repo = append(source.repo, Sanitize("repo "+h))
	}
	m, _ := newLoaded(t, source)
	for _, p := range []panelID{featuresPanel, envAgentsPanel, repositoryPanel} {
		if p == envAgentsPanel {
			m.subTab = 1
		}
		m.setFocus(p)
		m = sized(t, m, 120, 40)
		assertFits(t, m)
		raw := sgr.ReplaceAllString(m.View().Content, "")
		if strings.ContainsAny(raw, "\x1b\x07\x00\r\u202e") {
			t.Fatalf("panel %d: a raw control reached the terminal: %q", p, raw)
		}
	}
}

// TestWideCharactersKeepTheBorders: CJK and emoji at a panel's edge are cut
// at the display width; every row keeps the window's width.
func TestWideCharactersKeepTheBorders(t *testing.T) {
	source := defaultSource()
	source.rows = append(source.rows, featureRow("004-"+strings.Repeat("漢字", 30), "draft"), featureRow("005-"+strings.Repeat("🙂", 30), "draft"))
	source.repo = lines(strings.Repeat("漢", 200), strings.Repeat("🙂", 200))
	m, _ := newLoaded(t, source)
	for _, size := range [][2]int{{100, 30}, {121, 41}, {160, 50}} {
		assertFits(t, sized(t, m, size[0], size[1]))
	}
}

// TestSingleLayout proves F018-FR-004 and User Story 5 scenario 1: the
// panel-number line, one panel, the key line; 0 and 6 reach the detail
// panel and the log; the modes of the detail panel draw it.
func TestSingleLayout(t *testing.T) {
	m, _ := newLoaded(t, defaultSource())
	for _, size := range [][2]int{{80, 24}, {99, 29}, {100, 29}} {
		m = sized(t, m, size[0], size[1])
		assertFits(t, m)
		rows := strings.Split(screen(m), "\n")
		if !strings.HasPrefix(rows[0], "  0  1 >2  3  4  5  6   Features") || !strings.HasPrefix(rows[1], "┌>[2] Features") {
			t.Fatalf("%d×%d:\n%s", size[0], size[1], screen(m))
		}
		if strings.Contains(screen(m), "[1] Status") || !strings.HasPrefix(rows[len(rows)-1], "Tab panel") {
			t.Fatalf("%d×%d: more than one panel, or no key line:\n%s", size[0], size[1], screen(m))
		}
	}
	for _, c := range []struct {
		keys  []string
		row0  string
		title string
	}{
		{[]string{"0"}, " >0  1  2  3  4  5  6   Detail", "┌>[0] Detail"},
		{[]string{"6"}, "  0  1  2  3  4  5 >6   Command log", "┌>[6] Command log"},
		{[]string{"2", "enter"}, "  0  1 >2  3  4  5  6   Detail", "┌ [0] Detail"},
		{[]string{"2", "enter", "enter"}, "  0  1 >2  3  4  5  6   Form", "┌ [0] Form"},
		{[]string{"2", ":"}, "  0  1 >2  3  4  5  6   Palette", "┌ [0] Palette"},
		{[]string{"2", "?"}, "  0  1 >2  3  4  5  6   Help", "┌ [0] Help"},
	} {
		got, _ := press(t, m, c.keys...)
		rows := strings.Split(screen(got), "\n")
		if !strings.HasPrefix(rows[0], c.row0) || !strings.HasPrefix(rows[1], c.title) {
			t.Errorf("%v:\n%s\n%s", c.keys, rows[0], rows[1])
		}
	}
}

// TestResizeKeepsState proves F018-FR-005, User Story 5 scenarios 2 and 3,
// and SC-007: across the threshold and below the minimum, in every mode,
// nothing the person chose or typed is lost, and nothing is confirmed.
func TestResizeKeepsState(t *testing.T) {
	base, _ := newLoaded(t, defaultSource())
	starts := map[string][]string{
		"browse":  {"3", "]", "j"},
		"detail":  {"j", "enter", "j"},
		"filter":  {"/", "a", "l"},
		"form":    {"enter", "j", "enter", "m", "e", "tab", "s"},
		"review":  {"enter", "enter", "x", "enter", "tab"},
		"palette": {":", "o", "p"},
		"help":    {"4", "?"},
	}
	type snapshot struct {
		mode, area      string
		focus           panelID
		subTab          int
		cursors         [areaCount]int
		filters         [areaCount]string
		field, actionAt int
		values, args    string
		confirm         bool
		palette         string
	}
	take := func(m Model) snapshot {
		var values []string
		for _, in := range m.form.inputs {
			values = append(values, in.value())
		}
		return snapshot{m.Mode(), m.AreaName(), m.focus, m.subTab, m.cursor, m.filters, m.form.field, m.actionCursor,
			strings.Join(values, "|"), strings.Join(m.review.args, "|"), m.review.confirmFocused, m.paletteInput.value()}
	}
	for name, keys := range starts {
		m, runner := withRunner(base)
		m = sized(t, m, 120, 40)
		m, _ = press(t, m, keys...)
		want := take(m)
		for _, size := range [][2]int{{90, 26}, {70, 20}, {90, 26}, {160, 50}, {80, 24}, {120, 40}} {
			m = sized(t, m, size[0], size[1])
			if size[0] < 80 {
				m, _ = press(t, m, "enter")
				if !strings.HasPrefix(strings.TrimSpace(screen(m)), "Terminal too small") {
					t.Fatalf("%s at %d×%d: no notice", name, size[0], size[1])
				}
				continue
			}
			assertFits(t, m)
			if got := take(m); got != want {
				t.Fatalf("%s at %d×%d:\n%+v\nwant\n%+v", name, size[0], size[1], got, want)
			}
		}
		if len(runner.calls) != 0 {
			t.Fatalf("%s: a resize or the notice confirmed %q", name, runner.calls)
		}
	}
}
