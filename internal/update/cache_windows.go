package update

import (
	"os"
	"path/filepath"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// mkdirState creates the state directory owner-only, on a local NTFS volume
// of a fixed disk, checking the volume before creating anything
// (F020-FR-003, FR-004, research R-06, R-07).
func mkdirState(dir string) error {
	if err := winfs.CheckVolume(filepath.VolumeName(dir) + `\`); err != nil {
		return err
	}
	if err := winfs.MkdirAllOwnerOnly(dir); err != nil {
		return err
	}
	return checkState(dir)
}

// checkState accepts only an owner-only directory on a local volume, so a
// cache another user could write is never read.
func checkState(dir string) error {
	if err := winfs.ValidateOwnerOnly(dir); err != nil {
		return err
	}
	return winfs.CheckVolume(dir)
}

// openCache shares delete access, so a concurrent Save can replace the file
// (research R-04).
func openCache(path string) (*os.File, error) { return winfs.OpenShared(path) }

// replaceCache waits a bounded time for programs holding the file.
func replaceCache(tmp, target string) error {
	return winfs.RenameRetry(func() error { return winfs.Rename(tmp, target) })
}
