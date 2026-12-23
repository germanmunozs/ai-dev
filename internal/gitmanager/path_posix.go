//go:build (darwin && !ios) || (linux && !android)

package gitmanager

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// ResolveProjectRoot resolves the requested project directory to its
// physical path and proves it through an open descriptor (F008-FR-020,
// 021, 150, 151). A relative request is resolved against workingDir. Symlinks
// and "." or ".." are resolved physically, never lexically; the result is
// opened without following a final symlink, and the descriptor's device and
// inode must equal those of the requested path both before and after, or
// the identity is unavailable.
func ResolveProjectRoot(requested, workingDir string) (ProjectRoot, error) {
	unavailable := func(format string, args ...any) (ProjectRoot, error) {
		return ProjectRoot{}, inspectFailure(ReasonProjectIdentityUnavailable, format, args...)
	}
	if requested == "" || strings.ContainsRune(requested, 0) {
		return unavailable("project path is empty or contains NUL")
	}
	path := requested
	if !filepath.IsAbs(path) {
		if !filepath.IsAbs(workingDir) || strings.ContainsRune(workingDir, 0) {
			return unavailable("working directory is not absolute")
		}
		path = workingDir + "/" + path
	}
	if err := CheckPathBytes([]byte(path)); err != nil {
		return unavailable("project path exceeds the path bounds")
	}
	physical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return unavailable("project path cannot be resolved: %v", err)
	}
	if err := CheckPathBytes([]byte(physical)); err != nil {
		return unavailable("physical project path exceeds the path bounds")
	}
	dir, err := os.OpenFile(physical, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return unavailable("project directory cannot be opened: %v", err)
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil {
		return unavailable("project directory cannot be identified: %v", err)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() {
		return unavailable("project path is not a directory")
	}
	device, inode := strconv.FormatUint(deviceNumber(st), 10), strconv.FormatUint(uint64(st.Ino), 10)
	requestedInfo, err := os.Stat(path)
	again, againErr := filepath.EvalSymlinks(path)
	if err != nil || againErr != nil || again != physical || !os.SameFile(info, requestedInfo) {
		return unavailable("project path changed while it was resolved")
	}
	display := ""
	if physicalUTF8(physical) {
		display = physical
	}
	identity, err := NewPhysicalProjectIdentity(display, []byte(physical), device, inode)
	if err != nil {
		return unavailable("project identity: %v", err)
	}
	return ProjectRoot{
		Identity: identity, Aliased: filepath.Clean(path) != physical,
		Owner: uidOwner(st.Uid), OwnedByCurrentUser: int(st.Uid) == os.Geteuid(),
	}, nil
}

// fileOwner returns the owner of path without following a final symlink.
func fileOwner(path string) (OwnerIdentity, error) {
	var st syscall.Stat_t
	if err := syscall.Lstat(path, &st); err != nil {
		return "", err
	}
	return uidOwner(st.Uid), nil
}

func uidOwner(uid uint32) OwnerIdentity { return OwnerIdentity(strconv.FormatUint(uint64(uid), 10)) }

// physicalPath resolves every symlink in path.
func physicalPath(path string) (string, error) { return filepath.EvalSymlinks(path) }

// openNoFollow opens path for reading; a final symlink is an error.
func openNoFollow(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
}

// ancestorRepository finds the nearest ancestor that is, or contains, a Git
// directory on the same filesystem.
func ancestorRepository(root string) (string, bool) {
	var rootStat syscall.Stat_t
	if syscall.Stat(root, &rootStat) != nil {
		return "", false
	}
	for dir := filepath.Dir(root); ; dir = filepath.Dir(dir) {
		var st syscall.Stat_t
		if syscall.Stat(dir, &st) != nil || deviceNumber(&st) != deviceNumber(&rootStat) {
			return "", false
		}
		if _, err := os.Lstat(dir + "/.git"); err == nil {
			return dir + "/.git", true
		}
		if examineGitDir(dir) == gitDirComplete {
			return dir, true
		}
		if dir == "/" {
			return "", false
		}
	}
}
