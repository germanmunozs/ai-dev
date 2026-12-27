package gitstore

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// FR-003 on Windows: a local NTFS volume of a fixed disk is observed with
// the path's volume serial and file ID, and its primitives are proven; a
// relative path, a network share and a directory that is not owner-only
// are refused.
func TestObserveFilesystemWindows(t *testing.T) {
	dir := privateTempDir(t)
	obs, err := ObserveFilesystem(dir)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.FromSlash(dir))
	if err != nil {
		t.Fatal(err)
	}
	volume, id, err := winfs.FileIdentity(f)
	f.Close()
	if err != nil || obs.GOOS != "windows" || obs.FilesystemType != "ntfs" || !obs.Local || obs.ReadOnly ||
		obs.DeviceDecimal != volume || obs.InodeDecimal != id {
		t.Fatalf("observation %+v (identity %s:%s %v)", obs, volume, id, err)
	}
	primitives, err := ProbePrimitives(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !primitives.ExclusiveCreate || !primitives.AdvisoryLock || !primitives.FileSync || !primitives.DirectorySync ||
		!primitives.AtomicSameFilesystemRename || !primitives.AtomicReplace || !primitives.StableIdentity {
		t.Fatalf("primitives %+v", primitives)
	}
	profile, err := gitmanager.ClassifyFilesystem(gitmanager.FilesystemRoleStateRoot, obs, primitives)
	if err != nil {
		t.Fatal(err)
	}
	if err := gitmanager.RequireProductionFilesystem(profile); err != nil {
		t.Fatalf("local NTFS refused: %v", err)
	}
	if entries, _ := os.ReadDir(filepath.FromSlash(dir)); len(entries) != 0 {
		t.Fatalf("the probe left %v", entries)
	}

	for _, path := range []string{"relative", `\\localhost\C$\Windows`, `\\?\UNC\localhost\C$\Windows`} {
		if obs, err := ObserveFilesystem(path); err == nil {
			t.Errorf("%s observed: %+v", path, obs)
		}
	}
	if _, err := ProbePrimitives(filepath.ToSlash(t.TempDir())); err == nil {
		t.Error("a directory that is not owner-only was probed")
	}
}
