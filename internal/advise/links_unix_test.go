//go:build unix

package advise

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// Signal paths are never followed through a link, and special files give
// nothing (F016-FR-007).
func TestSignalsRefuseLinksAndSpecialFiles(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "go.mod"), []byte("module x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "go.mod"), filepath.Join(dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "package.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "Cargo.toml"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, ".specify")); err != nil {
		t.Fatal(err)
	}
	if got := Signals(os.DirFS(dir), nil); len(got) != 0 {
		t.Fatalf("signals %v", signalIDs(got))
	}
}

func TestInventoryRealFileSystem(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(dir, ".claude"), 0o755))
	must(syscall.Mkfifo(filepath.Join(dir, ".claude", "settings.json"), 0o644))
	must(os.WriteFile(filepath.Join(outside, "mcp.json"), []byte("{}"), 0o644))
	must(os.Symlink(filepath.Join(outside, "mcp.json"), filepath.Join(dir, ".mcp.json")))
	must(os.Symlink(outside, filepath.Join(dir, ".gemini")))
	items := Inventory(os.DirFS(dir))
	if e, ok := findItem(items, "claude-code", Hook, ".claude/settings.json"); !ok || reasonOf(e) != "not_regular" {
		t.Errorf("fifo %+v", e)
	}
	if e, ok := findItem(items, "claude-code", MCPServer, ".mcp.json"); !ok || reasonOf(e) != "symlink" {
		t.Errorf("link %+v", e)
	}
	if e, ok := findItem(items, "gemini-cli", Hook, ".gemini/settings.json"); ok && reasonOf(e) != "symlink" {
		t.Errorf("linked directory followed %+v", e)
	}
}
