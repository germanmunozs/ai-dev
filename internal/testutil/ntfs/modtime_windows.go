package ntfs

import (
	"time"

	"golang.org/x/sys/windows"
)

// ModTime reads a file's modification time through a handle to the file.
// A directory listing, and os.Stat, return the copy NTFS keeps in the
// parent directory's index, which it updates lazily, so it can change after
// the fact without any write (Feature 020, research R-20, T034).
func ModTime(path string) (time.Time, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return time.Time{}, err
	}
	h, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return time.Time{}, err
	}
	defer windows.CloseHandle(h)
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return time.Time{}, err
	}
	return time.Unix(0, info.LastWriteTime.Nanoseconds()), nil
}
