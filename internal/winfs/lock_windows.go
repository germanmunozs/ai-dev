package winfs

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

// ErrLockHeld is LockDirectory's answer when another process holds the
// directory.
var ErrLockHeld = errors.New("the directory is locked by another process")

// LockDirectory takes an exclusive hold on the open directory f until
// unlock is called or the process ends, as flock(2) does on POSIX systems
// (F020-FR-007, research R-05). LockFileEx cannot lock a directory, so the
// hold is a second handle to it with DELETE access that does not share
// delete: another LockDirectory on the same directory fails with a sharing
// violation (ErrLockHeld), while programs that only read it, and creating,
// writing or renaming files inside it, are not affected. Nothing is written
// to the project.
func LockDirectory(f *os.File) (unlock func(), err error) {
	own := windows.Handle(f.Fd())
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetFinalPathNameByHandle(own, &buf[0], uint32(len(buf)), 0)
	if err != nil || n == 0 || int(n) >= len(buf) {
		return nil, fmt.Errorf("resolve the directory: %w", err)
	}
	h, err := windows.CreateFile(&buf[0], windows.DELETE|windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return nil, ErrLockHeld
	}
	if err != nil {
		return nil, fmt.Errorf("open the directory: %w", err)
	}
	// The path resolved from the handle must still name the same directory.
	var a, b windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(own, &a); err != nil {
		closeHandle(h)
		return nil, err
	}
	if err := windows.GetFileInformationByHandle(h, &b); err != nil {
		closeHandle(h)
		return nil, err
	}
	if a.VolumeSerialNumber != b.VolumeSerialNumber || a.FileIndexHigh != b.FileIndexHigh || a.FileIndexLow != b.FileIndexLow {
		closeHandle(h)
		return nil, errors.New("the directory changed while it was being locked")
	}
	return func() { closeHandle(h) }, nil
}
