//go:build !windows

package gitprocess

import "io/fs"

// gitNames are the file names a PATH directory may hold Git under.
func gitNames() []string { return []string{"git"} }

// executable reports an execute permission bit.
func executable(info fs.FileInfo) bool { return info.Mode().Perm()&0o111 != 0 }
