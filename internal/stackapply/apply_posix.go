//go:build darwin || linux

package stackapply

import (
	"errors"
	"syscall"
)

const platformSupported = true

// renameOnto moves from onto to with rename(2), which replaces an empty
// directory atomically. os.Rename refuses any existing directory, so it
// cannot be used for an empty target (R-08 step 6).
func renameOnto(from, to string) error { return syscall.Rename(from, to) }

// targetNotEmpty reports a rename refused because the target is no longer
// absent or an empty directory: rename(2) fails with ENOTEMPTY or EEXIST
// on a non-empty directory, and ENOTDIR on a file (R-08 step 6).
func targetNotEmpty(err error) bool {
	return errors.Is(err, syscall.ENOTEMPTY) || errors.Is(err, syscall.EEXIST) || errors.Is(err, syscall.ENOTDIR)
}

// validName: the Windows name rules apply on Windows only.
func validName(string) bool { return true }
