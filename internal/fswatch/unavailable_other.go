//go:build !darwin && !linux && !windows

package fswatch

// New reports that watching is unavailable on this platform (F015-FR-016).
func New() (Watcher, error) {
	return nil, Unavailable{Reason: "platform_unsupported", Detail: "watching is supported on macOS, Linux and Windows"}
}
