package gitmanager

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// currentOwners are the owners Git for Windows accepts for this process:
// the user's SID and, when elevated with Administrators enabled,
// BUILTIN\Administrators (research-git.md G-04.1). None when they cannot
// be read, so every owner is then dubious.
func currentOwners() []OwnerIdentity {
	sids, err := winfs.CurrentOwners()
	if err != nil {
		return nil
	}
	owners := make([]OwnerIdentity, len(sids))
	for i, sid := range sids {
		owners[i] = OwnerIdentity(sid)
	}
	return owners
}

// lstatIdentity is the identity of path itself: its volume serial number
// and file ID, never those of a reparse point's target.
func lstatIdentity(path string) (FileIdentity, error) {
	entry, err := winfs.OpenEntry(filepath.FromSlash(path))
	if err != nil {
		return FileIdentity{}, err
	}
	defer entry.Close()
	volume, id, err := winfs.FileIdentity(entry)
	if err != nil {
		return FileIdentity{}, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return FileIdentity{}, err
	}
	return FileIdentity{DeviceDecimal: volume, InodeDecimal: id, Mode: info.Mode(), Size: info.Size()}, nil
}

// isLinkEntry reports a walk entry WalkDir would not follow: a symbolic
// link or another reparse point, such as a junction (fs.ModeIrregular).
func isLinkEntry(mode fs.FileMode) bool { return mode&(fs.ModeSymlink|fs.ModeIrregular) != 0 }

// pathModeHolds compares only the type of a path with a planned Git mode
// (040… a directory, 100… a regular file, 120000 a link): Windows has no
// permission bits, and Go reports every directory as 0777 and every
// writable file as 0666 there.
func pathModeHolds(mode fs.FileMode, expected string) bool {
	observed := octalMode(mode)
	return len(observed) >= 3 && len(expected) >= 3 && observed[:3] == expected[:3]
}
