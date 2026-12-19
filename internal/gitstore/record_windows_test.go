package gitstore

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// ensurePrivateDirectory on Windows: a fresh directory inherits the state
// root's owner-only DACL; an existing one must be a real directory, not a
// reparse point, owned by this user.
func TestEnsurePrivateDirectoryWindows(t *testing.T) {
	base := privateTempDir(t)
	root, err := os.OpenRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := ensurePrivateDirectory(root, "fresh"); err != nil {
		t.Fatal(err)
	}
	if err := ensurePrivateDirectory(root, "fresh"); err != nil {
		t.Fatalf("existing private directory refused: %v", err)
	}
	if err := os.Symlink(filepath.FromSlash(base+"/fresh"), filepath.FromSlash(base+"/linked")); err != nil {
		t.Fatalf("symlink (the Windows CI runners run elevated): %v", err)
	}
	makeJunction(t, base+"/junction", base+"/fresh")
	if err := os.WriteFile(filepath.FromSlash(base+"/file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.FromSlash(base+"/foreign"), 0o700); err != nil {
		t.Fatal(err)
	}
	setOwner(t, base+"/foreign", windows.WinLocalServiceSid)
	for _, name := range []string{"linked", "junction", "file", "foreign"} {
		if err := ensurePrivateDirectory(root, name); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
