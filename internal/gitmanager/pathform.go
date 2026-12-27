package gitmanager

import "bytes"

// IsAbsolutePath reports whether a recorded path is absolute in either form
// Git uses: POSIX, starting with '/', or Git for Windows', an upper-case
// drive letter, a colon and forward slashes with no backslash (Feature 020,
// research-git.md G-01). Model validation accepts both on every platform;
// what runs Git checks IsHostAbsolutePath.
func IsAbsolutePath(path []byte) bool {
	return len(path) > 0 && path[0] == '/' || isDrivePath(path)
}

func isDrivePath(path []byte) bool {
	return len(path) >= 3 && path[0] >= 'A' && path[0] <= 'Z' && path[1] == ':' && path[2] == '/' &&
		bytes.IndexByte(path, '\\') < 0 && bytes.IndexByte(path, 0) < 0
}
