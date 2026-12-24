//go:build !windows

package gitmanager

// IsHostAbsolutePath reports whether path is absolute in the form Git uses
// on this platform: it starts with '/'.
func IsHostAbsolutePath(path []byte) bool { return len(path) > 0 && path[0] == '/' }

// absoluteWindowsBase is reached only on Windows.
func absoluteWindowsBase([]byte) ([]byte, error) {
	return nil, &StateRootError{Reason: ReasonPlatformUnsupported, Detail: windowsOnlyDetail}
}
