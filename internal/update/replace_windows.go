package update

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// oldPrefix names the replaced binary, which Windows lets a running process
// rename but not delete; a later start removes it (CleanupOld).
const oldPrefix = ".ai-dev.old-"

// rename moves a file, retrying while another program (a virus scanner
// reading the new binary) briefly holds it; a variable so tests can make a
// step fail.
var rename = func(from, to string) error {
	return winfs.RenameRetry(func() error { return os.Rename(from, to) })
}

// replaceExecutable puts staged in target's place on Windows (Feature 020,
// research R-17, data-model "Executable Replacement (Windows)"): target,
// which may be running, is renamed to .ai-dev.old-<random>.exe, then staged
// to target; if that second rename fails, the old file is renamed back, so
// target is always a complete binary but between the two renames.
func replaceExecutable(staged, target string) error {
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	old := filepath.Join(filepath.Dir(target), oldPrefix+hex.EncodeToString(random[:])+".exe")
	// Another update between its two renames leaves no target for a
	// moment: wait for its new one rather than fail (two updates at once
	// leave one complete build, 019 spec Edge Cases).
	err := rename(target, old)
	for deadline := time.Now().Add(replaceWait); errors.Is(err, fs.ErrNotExist) && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
		err = rename(target, old)
	}
	if err != nil {
		return err
	}
	if err := rename(staged, target); err != nil {
		if restoreErr := rename(old, target); restoreErr != nil {
			return fmt.Errorf("%w; the previous build is at %s", restoreErr, old)
		}
		return err
	}
	_ = os.Remove(old) // succeeds only when no process runs it
	return nil
}

const replaceWait = 2 * time.Second

// CleanupOld removes, silently, the replaced binaries in dir that no
// process runs any more, and the staged files of an update killed over an
// hour ago. ai-dev calls it on start (Feature 020, research R-17). A
// replaced binary is removed only while dir holds a regular ai-dev.exe:
// after an update whose restore failed, the old file is the only build.
func CleanupOld(dir string) {
	defer removeOlder(dir, stagedPrefix+"*.exe")
	if info, err := os.Lstat(filepath.Join(dir, "ai-dev.exe")); err != nil || !info.Mode().IsRegular() {
		return
	}
	olds, _ := filepath.Glob(filepath.Join(dir, oldPrefix+"*.exe"))
	for _, old := range olds {
		_ = os.Remove(old)
	}
}
