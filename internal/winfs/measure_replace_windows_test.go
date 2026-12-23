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
)

// TEMPORARY (investigation of the TestConcurrentReplaceAndSharedRead
// flake): the test's own pattern (replaceWith, OpenShared and a full
// read) run longer, with one serialized writer, as production replaces,
// or eight concurrent ones, as the test does; each miss is logged with its
// time. Runs only with AI_DEV_MEASURE_REPLACE=1.
func TestMeasureReplaceGap(t *testing.T) {
	if os.Getenv("AI_DEV_MEASURE_REPLACE") != "1" {
		t.Skip("not-yet: T092: a temporary measurement, removed before T092")
	}
	start := time.Now()
	for _, writers := range []int{1, 8} {
		dir := t.TempDir()
		target := filepath.Join(dir, "record.json")
		versions := [][]byte{bytes.Repeat([]byte("a"), 4096), bytes.Repeat([]byte("b"), 4096)}
		if err := os.WriteFile(target, versions[0], 0o600); err != nil {
			t.Fatal(err)
		}
		var reads, missing, otherErr, replaced, replaceErr atomic.Int64
		var serial sync.Mutex
		var logMu sync.Mutex
		var misses []string
		stop := time.Now().Add(30 * time.Second)
		var wg sync.WaitGroup
		for i := range writers {
			wg.Go(func() {
				for time.Now().Before(stop) {
					if writers == 1 {
						serial.Lock()
					}
					err := replaceWith(dir, target, versions[i%2])()
					if writers == 1 {
						serial.Unlock()
					}
					if err != nil {
						replaceErr.Add(1)
						continue
					}
					replaced.Add(1)
				}
			})
		}
		for r := range 8 {
			wg.Go(func() {
				for time.Now().Before(stop) {
					f, err := OpenShared(target)
					reads.Add(1)
					if err == nil {
						var buf bytes.Buffer
						_, err = buf.ReadFrom(f)
						f.Close()
					}
					switch {
					case errors.Is(err, os.ErrNotExist):
						missing.Add(1)
						logMu.Lock()
						if len(misses) < 20 {
							misses = append(misses, fmt.Sprintf("reader %d at %s", r, time.Since(start)))
						}
						logMu.Unlock()
					case err != nil:
						otherErr.Add(1)
					}
				}
			})
		}
		wg.Wait()
		fmt.Printf("MEASURE writers=%d replaced=%d replace_errors=%d reads=%d missing=%d other_errors=%d\n",
			writers, replaced.Load(), replaceErr.Load(), reads.Load(), missing.Load(), otherErr.Load())
		for _, m := range misses {
			fmt.Printf("MEASURE   miss %s\n", m)
		}
	}
}
