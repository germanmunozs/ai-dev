//go:build (darwin && !ios) || (linux && !android)

package configstore

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// .ai-dev gets mode 0755 even under a restrictive umask, because Feature 008
// requires that mode on an existing .ai-dev before it writes config.json.
func TestWriteCreatesDirectoryWithModeUnderUmask(t *testing.T) {
	old := syscall.Umask(0o077)
	defer syscall.Umask(old)
	dir := t.TempDir()
	if written, _ := New(dir).Write([]byte("x\n")); !written {
		t.Fatal("not written")
	}
	info, err := os.Stat(filepath.Join(dir, ".ai-dev"))
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("mode %v, %v", info.Mode(), err)
	}
}
