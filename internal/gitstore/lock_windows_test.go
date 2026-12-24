package gitstore

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// The apply lock on Windows: LockFileEx on the persistent lock file under
// the state root, keyed by the project's volume serial and file ID, so it
// excludes another holder (another handle, as another process holds one)
// and follows the project through a rename. A lock file with a second hard
// link is refused.
func TestApplyLockWindows(t *testing.T) {
	ctx := context.Background()
	store, statePath := openTestStore(t)
	other, err := Open(gitmanager.NewObservedPath([]byte(statePath)))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	base := privateTempDir(t)
	projectDir := base + "/project"
	if err := os.Mkdir(filepath.FromSlash(projectDir), 0o700); err != nil {
		t.Fatal(err)
	}
	project := testProject(t, projectDir)
	lock := mustAcquire(t, store, project, testApplyID)
	if _, err := os.Lstat(lockFile(statePath, project)); err != nil {
		t.Fatalf("the lock is not keyed by volume serial and file ID: %v", err)
	}
	_, err = other.AcquireApplyLock(ctx, project, testOtherApplyID)
	expectLockConflict(t, err)

	renamed := base + "/renamed"
	if err := os.Rename(filepath.FromSlash(projectDir), filepath.FromSlash(renamed)); err != nil {
		t.Fatal(err)
	}
	moved := testProject(t, renamed)
	if moved.DeviceDecimal() != project.DeviceDecimal() || moved.InodeDecimal() != project.InodeDecimal() {
		t.Fatalf("identity changed by a rename: %s:%s", moved.DeviceDecimal(), moved.InodeDecimal())
	}
	_, err = other.AcquireApplyLock(ctx, moved, testOtherApplyID)
	expectLockConflict(t, err)
	// The old path no longer names the identified directory.
	if err := lock.Release(ctx); err != nil {
		t.Fatal(err)
	}
	_, err = other.AcquireApplyLock(ctx, project, testOtherApplyID)
	expectLockConflict(t, err)

	again := mustAcquire(t, other, moved, testOtherApplyID)
	if err := again.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(lockFile(statePath, moved), lockFile(statePath, moved)+".second"); err != nil {
		t.Fatal(err)
	}
	_, err = store.AcquireApplyLock(ctx, moved, testApplyID)
	expectLockConflict(t, err)
}
