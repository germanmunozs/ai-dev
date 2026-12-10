//go:build (darwin && !ios) || (linux && !android)

package gatestore

import (
	"errors"
	"os"
	"syscall"
)

// lockDir takes flock(2) on the directory; closing the directory releases
// it, so unlock has nothing to do.
func lockDir(file *os.File) (unlock func(), err error) {
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, err
	}
	return func() {}, nil
}

func classifyLock(err error) lockResult {
	if err == nil {
		return lockAcquired
	}
	if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
		return lockHeld
	}
	return lockAmbiguous
}
