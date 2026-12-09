package workflow

import (
	"io/fs"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// platformValidName refuses identifiers Windows would store under another
// name or as a device: a trailing dot or space, a reserved name, a stream
// separator (F020-FR-005, T096).
func platformValidName(name string) bool { return winfs.ValidName(name) == nil }

// exactName reports whether dir holds an entry spelled exactly name: NTFS
// finds specs/F for specs/f, and one feature must not answer to two
// identifiers.
func exactName(root fs.FS, dir, name string) bool {
	entries, err := fs.ReadDir(root, dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.Name() == name {
			return true
		}
	}
	return false
}
