package gitprocess

import (
	"os"
	"path/filepath"
	"testing"
)

// F020-FR-010, research R-09: PATHEXT decides the order; a batch file is
// never Git (F020-FR-008, review R2).
func TestLocateGitFollowsPATHEXT(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"git.cmd", "git.exe"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for pathext, want := range map[string]string{
		"":                    "git.exe", // the default, .COM;.EXE;.BAT;.CMD
		".EXE;.CMD":           "git.exe",
		".CMD;.EXE":           "git.exe",
		".BAT; .Cmd ;.EXE":    "git.exe",
		".COM;.EXE;.BAT;.CMD": "git.exe",
	} {
		t.Setenv("PATHEXT", pathext)
		path, _, err := LocateGit(dir)
		if err != nil || path != filepath.Join(dir, want) {
			t.Errorf("PATHEXT=%q: %q, %v; want %s", pathext, path, err, want)
		}
	}
	if err := os.Remove(filepath.Join(dir, "git.exe")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATHEXT", ".CMD;.EXE")
	if path, _, err := LocateGit(dir); err == nil {
		t.Errorf("git.cmd selected: %q", path)
	}
}
