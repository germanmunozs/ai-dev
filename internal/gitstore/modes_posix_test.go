//go:build (darwin && !ios) || (linux && !android)

package gitstore

import "os"

// hasPrivateMode reports that info's permission bits are exactly perm.
func hasPrivateMode(info os.FileInfo, perm os.FileMode) bool { return info.Mode().Perm() == perm }
