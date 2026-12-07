package cockpit

import (
	"reflect"
	"testing"
)

// TestLayoutKinds proves F018-FR-001 and FR-004: the kind depends only on
// the window size, with 80×24 and 100×30 as the boundaries (R-03).
func TestLayoutKinds(t *testing.T) {
	cases := []struct {
		w, h int
		want layoutKind
	}{
		{79, 23, tooSmall}, {80, 23, tooSmall}, {79, 24, tooSmall},
		{80, 24, single}, {99, 29, single}, {99, 30, single}, {100, 29, single},
		{100, 30, full}, {120, 40, full}, {160, 50, full},
	}
	for _, c := range cases {
		if got := layout(c.w, c.h, featuresPanel, browseMode).kind; got != c.want {
			t.Errorf("%d×%d: kind %v, want %v", c.w, c.h, got, c.want)
		}
	}
}

// TestFullLayoutTilesTheScreen proves F018-FR-001: seven panels that do not
// overlap and, with the bottom line, cover every cell (R-03 geometry).
func TestFullLayoutTilesTheScreen(t *testing.T) {
	for _, size := range [][2]int{{100, 30}, {120, 40}, {160, 50}} {
		w, h := size[0], size[1]
		plan := layout(w, h, featuresPanel, browseMode)
		if len(plan.rects) != int(panelCount) || plan.bar != h-1 {
			t.Fatalf("%d×%d: %d rects, bar %d", w, h, len(plan.rects), plan.bar)
		}
		covered := make([][]int, h)
		for y := range covered {
			covered[y] = make([]int, w)
		}
		for p, r := range plan.rects {
			if r.w <= 0 || r.h <= 0 {
				t.Fatalf("%d×%d: panel %d empty: %+v", w, h, p, r)
			}
			for y := r.y; y < r.y+r.h; y++ {
				for x := r.x; x < r.x+r.w; x++ {
					covered[y][x]++
				}
			}
		}
		for y := range h - 1 {
			for x := range w {
				if covered[y][x] != 1 {
					t.Fatalf("%d×%d: cell %d,%d covered %d times", w, h, x, y, covered[y][x])
				}
			}
		}
		left := max(34, w/3)
		rs := plan.rects
		if rs[statusPanel].w != left || rs[statusPanel].h != 8 || rs[mainPanel].x != left {
			t.Fatalf("%d×%d: left column %+v, main %+v", w, h, rs[statusPanel], rs[mainPanel])
		}
		unit := (h - 1 - 8) / 5
		for _, p := range []panelID{envAgentsPanel, repositoryPanel, advisorPanel} {
			if rs[p].h != unit {
				t.Errorf("%d×%d: panel %d height %d, want %d", w, h, p, rs[p].h, unit)
			}
		}
		if rs[featuresPanel].h != h-1-8-3*unit {
			t.Errorf("%d×%d: features height %d", w, h, rs[featuresPanel].h)
		}
		if rs[logPanel].h != max(6, (h-1)/4) {
			t.Errorf("%d×%d: log height %d", w, h, rs[logPanel].h)
		}
	}
}

// TestSingleLayoutShowsOnePanel proves F018-FR-004: the focused panel, or
// the main panel in the modes that live there.
func TestSingleLayoutShowsOnePanel(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {99, 29}} {
		w, h := size[0], size[1]
		for _, c := range []struct {
			focus panelID
			md    mode
			want  panelID
		}{
			{featuresPanel, browseMode, featuresPanel},
			{logPanel, browseMode, logPanel},
			{repositoryPanel, filterMode, repositoryPanel},
			{featuresPanel, detailMode, mainPanel},
			{featuresPanel, formMode, mainPanel},
			{featuresPanel, reviewMode, mainPanel},
			{featuresPanel, paletteMode, mainPanel},
			{featuresPanel, helpMode, mainPanel},
		} {
			plan := layout(w, h, c.focus, c.md)
			want := map[panelID]rect{c.want: {x: 0, y: 1, w: w, h: h - 2}}
			if plan.kind != single || !reflect.DeepEqual(plan.rects, want) || plan.bar != h-1 {
				t.Errorf("%d×%d focus %d mode %s: %+v", w, h, c.focus, modeNames[c.md], plan)
			}
		}
	}
}

// TestLayoutIsPure: the same arguments give the same plan (SC-007).
func TestLayoutIsPure(t *testing.T) {
	a := layout(120, 40, advisorPanel, detailMode)
	_ = layout(90, 26, logPanel, browseMode)
	if b := layout(120, 40, advisorPanel, detailMode); !reflect.DeepEqual(a, b) {
		t.Fatalf("%+v != %+v", a, b)
	}
}
