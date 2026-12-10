//go:build unix

package access

import (
	"os"
	"sync"
	"testing"
)

// DenyRead makes path unreadable until restore is called or the test ends.
func DenyRead(t testing.TB, path string) (restore func()) { return set(t, path, 0) }

// DenyWrite makes the directory path unwritable until restore is called or
// the test ends.
func DenyWrite(t testing.TB, path string) (restore func()) { return set(t, path, 0o555) }

func set(t testing.TB, path string, mode os.FileMode) func() {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	var once sync.Once
	restore := func() { once.Do(func() { _ = os.Chmod(path, info.Mode().Perm()) }) }
	t.Cleanup(restore)
	return restore
}
