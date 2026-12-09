package winfs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// F020-FR-007, research R-05.
func TestLockDirectory(t *testing.T) {
	dir := t.TempDir()
	open := func() *os.File {
		f, err := os.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	unlock, err := LockDirectory(open())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LockDirectory(open()); !errors.Is(err, ErrLockHeld) {
		t.Fatalf("second lock: %v, want ErrLockHeld", err)
	}
	// Work inside the directory is not affected, nor is reading it.
	tmp, target := filepath.Join(dir, "tmp"), filepath.Join(dir, "record.json")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tmp, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := root.Rename("tmp", "record.json"); err != nil {
		t.Fatalf("rename inside a locked directory: %v", err)
	}
	if _, err := os.ReadDir(dir); err != nil {
		t.Fatalf("list a locked directory: %v", err)
	}
	// Moving the locked directory itself is refused.
	if err := os.Rename(dir, dir+"-moved"); err == nil {
		os.Rename(dir+"-moved", dir)
		t.Error("a locked directory was moved")
	}
	unlock()
	unlock2, err := LockDirectory(open())
	if err != nil {
		t.Fatalf("lock after unlock: %v", err)
	}
	unlock2()
}
