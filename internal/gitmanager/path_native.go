//go:build (darwin && !ios) || (linux && !android) || windows

package gitmanager

// Repository location from the filesystem alone, shared by macOS, Linux
// and Windows; path_posix.go and path_windows.go hold the primitives.

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"strings"
)

func physicalUTF8(path string) bool { return NewObservedPath([]byte(path)).DisplayPathUTF8 != "" }

// gitDirState is how complete a candidate Git directory is.
type gitDirState int

const (
	gitDirAbsent gitDirState = iota
	gitDirPartial
	gitDirComplete
	gitDirInaccessible
)

// examineGitDir reports whether dir holds the HEAD file and the objects and
// refs directories that identify a Git directory.
func examineGitDir(dir string) gitDirState {
	found := 0
	for _, entry := range []struct {
		name string
		dir  bool
	}{{"HEAD", false}, {"objects", true}, {"refs", true}} {
		info, err := os.Lstat(dir + "/" + entry.name)
		switch {
		case errors.Is(err, fs.ErrPermission):
			return gitDirInaccessible
		case err != nil:
			continue
		case entry.dir && info.IsDir(), !entry.dir && info.Mode().IsRegular():
			found++
		}
	}
	switch found {
	case 0:
		return gitDirAbsent
	case 3:
		return gitDirComplete
	default:
		return gitDirPartial
	}
}

// locateRepository classifies the repository governing root from the
// filesystem alone, so no Git process runs under a configuration that has
// not been vetted (F008-FR-022, 023). Discovery stops at a filesystem
// boundary, as Git's does by default.
func locateRepository(root []byte) repositoryLocation {
	r := string(root)
	dotgit := r + "/.git"
	info, err := os.Lstat(dotgit)
	switch {
	case err == nil:
		location := ownRepository(r, dotgit, info)
		if location.Kind == RepositoryKindNormal {
			if _, found := ancestorRepository(r); found {
				location.Kind = RepositoryKindNested
			}
		}
		return location
	case errors.Is(err, fs.ErrNotExist):
	default:
		return repositoryLocation{Kind: RepositoryKindInaccessible, Detail: "project .git cannot be inspected"}
	}
	switch examineGitDir(r) {
	case gitDirComplete:
		return repositoryLocation{Kind: RepositoryKindBare, GitDir: root, CommonDir: root}
	case gitDirInaccessible:
		return repositoryLocation{Kind: RepositoryKindInaccessible, Detail: "project directory cannot be inspected"}
	}
	if gitDir, found := ancestorRepository(r); found {
		return repositoryLocation{Kind: RepositoryKindAncestor, GitDir: []byte(gitDir), CommonDir: []byte(gitDir)}
	}
	return repositoryLocation{Kind: RepositoryKindAbsent}
}

// ownRepository classifies the project's own .git entry.
func ownRepository(root, dotgit string, info os.FileInfo) repositoryLocation {
	ambiguous := func(detail string) repositoryLocation {
		return repositoryLocation{Kind: RepositoryKindAmbiguous, Detail: detail}
	}
	switch {
	case info.IsDir():
		switch examineGitDir(dotgit) {
		case gitDirInaccessible:
			return repositoryLocation{Kind: RepositoryKindInaccessible, Detail: ".git directory cannot be inspected"}
		case gitDirComplete:
		default:
			return ambiguous("incomplete .git directory")
		}
		if _, err := os.Lstat(dotgit + "/commondir"); err == nil {
			return ambiguous(".git directory has a commondir")
		}
		return repositoryLocation{Kind: RepositoryKindNormal, GitDir: []byte(dotgit), CommonDir: []byte(dotgit)}
	case info.Mode().IsRegular():
		target, err := readGitFile(dotgit)
		if err != nil {
			return ambiguous("malformed .git file")
		}
		if !IsHostAbsolutePath([]byte(target)) {
			target = root + "/" + target
		}
		gitDir, err := physicalPath(target)
		if err != nil {
			return ambiguous(".git file target cannot be resolved")
		}
		if common, err := readSmallFile(gitDir + "/commondir"); err == nil {
			commonPath := strings.TrimSuffix(string(common), "\n")
			if !IsHostAbsolutePath([]byte(commonPath)) {
				commonPath = gitDir + "/" + commonPath
			}
			commonDir, err := physicalPath(commonPath)
			if err != nil || examineGitDir(commonDir) != gitDirComplete {
				return ambiguous("linked worktree common directory is not a Git directory")
			}
			return repositoryLocation{Kind: RepositoryKindLinkedWorktree, GitDir: []byte(gitDir), CommonDir: []byte(commonDir)}
		}
		if examineGitDir(gitDir) == gitDirComplete && strings.Contains(gitDir, "/.git/modules/") {
			return repositoryLocation{Kind: RepositoryKindSubmodule, GitDir: []byte(gitDir), CommonDir: []byte(gitDir)}
		}
		return ambiguous(".git file names an unrecognized layout")
	default:
		return ambiguous(".git is neither a directory nor a regular file")
	}
}

// readGitFile parses a gitfile: exactly "gitdir: <path>" and a newline.
func readGitFile(path string) (string, error) {
	data, err := readSmallFile(path)
	if err != nil {
		return "", err
	}
	line, ok := bytes.CutPrefix(data, []byte("gitdir: "))
	line = bytes.TrimSuffix(line, []byte("\n"))
	if !ok || len(line) == 0 || bytes.ContainsAny(line, "\x00\n\r") {
		return "", errors.New("not a gitfile")
	}
	return string(line), nil
}

// readSmallFile reads a regular file of at most 4 KiB without following a
// final symlink or reparse point.
func readSmallFile(path string) ([]byte, error) {
	file, err := openNoFollow(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(file, 4097))
	if err != nil || len(data) > 4096 {
		return nil, errors.New("file too large")
	}
	return data, nil
}
