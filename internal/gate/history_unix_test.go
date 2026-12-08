//go:build unix

package gate

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/workflow"
)

func TestReadHistoryRefusesNonRegularRecords(t *testing.T) {
	dir := t.TempDir()
	mk := func(feature string) string {
		path := filepath.Join(dir, "specs", feature)
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
		return filepath.Join(path, workflow.RecordFileName)
	}
	target := filepath.Join(dir, "target.json")
	if err := os.WriteFile(target, []byte(`{"human_gates":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, mk("link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(mk("directory"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(mk("fifo"), 0o644); err != nil {
		t.Fatal(err)
	}
	root := os.DirFS(dir)
	for _, feature := range []string{"link", "directory", "fifo"} {
		if entries, ok := ReadHistory(root, feature); ok {
			t.Errorf("ReadHistory accepted a %s record: %v", feature, entries)
		}
	}
}
