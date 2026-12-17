package gitmanager

import (
	"bytes"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// IsAbsolutePath reports whether path is absolute in Git for Windows' form:
// an upper-case drive letter, a colon and forward slashes, such as
// C:/Users/u (Feature 020, research-git.md G-01). Backslashes, UNC and
// device paths, drive-relative and driveless paths are not in that form.
func IsAbsolutePath(path []byte) bool {
	return len(path) >= 3 && path[0] >= 'A' && path[0] <= 'Z' && path[1] == ':' && path[2] == '/' &&
		bytes.IndexByte(path, '\\') < 0 && bytes.IndexByte(path, 0) < 0
}

// absoluteBase validates an environment-provided base directory, converts
// it to Git's form and drops its trailing slashes. Each component must be
// a name Windows stores with exactly that spelling (winfs.ValidName).
func absoluteBase(base []byte) ([]byte, error) {
	refuse := func(detail string) ([]byte, error) {
		return nil, &StateRootError{Reason: ReasonAuditUnavailable, Detail: detail}
	}
	if bytes.IndexByte(base, 0) >= 0 {
		return refuse("base directory contains NUL")
	}
	path := bytes.ReplaceAll(base, []byte(`\`), []byte("/"))
	if len(path) >= 3 && path[0] >= 'a' && path[0] <= 'z' {
		path[0] -= 'a' - 'A'
	}
	if !IsAbsolutePath(path) {
		return refuse("base directory is not an absolute path on a drive")
	}
	trimmed := bytes.TrimRight(path, "/")
	if len(trimmed) == 2 {
		return path[:3], nil
	}
	for _, component := range bytes.Split(trimmed[3:], []byte("/")) {
		if winfs.ValidName(string(component)) != nil {
			return refuse("base directory has an empty, '.', '..' or invalid component")
		}
	}
	return trimmed, nil
}
