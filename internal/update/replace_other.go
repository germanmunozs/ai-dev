//go:build !windows

package update

import "os"

// replaceExecutable renames staged over target, atomically (research R-05).
func replaceExecutable(staged, target string) error { return os.Rename(staged, target) }

// CleanupOld removes what an update on Windows leaves beside the binary;
// elsewhere an update leaves nothing.
func CleanupOld(string) {}
