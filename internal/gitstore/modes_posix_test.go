//go:build (darwin && !ios) || (linux && !android)

package gitstore

import "os"

// hasPrivateMode reports that info's permission bits are exactly perm.
func hasPrivateMode(info os.FileInfo, perm os.FileMode) bool { return info.Mode().Perm() == perm }

// platformStoreFaults are the platform's own I/O errors the record fault
// tests inject besides ENOSPC and EDQUOT; POSIX has none.
var platformStoreFaults []error
