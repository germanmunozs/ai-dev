package winfs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// F020-FR-007, research R-05.
func TestLockDirectory(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir := filepath.Join(t.TempDir(), "f")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Opened as os.Root opens directories, sharing delete; os.Open does not,
	// and Windows renames no directory held open without it.
	open := func(path string) *os.File {
		f, err := OpenShared(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	unlock, err := LockDirectory(open(dir))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LockDirectory(open(dir)); !errors.Is(err, ErrLockHeld) {
		t.Fatalf("second lock: %v, want ErrLockHeld", err)
	}
	// A console standing in the directory, which opens it without delete
	// sharing, neither blocks the lock nor is blocked by it; the directory
	// can still be renamed, and the lock follows it.
	if err := os.Rename(dir, dir+"-moved"); err != nil {
		t.Fatalf("rename a locked directory: %v", err)
	}
	if _, err := LockDirectory(open(dir + "-moved")); !errors.Is(err, ErrLockHeld) {
		t.Fatalf("the lock did not follow the directory: %v", err)
	}
	unlock()
	unlock2, err := LockDirectory(open(dir + "-moved"))
	if err != nil {
		t.Fatalf("lock after unlock: %v", err)
	}
	unlock2()
	locks := filepath.Join(os.Getenv("LOCALAPPDATA"), "ai-dev", "state", "locks")
	if err := ValidateOwnerOnly(locks); err != nil {
		t.Errorf("lock directory: %v", err)
	}
}

// T117 follow-up: a reader waits out another holder of the directory, never
// creates the lock file, and its own instant hold leaves the lock free.
func TestWaitDirectoryUnlocked(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir := filepath.Join(t.TempDir(), "f")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	d, err := OpenShared(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	name, err := lockFileName(d)
	if err != nil {
		t.Fatal(err)
	}
	if locked, err := WaitDirectoryUnlocked(d, time.Second); locked || err != nil {
		t.Fatalf("never locked: locked %v, %v", locked, err)
	}
	if _, err := os.Lstat(name); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the wait created the lock file: %v", err)
	}

	unlock, err := LockDirectory(d)
	if err != nil {
		t.Fatal(err)
	}
	released := make(chan time.Time, 1)
	go func() {
		time.Sleep(200 * time.Millisecond)
		released <- time.Now()
		unlock()
	}()
	locked, err := WaitDirectoryUnlocked(d, 5*time.Second)
	done := time.Now()
	if !locked || err != nil {
		t.Fatalf("held: locked %v, %v", locked, err)
	}
	if at := <-released; done.Before(at) {
		t.Fatal("the wait returned before the holder released")
	}
	if unlock, err := LockDirectory(d); err != nil {
		t.Fatalf("the wait kept the lock: %v", err)
	} else {
		if locked, err := WaitDirectoryUnlocked(d, 50*time.Millisecond); !locked || !errors.Is(err, ErrLockHeld) {
			t.Fatalf("a holder past the wait: locked %v, %v", locked, err)
		}
		unlock()
	}
	if locked, err := WaitDirectoryUnlocked(d, time.Second); !locked || err != nil {
		t.Fatalf("free lock file: locked %v, %v", locked, err)
	}
}
