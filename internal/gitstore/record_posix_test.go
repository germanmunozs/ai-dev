//go:build (darwin && !ios) || (linux && !android)

package gitstore

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestEnsurePrivateDirectory(t *testing.T) {
	base := privateTempDir(t)
	root, err := os.OpenRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	previous := syscall.Umask(0o022)
	defer syscall.Umask(previous)
	if err := ensurePrivateDirectory(root, "fresh"); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Lstat(filepath.Join(base, "fresh")); info.Mode().Perm() != 0o700 {
		t.Fatalf("created with %v", info.Mode())
	}
	if err := ensurePrivateDirectory(root, "fresh"); err != nil {
		t.Fatalf("existing private directory refused: %v", err)
	}
	if err := os.Mkdir(filepath.Join(base, "shared"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ensurePrivateDirectory(root, "shared"); err == nil {
		t.Fatal("shared directory accepted")
	}
	if err := os.Symlink(filepath.Join(base, "fresh"), filepath.Join(base, "linked")); err != nil {
		t.Fatal(err)
	}
	if err := ensurePrivateDirectory(root, "linked"); err == nil {
		t.Fatal("symlinked directory accepted")
	}
	if err := os.WriteFile(filepath.Join(base, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ensurePrivateDirectory(root, "file"); err == nil {
		t.Fatal("regular file accepted as a directory")
	}
	if !strings.HasPrefix(temporaryPrefix, ".") {
		t.Fatal("temporaries must be hidden names")
	}
}
