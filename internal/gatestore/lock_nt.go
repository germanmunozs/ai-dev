//go:build windows

package gatestore

import (
	"errors"
	"os"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// lockDir holds the directory exclusively until unlock (research R-05).
func lockDir(file *os.File) (unlock func(), err error) { return winfs.LockDirectory(file) }

func classifyLock(err error) lockResult {
	if err == nil {
		return lockAcquired
	}
	if errors.Is(err, winfs.ErrLockHeld) {
		return lockHeld
	}
	return lockAmbiguous
}
