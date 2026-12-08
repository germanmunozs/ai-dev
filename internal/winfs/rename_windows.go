package winfs

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// fileRenameInfoEx is FILE_RENAME_INFO with the Flags of FileRenameInfoEx.
type fileRenameInfoEx struct {
	Flags          uint32
	RootDirectory  windows.Handle
	FileNameLength uint32
	FileName       [1]uint16
}

// Rename replaces newpath with oldpath with POSIX semantics: the name
// changes even while other programs hold newpath open with delete sharing,
// and they keep reading the file they opened. os.Rename (MoveFileEx) fails
// in that case on Windows (research R-04). The paths are local NTFS paths,
// which support these semantics on every supported Windows version.
func Rename(oldpath, newpath string) error {
	target, err := filepath.Abs(newpath)
	if err != nil {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	if !strings.HasPrefix(target, `\\`) {
		target = `\\?\` + target
	}
	name, err := windows.UTF16FromString(target)
	if err != nil {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	h, err := openNoFollow(oldpath, windows.DELETE|windows.SYNCHRONIZE)
	if err != nil {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	defer closeHandle(h)

	nameBytes := (len(name) - 1) * 2 // without the terminating NUL
	size := int(unsafe.Offsetof(fileRenameInfoEx{}.FileName)) + len(name)*2
	buf := make([]byte, size)
	info := (*fileRenameInfoEx)(unsafe.Pointer(&buf[0]))
	info.Flags = windows.FILE_RENAME_REPLACE_IF_EXISTS | windows.FILE_RENAME_POSIX_SEMANTICS
	info.FileNameLength = uint32(nameBytes)
	copy(unsafe.Slice(&info.FileName[0], len(name)), name)
	if err := windows.SetFileInformationByHandle(h, windows.FileRenameInfoEx, &buf[0], uint32(size)); err != nil {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	return nil
}
