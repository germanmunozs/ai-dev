package winfs

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// holdWithoutDeleteSharing opens path as os.Open does (no delete
// sharing), which makes a rename over it fail until it is closed.
func holdWithoutDeleteSharing(t *testing.T, path string) windows.Handle {
	t.Helper()
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(path), windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func replaceWith(dir, target string, content []byte) func() error {
	return func() error {
		tmp, err := os.CreateTemp(dir, ".tmp-*")
		if err != nil {
			return err
		}
		if _, err := tmp.Write(content); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Close(); err != nil {
			return err
		}
		err = RenameRetry(func() error { return Rename(tmp.Name(), target) })
		if err != nil {
			os.Remove(tmp.Name())
		}
		return err
	}
}

// F020-FR-006, research R-04. A replace with POSIX semantics can leave the
// name absent for tens of milliseconds on NTFS (T117 follow-up), so the
// writers replace holding the directory's lock, as the gate and Git stores
// do, and a reader that finds the record missing waits for that lock and
// looks again (WaitDirectoryUnlocked): every read then finds a whole
// version.
func TestConcurrentReplaceAndSharedRead(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir := t.TempDir()
	target := filepath.Join(dir, "record.json")
	versions := [][]byte{bytes.Repeat([]byte("a"), 4096), bytes.Repeat([]byte("b"), 4096)}
	if err := os.WriteFile(target, versions[0], 0o600); err != nil {
		t.Fatal(err)
	}
	lockedReplace := func(content []byte) error {
		d, err := OpenShared(dir)
		if err != nil {
			return err
		}
		defer d.Close()
		for {
			unlock, err := LockDirectory(d)
			if errors.Is(err, ErrLockHeld) {
				time.Sleep(time.Millisecond)
				continue
			}
			if err != nil {
				return err
			}
			defer unlock()
			return replaceWith(dir, target, content)()
		}
	}
	read := func() ([]byte, error) {
		f, err := OpenShared(target)
		if errors.Is(err, os.ErrNotExist) {
			d, derr := OpenShared(dir)
			if derr != nil {
				return nil, derr
			}
			locked, werr := WaitDirectoryUnlocked(d, 2*time.Second)
			d.Close()
			if werr != nil || !locked {
				return nil, fmt.Errorf("%v (wait: locked %v, %v)", err, locked, werr)
			}
			f, err = OpenShared(target)
		}
		if err != nil {
			return nil, err
		}
		defer f.Close()
		var buf bytes.Buffer
		_, err = buf.ReadFrom(f)
		return buf.Bytes(), err
	}
	stop := time.Now().Add(5 * time.Second)
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for i := range 8 {
		wg.Go(func() {
			for time.Now().Before(stop) {
				if err := lockedReplace(versions[i%2]); err != nil {
					errs <- err
					return
				}
			}
		})
		wg.Go(func() {
			for time.Now().Before(stop) {
				data, err := read()
				if err != nil {
					errs <- err
					return
				}
				if !bytes.Equal(data, versions[0]) && !bytes.Equal(data, versions[1]) {
					errs <- errors.New("a reader saw a partial version")
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestRenameRetryWaitsForAShortHolder(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "record.json")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := holdWithoutDeleteSharing(t, target)
	go func() {
		time.Sleep(500 * time.Millisecond)
		windows.CloseHandle(h)
	}()
	if err := replaceWith(dir, target, []byte("new"))(); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(target); string(got) != "new" {
		t.Errorf("content %q", got)
	}
}

func TestRenameRetryGivesUp(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "record.json")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := holdWithoutDeleteSharing(t, target)
	defer windows.CloseHandle(h)
	start := time.Now()
	err := replaceWith(dir, target, []byte("new"))()
	elapsed := time.Since(start)
	if err == nil || elapsed < 1500*time.Millisecond || elapsed > 3*time.Second {
		t.Fatalf("RenameRetry = %v after %v; want a failure after about 2 s", err, elapsed)
	}
	windows.CloseHandle(h)
	if got, _ := os.ReadFile(target); string(got) != "old" {
		t.Errorf("content %q, want the previous content", got)
	}
}

// Rename replaces a file other readers hold open with delete sharing, and
// they keep reading what they opened.
func TestRenameReplacesAnOpenFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "record.json")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenShared(target)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	next := filepath.Join(dir, "next")
	if err := os.WriteFile(next, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Rename(next, target); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(target); string(got) != "new" {
		t.Errorf("target holds %q", got)
	}
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(reader); err != nil || buf.String() != "old" {
		t.Errorf("the open reader read %q, %v", buf.String(), err)
	}
	if _, err := os.Stat(next); !os.IsNotExist(err) {
		t.Errorf("the source still exists: %v", err)
	}
}

func TestRenameRetryDoesNotRetryOtherErrors(t *testing.T) {
	calls := 0
	err := RenameRetry(func() error { calls++; return windows.ERROR_FILE_NOT_FOUND })
	if calls != 1 || !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		t.Errorf("calls=%d err=%v", calls, err)
	}
}

func TestOpenSharedRefusesReparsePoint(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	if f, err := OpenShared(link); reasonOf(err) != "reparse_point" {
		if f != nil {
			f.Close()
		}
		t.Errorf("OpenShared(symlink) = %v, want reparse_point", err)
	}
}
