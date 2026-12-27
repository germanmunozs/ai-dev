package gitmanager

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// ResolveProjectRoot resolves the requested project directory to its
// physical path on Windows and proves it through an open handle (F008-FR-020,
// 021, 150, 151; Feature 020). A relative request is resolved against
// workingDir. The physical path is the handle's final path: every junction
// and symbolic link resolved, long names in place of 8.3 ones and each
// component in its stored case, in Git's form (C:/…). The identity is the
// volume serial number and file ID, and the requested path must still name
// that directory afterwards. A request whose spelling differs from the
// physical path is an alias.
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
		path = workingDir + `\` + path
	}
	if err := CheckPathBytes([]byte(path)); err != nil {
		return unavailable("project path exceeds the path bounds")
	}
	dir, err := os.Open(path)
	if err != nil {
		return unavailable("project directory cannot be opened: %v", err)
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil || !info.IsDir() {
		return unavailable("project path is not a directory")
	}
	final, err := winfs.FinalPath(dir)
	if err != nil {
		return unavailable("project directory has no path on a local drive: %v", err)
	}
	physical, ok := windowsGitForm(final)
	if !ok || CheckPathBytes([]byte(physical)) != nil {
		return unavailable("physical project path cannot be represented")
	}
	volume, id, err := winfs.FileIdentity(dir)
	if err != nil {
		return unavailable("project directory cannot be identified: %v", err)
	}
	owner, err := winfs.Owner(dir)
	if err != nil {
		return unavailable("project directory owner cannot be read: %v", err)
	}
	requestedInfo, err := os.Stat(path)
	physicalInfo, physicalErr := os.Stat(filepath.FromSlash(physical))
	if err != nil || physicalErr != nil || !os.SameFile(info, requestedInfo) || !os.SameFile(info, physicalInfo) {
		return unavailable("project path changed while it was resolved")
	}
	display := ""
	if physicalUTF8(physical) {
		display = physical
	}
	identity, err := NewPhysicalProjectIdentity(display, []byte(physical), volume, id)
	if err != nil {
		return unavailable("project identity: %v", err)
	}
	spelled, _ := windowsGitForm(filepath.Clean(path))
	return ProjectRoot{
		Identity: identity, Aliased: spelled != physical,
		Owner: OwnerIdentity(owner), OwnedByCurrentUser: slices.Contains(currentOwners(), OwnerIdentity(owner)),
	}, nil
}

// fileOwner returns the owner SID of path itself, never of a reparse
// point's target.
func fileOwner(path string) (OwnerIdentity, error) {
	entry, err := winfs.OpenEntry(filepath.FromSlash(path))
	if err != nil {
		return "", err
	}
	defer entry.Close()
	owner, err := winfs.Owner(entry)
	return OwnerIdentity(owner), err
}

// physicalPath resolves every junction and symbolic link in path and
// returns it in Git's form.
func physicalPath(path string) (string, error) {
	file, err := os.Open(filepath.FromSlash(path))
	if err != nil {
		return "", err
	}
	defer file.Close()
	final, err := winfs.FinalPath(file)
	if err != nil {
		return "", err
	}
	form, ok := windowsGitForm(final)
	if !ok {
		return "", fmt.Errorf("%s is not on a drive", final)
	}
	return form, nil
}

// openNoFollow opens path for reading; a final reparse point is an error,
// and another program's open handle is waited for briefly.
func openNoFollow(path string) (*os.File, error) { return winfs.OpenShared(filepath.FromSlash(path)) }

// ancestorRepository finds the nearest ancestor that is, or contains, a Git
// directory. Git for Windows reports no device numbers (st_dev is 0), so
// its discovery crosses volume boundaries, and so does this walk.
func ancestorRepository(root string) (string, bool) {
	for dir := root; ; {
		parent := parentDirectory(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
		base := strings.TrimSuffix(dir, "/")
		if _, err := os.Lstat(base + "/.git"); err == nil {
			return base + "/.git", true
		}
		if examineGitDir(base) == gitDirComplete {
			return dir, true
		}
	}
}

// parentDirectory is the parent of a path in Git's form; a drive root is
// its own parent.
func parentDirectory(path string) string {
	i := strings.LastIndexByte(path, '/')
	if i <= 2 {
		return path[:3]
	}
	return path[:i]
}
