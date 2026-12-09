package gitprocess

import (
	"io/fs"
	"os"
	"strings"
)

// gitNames are "git" with each extension of PATHEXT, in its order, as
// Windows finds programs (F020-FR-010, research R-09), keeping only .exe
// and .com: Git is never run through a batch or script launcher, whose
// interpreter would parse ai-dev's arguments (F020-FR-008, review R2).
func gitNames() []string {
	exts := os.Getenv("PATHEXT")
	if exts == "" {
		exts = ".COM;.EXE;.BAT;.CMD"
	}
	var names []string
	for _, ext := range strings.Split(exts, ";") {
		if ext = strings.ToLower(strings.TrimSpace(ext)); ext == ".exe" || ext == ".com" {
			names = append(names, "git"+ext)
		}
	}
	return names
}

// executable: Windows has no execute bit; the extension decides.
func executable(fs.FileInfo) bool { return true }
