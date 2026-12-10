package fswatch

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// F020-FR-014, research R-15: entries created, written, renamed and deleted
// are reported with their paths.
func TestEntriesAreReported(t *testing.T) {
	root, feature, _, spec := project(t)
	w := newWatcher(t)
	if _, err := w.Sync([]string{root, feature}, nil); err != nil {
		t.Fatal(err)
	}
	created := filepath.Join(feature, "plan.md")
	if err := os.WriteFile(created, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, Changed, created)
	renamed := filepath.Join(feature, "tasks.md")
	if err := os.Rename(created, renamed); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, Changed, created, renamed)
	if err := os.Remove(spec); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, Changed, spec)
}

// Deleting an observed directory reports it gone.
func TestDeletedDirectoryIsGone(t *testing.T) {
	root, feature, _, _ := project(t)
	w := newWatcher(t)
	if _, err := w.Sync([]string{root, feature}, nil); err != nil {
		t.Fatal(err)
	}
	drain(w, 100*time.Millisecond)
	if err := os.RemoveAll(feature); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, Gone, feature)
}

// A burst either reports every creation or says some were lost.
func TestBurstIsReportedOrOverflows(t *testing.T) {
	root := t.TempDir()
	w := newWatcher(t)
	if _, err := w.Sync([]string{root}, nil); err != nil {
		t.Fatal(err)
	}
	const files = 10000
	go func() {
		for i := range files {
			_ = os.WriteFile(filepath.Join(root, fmt.Sprintf("f%05d", i)), nil, 0o644)
		}
	}()
	seen := map[string]bool{}
	deadline := time.After(60 * time.Second)
	for len(seen) < files {
		select {
		case c := <-w.Events():
			if c.Kind == Overflow {
				return
			}
			seen[c.Path] = true
		case <-deadline:
			t.Fatalf("%d of %d creations reported and no overflow", len(seen), files)
		}
	}
}

// A junction is a reparse point and is not observed.
func TestJunctionIsNotObserved(t *testing.T) {
	root, _, _, _ := project(t)
	outside := t.TempDir()
	link := filepath.Join(root, "specs", "002-link")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, outside).CombinedOutput(); err != nil {
		t.Fatalf("mklink /J: %v: %s", err, out)
	}
	w := newWatcher(t)
	added, err := w.Sync([]string{link}, nil)
	if err != nil || len(added) != 0 {
		t.Fatalf("Sync = %v, %v; want the junction skipped", added, err)
	}
}

// Close returns promptly and leaves no reader running.
func TestCloseLeavesNoReader(t *testing.T) {
	root, feature, _, _ := project(t)
	before := runtime.NumGoroutine()
	w, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Sync([]string{root, feature}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Sync([]string{root}, nil); err != nil { // forget one
		t.Fatal(err)
	}
	start := time.Now()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("Close took %v", elapsed)
	}
	if _, ok := <-w.Events(); ok {
		t.Error("events open after Close")
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("%d goroutines after Close, %d before", n, before)
	}
}

// The read primitives on this machine, step by step, with each error
// logged: a failure names the call and Windows' error.
func TestReadDirectoryChangesPrimitives(t *testing.T) {
	dir := t.TempDir()
	h, err := openDirectory(dir)
	if err != nil {
		t.Fatalf("openDirectory: %v", err)
	}
	d := &watchedHandle{handle: h, buf: make([]byte, rdcwBuffer)}
	defer windows.CloseHandle(h)
	if d.ov.HEvent, err = windows.CreateEvent(nil, 1, 0, nil); err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	defer windows.CloseHandle(d.ov.HEvent)
	if err := d.issue(); err != nil {
		t.Fatalf("ReadDirectoryChanges: %v (%d)", err, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var n uint32
	if err := windows.GetOverlappedResult(h, &d.ov, &n, true); err != nil {
		t.Fatalf("GetOverlappedResult: %v (%d)", err, err)
	}
	changes := parseNotifications(d.buf[:n], dir)
	if len(changes) == 0 || changes[0].Path != filepath.Join(dir, "x") {
		t.Fatalf("%d bytes: %+v", n, changes)
	}
}
