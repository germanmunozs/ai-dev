//go:build (darwin && !ios) || (linux && !android)

package gitmanager

import (
	"io/fs"
	"os"
	"strconv"
	"syscall"
)

// currentOwners is the effective UID, the only owner Git accepts.
func currentOwners() []OwnerIdentity { return []OwnerIdentity{uidOwner(uint32(os.Geteuid()))} }

// isLinkEntry reports a walk entry WalkDir would not follow.
func isLinkEntry(mode fs.FileMode) bool { return mode&fs.ModeSymlink != 0 }

// lstatIdentity is the identity of path without following a final symlink.
func lstatIdentity(path string) (FileIdentity, error) {
	var st syscall.Stat_t
	if err := syscall.Lstat(path, &st); err != nil {
		return FileIdentity{}, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return FileIdentity{}, err
	}
	return FileIdentity{
		DeviceDecimal: strconv.FormatUint(deviceNumber(&st), 10), InodeDecimal: strconv.FormatUint(uint64(st.Ino), 10),
		Mode: info.Mode(), Size: info.Size(),
	}, nil
}

// pathModeHolds compares a path's mode with a planned Git mode exactly.
func pathModeHolds(mode fs.FileMode, expected string) bool { return octalMode(mode) == expected }
