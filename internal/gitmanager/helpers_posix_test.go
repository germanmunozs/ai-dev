//go:build (darwin && !ios) || (linux && !android)

package gitmanager

import (
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
)

// physicalTempDir is a private temporary directory named by its physical
// path, so expectations do not depend on platform symlinks such as /tmp.
func physicalTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func statIdentity(t *testing.T, path string) (string, string) {
	t.Helper()
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		t.Fatal(err)
	}
	return strconv.FormatUint(deviceNumber(&st), 10), strconv.FormatUint(uint64(st.Ino), 10)
}

// makeFifo creates a named pipe at path.
func makeFifo(t *testing.T, path string) {
	t.Helper()
	if err := syscall.Mkfifo(path, 0o644); err != nil {
		t.Fatal(err)
	}
}

// setUmask sets the process umask and returns the previous one.
func setUmask(mask int) int { return syscall.Umask(mask) }

// hasMode reports info's mode is exactly want, type and permissions.
func hasMode(info os.FileInfo, want os.FileMode) bool { return info.Mode() == want }

// hasPerm reports info's permission bits are exactly perm.
func hasPerm(info os.FileInfo, perm os.FileMode) bool { return info.Mode().Perm() == perm }

// platformIOFaults are the platform's own I/O errors the fault matrices
// inject besides EIO, ENOSPC and EDQUOT; POSIX has none.
var platformIOFaults []error
