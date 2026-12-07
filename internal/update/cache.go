package update

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"time"
)

// CacheFile is the update-check cache, in ai-dev's per-person state
// directory, outside any project (F019-FR-013, research R-09).
const CacheFile = "update-check.json"

const (
	cacheSchema   = "ai-dev.update-check/v1"
	cacheLimit    = 4 << 10
	checkInterval = 24 * time.Hour
	clockSlack    = time.Hour
)

// Check is the content of the cache: when the last lookup was attempted
// and the latest release it ever saw.
type Check struct {
	CheckedAt time.Time
	Latest    *Version
}

type cacheJSON struct {
	SchemaVersion string `json:"schema_version"`
	CheckedAt     string `json:"checked_at"`
	Latest        string `json:"latest,omitempty"`
}

// Load reads the cache in dir. Anything doubtful (missing, too large, not
// JSON, another schema, an invalid version, a time more than an hour ahead
// of now) is absent, so a clock moved back cannot silence the lookup.
func Load(dir string, now time.Time) (Check, bool) {
	f, err := os.Open(filepath.Join(dir, CacheFile))
	if err != nil {
		return Check{}, false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, cacheLimit+1))
	if err != nil || len(data) > cacheLimit {
		return Check{}, false
	}
	var raw cacheJSON
	if json.Unmarshal(data, &raw) != nil || raw.SchemaVersion != cacheSchema {
		return Check{}, false
	}
	at, err := time.Parse(time.RFC3339, raw.CheckedAt)
	if err != nil || at.After(now.Add(clockSlack)) {
		return Check{}, false
	}
	c := Check{CheckedAt: at}
	if raw.Latest != "" {
		v, ok := Parse(raw.Latest)
		if !ok {
			return Check{}, false
		}
		c.Latest = &v
	}
	return c, true
}

// Save writes the cache whole: a private temporary file renamed over the
// old one, so a concurrent reader sees one or the other.
func Save(dir string, c Check) error {
	raw := cacheJSON{SchemaVersion: cacheSchema, CheckedAt: c.CheckedAt.UTC().Format(time.RFC3339)}
	if c.Latest != nil {
		raw.Latest = c.Latest.String()
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	removeStaleTemps(dir)
	tmp, err := os.CreateTemp(dir, ".update-check-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, CacheFile))
}

// Due reports whether a lookup should be attempted: no valid cache, or the
// last attempt 24 hours ago or more (F019-FR-014).
func Due(c Check, ok bool, now time.Time) bool {
	return !ok || now.Sub(c.CheckedAt) >= checkInterval
}

// Record saves an attempt at now. A failed attempt (latest nil) counts as
// an attempt and keeps the release seen before.
func Record(dir string, now time.Time, latest *Version) error {
	c := Check{CheckedAt: now, Latest: latest}
	if latest == nil {
		if previous, ok := Load(dir, now); ok {
			c.Latest = previous.Latest
		}
	}
	return Save(dir, c)
}

// removeStaleTemps removes temporary files of saves cut short when a
// process ended during a lookup (a command does not wait for it beyond a
// second); an hour old, they belong to no running save.
func removeStaleTemps(dir string) {
	matches, _ := filepath.Glob(filepath.Join(dir, ".update-check-*"))
	for _, m := range matches {
		if info, err := os.Lstat(m); err == nil && time.Since(info.ModTime()) > clockSlack {
			os.Remove(m)
		}
	}
}
