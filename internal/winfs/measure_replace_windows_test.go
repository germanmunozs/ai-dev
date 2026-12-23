package winfs

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// TEMPORARY (investigation of the TestConcurrentReplaceAndSharedRead
// flake): with one serialized writer, as production replaces, how long
// each episode of a missing target lasts, and whether a replace was in
// flight, timed with the performance counter. Runs only with
// AI_DEV_MEASURE_REPLACE=1.
func TestMeasureReplaceGap(t *testing.T) {
	if os.Getenv("AI_DEV_MEASURE_REPLACE") != "1" {
		t.Skip("not-yet: T092: a temporary measurement, removed before T092")
	}
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	qpf, qpc := kernel32.NewProc("QueryPerformanceFrequency"), kernel32.NewProc("QueryPerformanceCounter")
	var freq int64
	if r, _, err := qpf.Call(uintptr(unsafe.Pointer(&freq))); r == 0 {
		t.Fatal(err)
	}
	now := func() int64 {
		var c int64
		qpc.Call(uintptr(unsafe.Pointer(&c)))
		return c
	}
	toDuration := func(ticks int64) time.Duration { return time.Duration(ticks * int64(time.Second) / freq) }
	for round := range 2 {
		dir := t.TempDir()
		target := filepath.Join(dir, "record.json")
		versions := [][]byte{bytes.Repeat([]byte("a"), 4096), bytes.Repeat([]byte("b"), 4096)}
		if err := os.WriteFile(target, versions[0], 0o600); err != nil {
			t.Fatal(err)
		}
		var inFlight, reads, missing, replaced atomic.Int64
		var mu sync.Mutex
		var replaceTimes, episodes []time.Duration
		inFlightAtStart, episodesTotal := 0, 0
		stop := time.Now().Add(30 * time.Second)
		var wg sync.WaitGroup
		wg.Go(func() {
			for i := 0; time.Now().Before(stop); i++ {
				begin := now()
				inFlight.Add(1)
				err := replaceWith(dir, target, versions[i%2])()
				inFlight.Add(-1)
				took := toDuration(now() - begin)
				if err == nil {
					replaced.Add(1)
				}
				mu.Lock()
				replaceTimes = append(replaceTimes, took)
				mu.Unlock()
			}
		})
		for range 8 {
			wg.Go(func() {
				var episodeStart int64
				episodeInFlight := false
				for time.Now().Before(stop) {
					f, err := OpenShared(target)
					reads.Add(1)
					if err == nil {
						f.Close()
					}
					switch {
					case errors.Is(err, os.ErrNotExist):
						missing.Add(1)
						if episodeStart == 0 {
							episodeStart, episodeInFlight = now(), inFlight.Load() > 0
						}
					case episodeStart != 0:
						d := toDuration(now() - episodeStart)
						mu.Lock()
						episodes = append(episodes, d)
						episodesTotal++
						if episodeInFlight {
							inFlightAtStart++
						}
						mu.Unlock()
						episodeStart = 0
					}
				}
			})
		}
		wg.Wait()
		sort.Slice(replaceTimes, func(i, j int) bool { return replaceTimes[i] > replaceTimes[j] })
		sort.Slice(episodes, func(i, j int) bool { return episodes[i] > episodes[j] })
		fmt.Printf("MEASURE round=%d replaced=%d reads=%d missing=%d episodes=%d in_flight_at_start=%d\n",
			round, replaced.Load(), reads.Load(), missing.Load(), episodesTotal, inFlightAtStart)
		fmt.Printf("MEASURE   slowest replaces %v\n", replaceTimes[:min(8, len(replaceTimes))])
		if len(replaceTimes) > 0 {
			fmt.Printf("MEASURE   median replace %v\n", replaceTimes[len(replaceTimes)/2])
		}
		fmt.Printf("MEASURE   longest episodes %v\n", episodes[:min(8, len(episodes))])
	}
}
