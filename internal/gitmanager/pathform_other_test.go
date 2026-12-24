//go:build !windows

package gitmanager

import "testing"

// T098: outside Windows Git runs only with paths that start with '/', as
// before.
func TestIsHostAbsolutePathPOSIX(t *testing.T) {
	for path, want := range map[string]bool{
		"/": true, "/home/u": true, "": false, "home/u": false, "C:/Users/u": false, `C:\Users\u`: false,
	} {
		if got := IsHostAbsolutePath([]byte(path)); got != want {
			t.Errorf("IsHostAbsolutePath(%q) = %v, want %v", path, got, want)
		}
	}
}
