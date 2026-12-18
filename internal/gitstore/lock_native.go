//go:build (darwin && !ios) || (linux && !android) || windows

package gitstore

// The apply lock, shared by macOS, Linux and Windows; lock_posix.go and
// lock_windows.go hold the primitives.

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path"
	"sync"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// lockHolderSchema versions the diagnostic holder record.
const lockHolderSchema = "ai-dev.git-lock-holder/v1"

// lockKey is the path-free namespace of one physical directory.
func lockKey(device, inode string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte("ai-dev-lock-v1\x00"+device+"\x00"+inode)))
}

// AcquireApplyLock takes the persistent advisory lock of the physical
// project. The file is opened without following symlinks and must be a
// private, singly linked regular file owned by this user; the advisory
// lock must be free; and, while it is held, the lock name must still be
// that file and the project path must still be the identified device and
// inode. Any proof that fails is lock_conflict. An existing file is reused
// in place and never repaired or deleted. The diagnostic holder record is
// rebuilt from these current proofs and grants nothing.
func (s *Store) AcquireApplyLock(_ context.Context, project gitmanager.PhysicalProjectIdentity, owner gitmanager.ApplyID) (gitmanager.ApplyLock, error) {
	if err := project.Validate(); err != nil {
		return nil, err
	}
	if err := owner.Validate(); err != nil {
		return nil, err
	}
	conflict := func(detail string, err error) error {
		return fmt.Errorf("%w: %s: %v", gitmanager.ErrApplyLockHeld, detail, err)
	}
	key := lockKey(project.DeviceDecimal(), project.InodeDecimal())
	dir := path.Join("locks", "by-device-inode", key)
	for _, name := range []string{path.Join("locks", "by-device-inode"), dir} {
		if err := ensurePrivateDirectory(s.root, name); err != nil {
			return nil, conflict("lock directory", err)
		}
	}
	name := path.Join(dir, "apply.lock")
	file, err := s.openLockFile(dir, name)
	if err != nil {
		return nil, conflict("lock file", err)
	}
	unlock, active, err := lockExclusive(file)
	if err != nil {
		file.Close()
		if active {
			return nil, conflict("active holder", err)
		}
		return nil, conflict("advisory lock", err)
	}
	release := func(err error) (gitmanager.ApplyLock, error) {
		_ = unlock()
		file.Close()
		return nil, err
	}
	if err := s.sameLockFile(file, name); err != nil {
		return release(conflict("lock file changed while locking", err))
	}
	if err := proveProject(project, key); err != nil {
		return release(conflict("project identity", err))
	}
	holder, err := gitmanager.MarshalCanonical(map[string]any{
		"schema_version":          lockHolderSchema,
		"lock_key":                key,
		"apply_id":                string(owner),
		"device_decimal":          project.DeviceDecimal(),
		"inode_decimal":           project.InodeDecimal(),
		"project_identity_digest": string(project.Digest()),
	})
	if err == nil {
		err = s.records.put(dir, "holder.json", holder)
	}
	if err != nil {
		return release(conflict("diagnostic holder record", err))
	}
	return &applyLock{store: s, file: file, name: name, unlock: unlock}, nil
}

// sameLockFile proves the lock name still refers to the held descriptor.
func (s *Store) sameLockFile(file *os.File, name string) error {
	held, err := file.Stat()
	if err != nil {
		return err
	}
	named, err := s.root.Lstat(name)
	if err != nil {
		return err
	}
	if !os.SameFile(held, named) {
		return gitmanager.ErrOwnedResourceReplaced
	}
	return nil
}

// applyLock is one held apply lock.
type applyLock struct {
	mu       sync.Mutex
	store    *Store
	file     *os.File
	name     string
	unlock   func() error
	released bool
}

// Release unlocks and closes the held descriptor once. The persistent file
// stays. If the lock name no longer refers to the held file the descriptor
// is still unlocked, but ErrOwnedResourceReplaced reports that ownership of
// the namespace could not be verified.
func (l *applyLock) Release(context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.released {
		return errors.New("apply lock already released")
	}
	l.released = true
	ownership := l.store.sameLockFile(l.file, l.name)
	unlock := l.unlock()
	closeErr := l.file.Close()
	if ownership != nil {
		return fmt.Errorf("%w: apply lock: %v", gitmanager.ErrOwnedResourceReplaced, ownership)
	}
	if unlock != nil {
		return unlock
	}
	return closeErr
}
