//go:build !windows

package workflow

import "io/fs"

// awaitRecordWriter: rename(2) replaces a record atomically, so a missing
// record is absent.
func awaitRecordWriter(fs.FS, string) bool { return false }
