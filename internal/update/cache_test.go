package update

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

// TestCacheSaveAndLoad proves F019-FR-013 and research R-09: a private
// file, written whole, read back.
func TestCacheSaveAndLoad(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state", "ai-dev")
	v := Version{0, 7, 0}
	if err := Save(dir, Check{CheckedAt: now, Latest: &v}); err != nil {
		t.Fatal(err)
	}
	// On Windows the DACL makes them private (cache_windows_test.go).
	for path, mode := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, CacheFile): 0o600} {
		info, err := os.Stat(path)
		if runtime.GOOS != "windows" && (err != nil || info.Mode().Perm() != mode) {
			t.Errorf("%s: %v, %v", path, info.Mode().Perm(), err)
		}
	}
	got, ok := Load(dir, now)
	if !ok || !got.CheckedAt.Equal(now) || got.Latest == nil || *got.Latest != v {
		t.Fatalf("Load = %+v, %v", got, ok)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("leftover files: %v", entries)
	}

	// A temporary file of a save cut short is removed once an hour old; a
	// recent one may belong to a concurrent save and is kept.
	stale, recent := filepath.Join(dir, ".update-check-1"), filepath.Join(dir, ".update-check-2")
	os.WriteFile(stale, nil, 0o600)
	os.WriteFile(recent, nil, 0o600)
	old := time.Now().Add(-2 * time.Hour)
	os.Chtimes(stale, old, old)
	if err := Save(dir, Check{CheckedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); err == nil {
		t.Error("stale temporary file kept")
	}
	if _, err := os.Stat(recent); err != nil {
		t.Error("recent temporary file removed")
	}
}

// TestCacheInvalid proves F019-FR-013: anything doubtful is absent.
func TestCacheInvalid(t *testing.T) {
	future := now.Add(2 * time.Hour).Format(time.RFC3339)
	cases := map[string]string{
		"too large":      `{"schema_version":"ai-dev.update-check/v1","checked_at":"2026-12-07T00:00:00Z","latest":"v0.7.0"}` + strings.Repeat(" ", 5<<10),
		"not json":       `{`,
		"other schema":   `{"schema_version":"ai-dev.update-check/v2","checked_at":"2026-12-07T00:00:00Z"}`,
		"bad version":    `{"schema_version":"ai-dev.update-check/v1","checked_at":"2026-12-07T00:00:00Z","latest":"v0.7.0\u001b[31m"}`,
		"bad time":       `{"schema_version":"ai-dev.update-check/v1","checked_at":"yesterday"}`,
		"in the future":  `{"schema_version":"ai-dev.update-check/v1","checked_at":"` + future + `","latest":"v0.7.0"}`,
		"missing time":   `{"schema_version":"ai-dev.update-check/v1","latest":"v0.7.0"}`,
		"is a directory": "",
	}
	for name, content := range cases {
		dir := filepath.Join(t.TempDir(), "state")
		if err := mkdirState(dir); err != nil { // owner-only on Windows, as Save makes it
			t.Fatal(err)
		}
		path := filepath.Join(dir, CacheFile)
		var err error
		if name == "is a directory" {
			err = os.Mkdir(path, 0o700)
		} else {
			err = os.WriteFile(path, []byte(content), 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
		if c, ok := Load(dir, now); ok {
			t.Errorf("%s: loaded %+v", name, c)
		}
	}
	if _, ok := Load(filepath.Join(t.TempDir(), "missing"), now); ok {
		t.Error("missing file loaded")
	}
}

// TestCacheDue proves F019-FR-014: a lookup at most once every 24 hours.
func TestCacheDue(t *testing.T) {
	if !Due(Check{}, false, now) {
		t.Error("absent cache is not due")
	}
	if Due(Check{CheckedAt: now.Add(-24*time.Hour + time.Minute)}, true, now) {
		t.Error("23h59m is due")
	}
	if !Due(Check{CheckedAt: now.Add(-24 * time.Hour)}, true, now) {
		t.Error("24h is not due")
	}
}

// TestCacheRecord proves F019-FR-014: a failed attempt counts and keeps the
// last known release.
func TestCacheRecord(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state") // created by Save, owner-only on Windows
	v := Version{0, 7, 0}
	if err := Record(dir, now, &v); err != nil {
		t.Fatal(err)
	}
	later := now.Add(25 * time.Hour)
	if err := Record(dir, later, nil); err != nil {
		t.Fatal(err)
	}
	got, ok := Load(dir, later)
	if !ok || !got.CheckedAt.Equal(later) || got.Latest == nil || *got.Latest != v {
		t.Fatalf("after a failed attempt: %+v, %v", got, ok)
	}
	if err := Record(filepath.Join(t.TempDir(), "state"), now, nil); err != nil {
		t.Fatal(err)
	}
}

// TestCacheConcurrent: a reader never sees a partial file.
func TestCacheConcurrent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state") // created by Save, owner-only on Windows
	v := Version{1, 2, 3}
	if err := Save(dir, Check{CheckedAt: now, Latest: &v}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 50 {
				if err := Save(dir, Check{CheckedAt: now, Latest: &v}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	for range 200 {
		if _, ok := Load(dir, now); !ok {
			t.Fatal("a reader saw an invalid cache")
		}
	}
	wg.Wait()
}
