package stackapply

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

const platformSupported = true

// validName applies the Windows name rules (F020-FR-005, T097): a device
// name such as con, which the metadata patterns allow, cannot be created.
func validName(name string) bool { return winfs.ValidName(name) == nil }

// errNotEmpty is a target that is no longer absent or an empty directory.
var errNotEmpty = errors.New("target not empty")

// renameOnto moves from onto to (Feature 020, F020-FR-016). MoveFileEx
// never replaces a directory, so an empty directory target is removed
// first: RemoveDirectory fails on a directory that is not empty, and the
// move, without MOVEFILE_REPLACE_EXISTING, fails if anything took its
// place meanwhile. A target that became a link or junction is not empty.
// Another process briefly holding a generated file, such as a virus
// scanner, is retried (winfs.RenameRetry).
func renameOnto(from, to string) error {
	move := func() error {
		return windows.MoveFileEx(windows.StringToUTF16Ptr(from), windows.StringToUTF16Ptr(to), 0)
	}
	err := winfs.RenameRetry(move)
	if !errors.Is(err, windows.ERROR_ALREADY_EXISTS) && !errors.Is(err, windows.ERROR_FILE_EXISTS) {
		return err
	}
	info, lerr := os.Lstat(to)
	if lerr != nil || !info.IsDir() || info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return errNotEmpty
	}
	if err := windows.RemoveDirectory(windows.StringToUTF16Ptr(to)); err != nil {
		if errors.Is(err, windows.ERROR_DIR_NOT_EMPTY) {
			return errNotEmpty
		}
		return err
	}
	return winfs.RenameRetry(move)
}

// targetNotEmpty reports a rename refused because the target is no longer
// absent or an empty directory.
func targetNotEmpty(err error) bool {
	return errors.Is(err, errNotEmpty) || errors.Is(err, windows.ERROR_ALREADY_EXISTS) ||
		errors.Is(err, windows.ERROR_FILE_EXISTS) || errors.Is(err, windows.ERROR_DIR_NOT_EMPTY)
}
