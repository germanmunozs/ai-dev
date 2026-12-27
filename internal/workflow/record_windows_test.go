package workflow

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// T117 follow-up: while a writer replaces the record holding the feature
// directory's lock, as the gate store does, ResolveRecord never takes the
// replaced record for an absent one, though NTFS can hide the name for an
// instant; ResolveRecordLocked, for the lock's holder, does not wait.
func TestResolveRecordWaitsForTheGateWriterWindows(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	base := t.TempDir()
	dir := filepath.Join(base, "specs", testFeature)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(dir, RecordFileName)
	versions := [][]byte{
		[]byte(`{"state":"specified"}` + "\n"), []byte(`{"state":"planned"}` + "\n"),
	}
	if err := os.WriteFile(record, versions[0], 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	rootFS := root.FS()

	stop := time.Now().Add(5 * time.Second)
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	wg.Go(func() {
		d, err := winfs.OpenShared(dir)
		if err != nil {
			errs <- err
			return
		}
		defer d.Close()
		for i := 0; time.Now().Before(stop); i++ {
			unlock, err := winfs.LockDirectory(d)
			if errors.Is(err, winfs.ErrLockHeld) {
				continue
			}
			if err != nil {
				errs <- err
				return
			}
			tmp := filepath.Join(dir, ".tmp-record")
			err = os.WriteFile(tmp, versions[i%2], 0o644)
			if err == nil {
				err = winfs.RenameRetry(func() error { return winfs.Rename(tmp, record) })
			}
			unlock()
			if err != nil {
				errs <- err
				return
			}
		}
	})
	for range 8 {
		wg.Go(func() {
			for time.Now().Before(stop) {
				state, invalid := ResolveRecord(rootFS, testFeature)
				if invalid || (state != Specified && state != Planned) {
					errs <- errors.New("a reader resolved " + string(state) + " while the record was replaced")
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

	// The holder of the lock resolves an absent record at once.
	if err := os.Remove(record); err != nil {
		t.Fatal(err)
	}
	d, err := winfs.OpenShared(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	unlock, err := winfs.LockDirectory(d)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	begin := time.Now()
	if state, invalid := ResolveRecordLocked(rootFS, testFeature); invalid || state != Draft {
		t.Fatalf("locked: %v %v", state, invalid)
	}
	if took := time.Since(begin); took > recordWriterWait/2 {
		t.Fatalf("ResolveRecordLocked waited %v for its own lock", took)
	}
}
