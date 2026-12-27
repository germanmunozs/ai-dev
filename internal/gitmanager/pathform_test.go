package gitmanager

import "testing"

// T098: a recorded path is absolute in either of Git's forms on every
// platform, so plans and fixtures validate the same everywhere.
func TestIsAbsolutePath(t *testing.T) {
	for path, want := range map[string]bool{
		"/":          true,
		"/home/u":    true,
		`/home/a\b`:  true,
		"C:/":        true,
		"C:/Users/u": true,
		"":           false,
		"home/u":     false,
		"c:/Users/u": false,
		`C:\Users\u`: false,
		"C:Users":    false,
		"C:":         false,
		"C:/a\x00b":  false,
	} {
		if got := IsAbsolutePath([]byte(path)); got != want {
			t.Errorf("IsAbsolutePath(%q) = %v, want %v", path, got, want)
		}
	}
}
