package access

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDenyReadAndWrite(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	dir := t.TempDir()
	unreadable := filepath.Join(dir, "unreadable")
	unwritable := filepath.Join(dir, "unwritable")
	for _, d := range []string{unreadable, unwritable} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("deny", func(t *testing.T) {
		DenyRead(t, unreadable)
		DenyWrite(t, unwritable)
		if _, err := os.ReadDir(unreadable); err == nil {
			t.Error("unreadable directory was listed")
		}
		if err := os.WriteFile(filepath.Join(unwritable, "x"), nil, 0o644); err == nil {
			t.Error("a file was created in the unwritable directory")
		}
		if _, err := os.ReadDir(unwritable); err != nil {
			t.Errorf("unwritable directory not listable: %v", err)
		}
	})
	// The cleanup restored both.
	if _, err := os.ReadDir(unreadable); err != nil {
		t.Errorf("after the test: %v", err)
	}
	if err := os.WriteFile(filepath.Join(unwritable, "x"), nil, 0o644); err != nil {
		t.Errorf("after the test: %v", err)
	}
}
