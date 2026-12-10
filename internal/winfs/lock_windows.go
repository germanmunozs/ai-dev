package winfs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sys/windows"
)

// ErrLockHeld is LockDirectory's answer when another process holds the
// directory.
var ErrLockHeld = errors.New("the directory is locked by another process")

// LockDirectory takes an exclusive hold on the open directory f until
// unlock is called or the process ends, as flock(2) on the directory does on
// POSIX systems (F020-FR-007, research R-05). LockFileEx cannot lock a
// directory, and a handle that denies sharing would also lock out a console
// whose current directory is f and stop f from being renamed. So the hold is
// LockFileEx on a lock file in the person's state directory,
// %LOCALAPPDATA%\ai-dev\state\locks, named after f's volume serial number
// and file index: it follows f through renames, and nothing is written to
// the project. Two Windows users do not exclude each other.
func LockDirectory(f *os.File) (unlock func(), err error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &info); err != nil {
		return nil, fmt.Errorf("identify the directory: %w", err)
	}
	dir, err := lockDir()
	if err != nil {
		return nil, err
	}
	name := filepath.Join(dir, fmt.Sprintf("%08x-%08x%08x.lock", info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow))
	path, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	// No delete sharing: a lock file deleted while held would let a second
	// process lock a new one (review R4).
	h, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil,
		windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, fmt.Errorf("open the lock file: %w", err)
	}
	overlapped := new(windows.Overlapped)
	err = windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, overlapped)
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		closeHandle(h)
		return nil, ErrLockHeld
	}
	if err != nil {
		closeHandle(h)
		return nil, fmt.Errorf("lock: %w", err)
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = windows.UnlockFileEx(h, 0, 1, 0, overlapped)
			closeHandle(h)
		})
	}, nil
}

// lockDir is %LOCALAPPDATA%\ai-dev\state\locks, owner-only on a local
// volume (research R-06, R-07).
func lockDir() (string, error) {
	base := strings.TrimRight(os.Getenv("LOCALAPPDATA"), `\/`)
	if len(base) < 3 || base[1] != ':' || (base[2] != '\\' && base[2] != '/') {
		return "", errors.New("LOCALAPPDATA is not an absolute drive path")
	}
	if err := CheckVolume(base[:3]); err != nil {
		return "", err
	}
	dir := filepath.Join(base, "ai-dev", "state", "locks")
	if err := MkdirAllOwnerOnly(dir); err != nil {
		return "", err
	}
	// The drive was checked before creating anything; the directory itself
	// is checked through its handle, past any junction on the way (R5).
	if err := CheckVolume(dir); err != nil {
		return "", err
	}
	return dir, nil
}
