//go:build unix

package access

import (
	"os"
	"testing"
)

// DenyRead makes path unreadable until the test ends.
func DenyRead(t testing.TB, path string) { set(t, path, 0) }

// DenyWrite makes the directory path unwritable until the test ends.
func DenyWrite(t testing.TB, path string) { set(t, path, 0o555) }

func set(t testing.TB, path string, mode os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, info.Mode().Perm()) })
}
