package winfs

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// VolumeDescription is what Windows reports about the volume holding a
// path, with the path's own identity.
type VolumeDescription struct {
	// Filesystem is the volume's filesystem name as reported (NTFS, ReFS,
	// FAT32, exFAT, …).
	Filesystem string
	// Volume is the \\?\Volume{guid}\ path; empty for a network share,
	// which has none.
	Volume string
	// Fixed is a local volume of a fixed disk: not removable, not remote,
	// not a RAM disk.
	Fixed    bool
	ReadOnly bool
	// Serial and FileID are the path's identity (FileIdentity).
	Serial, FileID string
}

// DescribeVolume describes the volume holding path, following reparse
// points as opening the path does. A UNC path is described as not fixed
// without being opened.
func DescribeVolume(path string) (VolumeDescription, error) {
	if remotePath(path) {
		return VolumeDescription{}, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return VolumeDescription{}, err
	}
	defer f.Close()
	h := windows.Handle(f.Fd())
	var d VolumeDescription
	if d.Serial, d.FileID, err = FileIdentity(f); err != nil {
		return VolumeDescription{}, err
	}
	name := make([]uint16, windows.MAX_PATH+1)
	var flags uint32
	if err := windows.GetVolumeInformationByHandle(h, nil, 0, nil, nil, &flags, &name[0], uint32(len(name))); err != nil {
		return VolumeDescription{}, &os.PathError{Op: "volume information", Path: path, Err: err}
	}
	d.Filesystem = windows.UTF16ToString(name)
	d.ReadOnly = flags&windows.FILE_READ_ONLY_VOLUME != 0
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), volumeNameGUID)
	if err != nil || n == 0 || int(n) >= len(buf) {
		// A file on a network share, mapped or substituted, has no volume
		// GUID path: it is not on a fixed disk.
		return d, nil
	}
	final := windows.UTF16ToString(buf[:n])
	end := strings.Index(final[len(`\\?\`):], `\`)
	if !strings.HasPrefix(final, `\\?\Volume{`) || end < 0 {
		return d, nil
	}
	d.Volume = final[:len(`\\?\`)+end+1]
	root, err := windows.UTF16PtrFromString(d.Volume)
	if err != nil {
		return VolumeDescription{}, err
	}
	d.Fixed = windows.GetDriveType(root) == windows.DRIVE_FIXED
	return d, nil
}

// LockFile takes an exclusive LockFileEx hold on the open file f, failing
// at once with ErrLockHeld when another handle holds it, until unlock is
// called or the process ends.
func LockFile(f *os.File) (unlock func() error, err error) {
	h := windows.Handle(f.Fd())
	overlapped := new(windows.Overlapped)
	err = windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, overlapped)
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return nil, ErrLockHeld
	}
	if err != nil {
		return nil, fmt.Errorf("lock: %w", err)
	}
	var once sync.Once
	return func() error {
		var unlockErr error
		once.Do(func() { unlockErr = windows.UnlockFileEx(h, 0, 1, 0, overlapped) })
		return unlockErr
	}, nil
}

// LinkCount is the number of hard links of the open file f.
func LinkCount(f *os.File) (uint32, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &info); err != nil {
		return 0, err
	}
	return info.NumberOfLinks, nil
}

// fileBasicInfo is FILE_BASIC_INFO (fileapi.h; x/sys does not define it).
type fileBasicInfo struct {
	CreationTime, LastAccessTime, LastWriteTime, ChangeTime int64
	FileAttributes                                          uint32
	_                                                       uint32
}

// ChangeTime is the last time the open file f's data or metadata changed
// (FILE_BASIC_INFO's ChangeTime), which SetFileTime cannot set back.
func ChangeTime(f *os.File) (int64, error) {
	var info fileBasicInfo
	if err := windows.GetFileInformationByHandleEx(windows.Handle(f.Fd()), windows.FileBasicInfo,
		(*byte)(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		return 0, err
	}
	return info.ChangeTime, nil
}
