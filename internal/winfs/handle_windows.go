package winfs

import (
	"os"

	"golang.org/x/sys/windows"
)

// openNoFollow opens path itself, never the target of a reparse point,
// with every sharing mode, so the handle disturbs no other program.
func openNoFollow(path string, access uint32) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return windows.InvalidHandle, err
	}
	return windows.CreateFile(name, access,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
}

// isReparseHandle reports whether the open file is a reparse point:
// a symbolic link, junction, mount point or any other tag.
func isReparseHandle(h windows.Handle) (bool, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return false, err
	}
	return info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0, nil
}

func closeHandle(h windows.Handle) { _ = windows.CloseHandle(h) }

// IsReparseFile reports whether the open file f is a reparse point.
func IsReparseFile(f *os.File) (bool, error) {
	return isReparseHandle(windows.Handle(f.Fd()))
}
