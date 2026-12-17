//go:build !windows

package gitmanager

import "testing"

// T098: outside Windows an absolute path starts with '/', as before.
func TestIsAbsolutePathPOSIX(t *testing.T) {
	for path, want := range map[string]bool{
		"/": true, "/home/u": true, "": false, "home/u": false, "C:/Users/u": false, `C:\Users\u`: false,
	} {
		if got := IsAbsolutePath([]byte(path)); got != want {
			t.Errorf("IsAbsolutePath(%q) = %v, want %v", path, got, want)
		}
	}
}
