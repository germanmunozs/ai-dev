package adviseapply

import (
	"os"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// validNames applies the Windows name rules to every component of a target
// path (F020-FR-005, T097): no device name, no character or ending NTFS
// would change.
func validNames(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if winfs.ValidName(part) != nil {
			return false
		}
	}
	return true
}

// spelledAsGiven reports whether the existing path rel has, in every
// component, the spelling the plan gives: NTFS would open .Claude for
// .claude, and the result would name a file that is not there (T097).
func spelledAsGiven(root *os.Root, rel string) bool {
	if rel == "" {
		return true
	}
	f, err := root.Open(rel)
	if err != nil {
		return false
	}
	defer f.Close()
	return winfs.HasSpelling(f, rel)
}
