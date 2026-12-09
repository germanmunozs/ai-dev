//go:build !windows

package workflow

import "io/fs"

// platformValidName: POSIX names need no rule beyond fs.ValidPath.
func platformValidName(string) bool { return true }

// exactName: Windows only (name_windows.go); elsewhere the lookup is exact.
func exactName(fs.FS, string, string) bool { return true }
