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
