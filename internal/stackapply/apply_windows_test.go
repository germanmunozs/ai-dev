package stackapply

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/stack"
)

// T097: a target NTFS would not store as given is refused as an invalid
// target, before anything is created.
func TestCheckTargetRefusesWindowsNames(t *testing.T) {
	parent := physicalTempDir(t)
	for _, name := range []string{"con", "AUX", "nul.txt", "shop.", "shop ", "a:b"} {
		_, refusal := CheckTarget(filepath.Join(parent, name))
		if refusal == nil || refusal.Outcome != stack.OutcomeUsage || refusal.Reason != "invalid_target" {
			t.Errorf("%q: %+v", name, refusal)
		}
	}
	if entries, _ := os.ReadDir(parent); len(entries) != 0 {
		t.Errorf("created %v", entries)
	}
	if validProjectDir("con") || validProjectDir("lpt1") || !validProjectDir("shop") {
		t.Error("project directory name rule")
	}
}

// The rename onto the target: absent or an empty directory is replaced;
// a directory that is not empty, a file, or a junction is not_empty, and
// is left as it was.
func TestRenameOnto(t *testing.T) {
	parent := physicalTempDir(t)
	staged := func() string {
		dir, err := os.MkdirTemp(parent, ".ai-dev-new-*")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	absent := filepath.Join(parent, "absent")
	if err := renameOnto(staged(), absent); err != nil {
		t.Fatalf("absent: %v", err)
	}
	empty := filepath.Join(parent, "empty")
	os.Mkdir(empty, 0o755)
	if err := renameOnto(staged(), empty); err != nil {
		t.Fatalf("empty: %v", err)
	}
	if _, err := os.Stat(filepath.Join(empty, "go.mod")); err != nil {
		t.Fatalf("empty: %v", err)
	}

	full := filepath.Join(parent, "full")
	os.Mkdir(full, 0o755)
	os.WriteFile(filepath.Join(full, "README"), nil, 0o644)
	file := filepath.Join(parent, "file")
	os.WriteFile(file, []byte("keep"), 0o644)
	junction := filepath.Join(parent, "junction")
	outside := t.TempDir()
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", junction, outside).CombinedOutput(); err != nil {
		t.Fatalf("mklink /J: %v: %s", err, out)
	}
	for _, target := range []string{full, file, junction} {
		if err := renameOnto(staged(), target); !targetNotEmpty(err) {
			t.Errorf("%s: %v, want not empty", target, err)
		}
	}
	if data, _ := os.ReadFile(file); string(data) != "keep" {
		t.Error("the file changed")
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Error("written through the junction")
	}
}
