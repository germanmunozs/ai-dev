//go:build (darwin && !ios) || (linux && !android) || windows

package gitstore

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

func lockFile(statePath string, project gitmanager.PhysicalProjectIdentity) string {
	sum := sha256.Sum256([]byte("ai-dev-lock-v1\x00" + project.DeviceDecimal() + "\x00" + project.InodeDecimal()))
	return filepath.Join(statePath, "locks", "by-device-inode", fmt.Sprintf("%x", sum), "apply.lock")
}

func mustAcquire(t *testing.T, store *Store, project gitmanager.PhysicalProjectIdentity, owner gitmanager.ApplyID) gitmanager.ApplyLock {
	t.Helper()
	lock, err := store.AcquireApplyLock(context.Background(), project, owner)
	if err != nil {
		t.Fatal(err)
	}
	return lock
}

func expectLockConflict(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, gitmanager.ErrApplyLockHeld) {
		t.Fatalf("got %v, want lock conflict", err)
	}
}
