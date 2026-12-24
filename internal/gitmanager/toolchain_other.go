//go:build !windows

package gitmanager

// resolveWindowsLayout knows no Git for Windows layout off Windows.
func resolveWindowsLayout(GitToolIdentity) (toolchainLayout, bool) { return toolchainLayout{}, false }
