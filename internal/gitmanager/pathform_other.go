//go:build !windows

package gitmanager

import "bytes"

// IsAbsolutePath reports whether path is absolute in the form Git uses on
// this platform: it starts with '/'.
func IsAbsolutePath(path []byte) bool { return len(path) > 0 && path[0] == '/' }

// absoluteBase validates an environment-provided base directory and drops
// its trailing slashes.
func absoluteBase(base []byte) ([]byte, error) {
	refuse := func(detail string) ([]byte, error) {
		return nil, &StateRootError{Reason: ReasonAuditUnavailable, Detail: detail}
	}
	if !IsAbsolutePath(base) {
		return refuse("base directory is not absolute")
	}
	if bytes.IndexByte(base, 0) >= 0 {
		return refuse("base directory contains NUL")
	}
	trimmed := bytes.TrimRight(base, "/")
	if len(trimmed) == 0 {
		return []byte("/"), nil
	}
	for _, component := range bytes.Split(trimmed[1:], []byte("/")) {
		switch string(component) {
		case "", ".", "..":
			return refuse("base directory has an empty, '.' or '..' component")
		}
	}
	return trimmed, nil
}
