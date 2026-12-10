package adviseapply

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/advise"
)

// mkfifo is nil: Windows has no FIFO in the file system.
var mkfifo func(string)

// T097: a target with a name NTFS would not store as given, or written
// through a spelling other than the one on disk, is unsafe_target and
// nothing is written.
func TestApplyRefusesWindowsNames(t *testing.T) {
	for name, target := range map[string]advise.Target{
		"device":         create("CON", "x"),
		"device parent":  create("aux/a.md", "x"),
		"stream":         create("spec.md:x", "x"),
		"trailing dot":   create("plan.", "x"),
		"trailing space": create("d /a.md", "x"),
		"case variant":   create(".Claude/agents/a.md", "x"),
		"case of file":   add(".claude/S.json", "{}\n", "{\n}\n"),
	} {
		dir := t.TempDir()
		write(t, dir, ".claude/agents/keep.md", "keep")
		write(t, dir, ".claude/s.json", "{}\n")
		before := treeHash(t, dir)
		res := apply(t, dir, planOf(create("0.md", "first"), target))
		if res.Outcome != "unsafe_target" || len(res.Written) != 0 || treeHash(t, dir) != before {
			t.Errorf("%s: %+v", name, res)
		}
	}
}

// A junction in the path is a reparse point: refused, and nothing is
// written through it.
func TestApplyRefusesAJunction(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(dir, "d"), outside).CombinedOutput(); err != nil {
		t.Fatalf("mklink /J: %v: %s", err, out)
	}
	res := apply(t, dir, planOf(create("d/a.md", "x")))
	if res.Outcome != "unsafe_target" || len(res.Written) != 0 {
		t.Fatalf("%+v", res)
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Errorf("written through the junction: %v", entries)
	}
}
