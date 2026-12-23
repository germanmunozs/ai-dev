package winfs

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// TEMPORARY (investigation of the TestConcurrentReplaceAndSharedRead
// flake): counts how often a reader finds a replaced file missing, by
// rename primitive, writer count and reader kind. Runs only with
// AI_DEV_MEASURE_REPLACE=1.
func TestMeasureReplaceGap(t *testing.T) {
	if os.Getenv("AI_DEV_MEASURE_REPLACE") != "1" {
		t.Skip("not-yet: T092 (a temporary measurement, removed before T092)")
	}
	renames := map[string]func(from, to string) error{
		"posix": Rename,
		"movefileex": func(from, to string) error {
			return windows.MoveFileEx(windows.StringToUTF16Ptr(from), windows.StringToUTF16Ptr(to), windows.MOVEFILE_REPLACE_EXISTING)
		},
	}
	readers := map[string]func(path string) error{
		"openshared": func(path string) error {
			f, err := OpenShared(path)
			if err == nil {
				f.Close()
			}
			return err
		},
		"lstat": func(path string) error { _, err := os.Lstat(path); return err },
	}
	for _, renameName := range []string{"posix", "movefileex"} {
		for _, writers := range []int{1, 8} {
			for _, readerName := range []string{"openshared", "lstat"} {
				dir := t.TempDir()
				target := filepath.Join(dir, "record.json")
				if err := os.WriteFile(target, bytes.Repeat([]byte("a"), 4096), 0o600); err != nil {
					t.Fatal(err)
				}
				var reads, missing, otherErr, renamesDone, renameErr atomic.Int64
				stop := time.Now().Add(3 * time.Second)
				var wg sync.WaitGroup
				var serial sync.Mutex
				for w := range writers {
					wg.Go(func() {
						for time.Now().Before(stop) {
							tmp := filepath.Join(dir, fmt.Sprintf(".tmp-%d", w))
							if err := os.WriteFile(tmp, bytes.Repeat([]byte("b"), 4096), 0o600); err != nil {
								renameErr.Add(1)
								continue
							}
							if writers == 1 {
								serial.Lock()
							}
							err := RenameRetry(func() error { return renames[renameName](tmp, target) })
							if writers == 1 {
								serial.Unlock()
							}
							if err != nil {
								renameErr.Add(1)
								os.Remove(tmp)
								continue
							}
							renamesDone.Add(1)
						}
					})
				}
				for range 8 {
					wg.Go(func() {
						for time.Now().Before(stop) {
							err := readers[readerName](target)
							reads.Add(1)
							switch {
							case errors.Is(err, os.ErrNotExist):
								missing.Add(1)
							case err != nil:
								otherErr.Add(1)
							}
						}
					})
				}
				wg.Wait()
				fmt.Printf("MEASURE rename=%s writers=%d reader=%s renames=%d rename_errors=%d reads=%d missing=%d other_errors=%d\n",
					renameName, writers, readerName, renamesDone.Load(), renameErr.Load(), reads.Load(), missing.Load(), otherErr.Load())
			}
		}
	}
}
