//go:build (darwin && !ios) || (linux && !android)

package adviseapply

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

// mkfifo makes a FIFO, which Windows has no file-system form of.
var mkfifo = func(path string) { syscall.Mkfifo(path, 0o644) }

// F016-FR-024: created files are 0644 and directories 0755 before the
// umask, and nothing is staged.
func TestApplyModesAndNoStaging(t *testing.T) {
	old := syscall.Umask(0o022)
	defer syscall.Umask(old)
	dir := t.TempDir()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not available")
	}
	if out, err := exec.Command(git, "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	write(t, dir, "s.json", "{}\n")
	os.Chmod(filepath.Join(dir, "s.json"), 0o600)
	res := apply(t, dir, planOf(create("d/a.md", "a"), add("s.json", "{}\n", "{\n  \"x\": 1\n}\n")))
	if res.Outcome != "applied" {
		t.Fatalf("%+v", res)
	}
	for path, want := range map[string]fs.FileMode{"d": fs.ModeDir | 0o755, "d/a.md": 0o644, "s.json": 0o600} {
		if info, err := os.Lstat(filepath.Join(dir, path)); err != nil || info.Mode() != want {
			t.Errorf("%s: %v %v", path, info.Mode(), err)
		}
	}
	out, err := exec.Command(git, "-C", dir, "status", "--porcelain").Output()
	if err != nil || string(out) != "?? d/\n?? s.json\n" {
		t.Fatalf("status %q %v", out, err)
	}
}
