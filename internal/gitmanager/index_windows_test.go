package gitmanager

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// 008 T082 on NTFS: the index.lock protocol owns the lock by its file ID,
// never installs or removes a replaced lock, and installs through the
// retained handle; a lock or index another program holds without delete
// sharing makes the installation fail, leaving the index unchanged.
func TestIndexLockProtocolWindows(t *testing.T) {
	gitDir := physicalTempDir(t)
	lockPath, indexPath := gitDir+"/index.lock", gitDir+"/index"
	read := func(path string) string {
		data, _ := os.ReadFile(filepath.FromSlash(path))
		return string(data)
	}
	absent := func(path string) bool {
		_, err := os.Lstat(filepath.FromSlash(path))
		return os.IsNotExist(err)
	}

	// Step 1: a pre-existing lock is a conflict and stays.
	writeTestFile(t, filepath.FromSlash(lockPath), []byte("foreign"))
	if _, err := acquireIndexLock(osFiles, gitDir); err == nil {
		t.Fatal("a pre-existing lock was acquired")
	}
	if read(lockPath) != "foreign" {
		t.Fatal("a pre-existing lock was touched")
	}
	os.Remove(filepath.FromSlash(lockPath))

	// Steps 2–4 and 13: an abandoned owned lock is removed.
	lock, err := acquireIndexLock(osFiles, gitDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.release(context.Background()); err != nil || !absent(lockPath) {
		t.Fatalf("release of an owned lock: %v", err)
	}

	// A lock replaced after creation is not installed and not removed.
	lock, err = acquireIndexLock(osFiles, gitDir)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.FromSlash(lockPath+".other"), []byte("replacement"))
	if err := osFiles.rename(lockPath+".other", lockPath); err != nil {
		t.Fatal(err)
	}
	if err := lock.install(gitDir, []byte("prepared")); !errors.Is(err, ErrOwnedResourceReplaced) || !absent(indexPath) {
		t.Fatalf("install over a replaced lock: %v", err)
	}
	if err := lock.release(context.Background()); !errors.Is(err, ErrOwnedResourceReplaced) || read(lockPath) != "replacement" {
		t.Fatalf("release of a replaced lock: %v", err)
	}
	os.Remove(filepath.FromSlash(lockPath))

	// Steps 7–11: the bytes go through the retained handle and the owned
	// lock is renamed to index; release afterwards does nothing.
	lock, err = acquireIndexLock(osFiles, gitDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.install(gitDir, []byte("prepared")); err != nil || read(indexPath) != "prepared" {
		t.Fatalf("install: %v, index %q", err, read(indexPath))
	}
	if err := lock.release(context.Background()); err != nil || absent(indexPath) {
		t.Fatalf("release after installation: %v", err)
	}

	// The index held without delete sharing: the installation fails after
	// the bounded wait, the index is unchanged and the owned lock is
	// released once the holder is gone.
	lock, err = acquireIndexLock(osFiles, gitDir)
	if err != nil {
		t.Fatal(err)
	}
	held := holdWithoutDeleteSharing(t, indexPath)
	err = lock.install(gitDir, []byte("second"))
	windows.CloseHandle(held)
	if err == nil || errors.Is(err, ErrOwnedResourceReplaced) || read(indexPath) != "prepared" || installOutcome(lock, err) != OperationFailed {
		t.Fatalf("install over a held index: %v, index %q", err, read(indexPath))
	}
	if err := lock.release(context.Background()); err != nil || !absent(lockPath) {
		t.Fatalf("release after a held index: %v", err)
	}

	// The lock held without delete sharing: the same.
	lock, err = acquireIndexLock(osFiles, gitDir)
	if err != nil {
		t.Fatal(err)
	}
	held = holdWithoutDeleteSharing(t, lockPath)
	err = lock.install(gitDir, []byte("third"))
	if err == nil || read(indexPath) != "prepared" {
		windows.CloseHandle(held)
		t.Fatalf("install of a held lock: %v, index %q", err, read(indexPath))
	}
	if err := lock.release(context.Background()); err == nil {
		t.Error("a held lock was removed")
	}
	windows.CloseHandle(held)
	if !absent(lockPath) {
		// The failed removal left it; nothing else may have touched it.
		if err := os.Remove(filepath.FromSlash(lockPath)); err != nil {
			t.Fatal(err)
		}
	}
}

// T082/AC-017 on NTFS: the prepared index's release removes only what
// this attempt created.
func TestPreparedIndexStorageWindows(t *testing.T) {
	root := physicalTempDir(t)
	if err := os.Mkdir(filepath.FromSlash(root+"/prepared"), 0o700); err != nil {
		t.Fatal(err)
	}
	prepared, err := newPreparedIndex(osFiles, []byte(root), newFakeRandomSource(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.FromSlash(prepared.path), []byte("index"))
	if _, err := prepared.read(); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.FromSlash(prepared.path+".tmp"), []byte("replacement"))
	if err := osFiles.rename(prepared.path+".tmp", prepared.path); err != nil {
		t.Fatal(err)
	}
	if err := prepared.release(context.Background()); !errors.Is(err, ErrOwnedResourceReplaced) {
		t.Fatalf("release of a replaced prepared index: %v", err)
	}
	if data, _ := os.ReadFile(filepath.FromSlash(prepared.path)); string(data) != "replacement" {
		t.Fatal("a replaced prepared index was removed")
	}
	os.Remove(filepath.FromSlash(prepared.path))
	other, err := newPreparedIndex(osFiles, []byte(root), newFakeRandomSource(append([]byte{1}, make([]byte, 15)...)))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.FromSlash(other.path), []byte("index"))
	if _, err := other.read(); err != nil {
		t.Fatal(err)
	}
	if err := other.release(context.Background()); err != nil {
		t.Fatalf("release of an owned prepared index: %v", err)
	}
	if _, err := os.Lstat(filepath.FromSlash(other.dir)); !os.IsNotExist(err) {
		t.Fatal("the prepared directory remains")
	}
}
