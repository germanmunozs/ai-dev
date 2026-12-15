package update

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// F020-FR-003, FR-004, research R-04, R-06.
func TestCacheStateDirectoryIsOwnerOnly(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ai-dev", "state")
	v := Version{0, 8, 0}
	if err := Save(dir, Check{CheckedAt: now, Latest: &v}); err != nil {
		t.Fatal(err)
	}
	if err := winfs.ValidateOwnerOnly(dir); err != nil {
		t.Errorf("state directory: %v", err)
	}
	if _, ok := Load(dir, now); !ok {
		t.Error("cache not read back")
	}
}

func TestCacheRefusesAnOpenStateDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(dir, 0o700); err != nil { // the inherited, non-private DACL
		t.Fatal(err)
	}
	v := Version{0, 8, 0}
	if err := Save(dir, Check{CheckedAt: now, Latest: &v}); err == nil {
		t.Fatal("Save wrote into a directory other users may write")
	}
	data := `{"schema_version":"ai-dev.update-check/v1","checked_at":"2026-12-07T12:00:00Z","latest":"v9.9.9"}`
	if err := os.WriteFile(filepath.Join(dir, CacheFile), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if c, ok := Load(dir, now); ok {
		t.Fatalf("Load read a cache from a non-private directory: %+v", c)
	}
}

func TestCacheRefusesANetworkStateDirectory(t *testing.T) {
	v := Version{0, 8, 0}
	if err := Save(`\\localhost\C$\ai-dev-test-state`, Check{CheckedAt: now, Latest: &v}); err == nil {
		t.Fatal("Save used a network path")
	}
	if _, err := os.Stat(`C:\ai-dev-test-state`); !os.IsNotExist(err) {
		t.Errorf("something was created through the share: %v", err)
	}
}
