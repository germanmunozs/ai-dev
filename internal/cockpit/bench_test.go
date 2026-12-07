package cockpit

import (
	"fmt"
	"testing"
	"time"
)

func fiftyFeatures(t testing.TB) Model {
	source := defaultSource()
	source.rows = nil
	for i := range 50 {
		source.rows = append(source.rows, featureRow(fmt.Sprintf("%03d-feature-with-a-longer-name", i+1), "tasked"))
	}
	m, _ := newLoaded(t, source)
	return m
}

// navigate is one navigation key: Update plus View, as Bubble Tea does.
func navigate(m Model, name string) Model {
	m, _ = update(m, key(name))
	_ = m.View()
	return m
}

// clickAt is one click: Update plus View, as Bubble Tea does.
func clickAt(m Model, x, y int) Model {
	m, _ = update(m, click(x, y))
	_ = m.View()
	return m
}

// TestNavigationIsFast proves 012's SC-001 and F018 SC-002: with 50
// features in the full layout at 160×50, Update plus View per navigation
// key and per click stays under 50 ms (R-07).
func TestNavigationIsFast(t *testing.T) {
	m := fiftyFeatures(t)
	keys := []string{"j", "j", "k", "down", "up", "enter", "esc", "tab", "shift+tab", "3", "]", "0", "j", "2"}
	plan := layout(m.width, m.height, m.focus, m.mode)
	var clicks [][2]int
	for _, p := range []panelID{featuresPanel, repositoryPanel, mainPanel, envAgentsPanel, logPanel} {
		r := plan.rects[p]
		clicks = append(clicks, [2]int{r.x + 3, r.y + 3})
	}
	const rounds = 20
	start := time.Now()
	for range rounds {
		for _, name := range keys {
			m = navigate(m, name)
		}
	}
	perKey := time.Since(start) / time.Duration(rounds*len(keys))
	start = time.Now()
	for range rounds {
		for _, c := range clicks {
			m = clickAt(m, c[0], c[1])
		}
	}
	perClick := time.Since(start) / time.Duration(rounds*len(clicks))
	t.Logf("Update plus View with 50 features at 160×50: %v per key, %v per click", perKey, perClick)
	if perKey >= 50*time.Millisecond || perClick >= 50*time.Millisecond {
		t.Fatalf("%v per key, %v per click, want under 50ms", perKey, perClick)
	}
}

func BenchmarkNavigation(b *testing.B) {
	m := fiftyFeatures(b)
	for i := 0; b.Loop(); i++ {
		m = navigate(m, []string{"j", "k"}[i%2])
	}
}

func BenchmarkClick(b *testing.B) {
	m := fiftyFeatures(b)
	r := layout(m.width, m.height, m.focus, m.mode).rects[featuresPanel]
	for i := 0; b.Loop(); i++ {
		m = clickAt(m, r.x+3, r.y+2+i%10)
	}
}
