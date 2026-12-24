//go:build windows

package gatestore

import (
	"errors"
	"os"
	"time"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// lockDir holds the directory exclusively until unlock (research R-05).
// A reader that found the record missing holds the lock, shared, for an
// instant (winfs.WaitDirectoryUnlocked), so a held lock is retried for
// lockReaderWait before it counts as another writer's.
func lockDir(file *os.File) (unlock func(), err error) {
	deadline := time.Now().Add(lockReaderWait)
	for {
		unlock, err := winfs.LockDirectory(file)
		if !errors.Is(err, winfs.ErrLockHeld) || time.Now().After(deadline) {
			return unlock, err
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// lockReaderWait is longer than a reader's instant hold and shorter than
// any writer's: a commit reads, writes, flushes and renames.
const lockReaderWait = 50 * time.Millisecond

func classifyLock(err error) lockResult {
	if err == nil {
		return lockAcquired
	}
	if errors.Is(err, winfs.ErrLockHeld) {
		return lockHeld
	}
	return lockAmbiguous
}
