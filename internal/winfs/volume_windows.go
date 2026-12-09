package winfs

import (
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

// CheckVolume accepts dir only on a local NTFS volume of a fixed disk
// (research R-07). Network paths are refused before anything is opened.
func CheckVolume(dir string) error {
	if remotePath(dir) {
		return &Error{Code: "filesystem_unsupported", Path: dir}
	}
	h, err := openNoFollow(dir, windows.FILE_READ_ATTRIBUTES)
	if err != nil {
		return &os.PathError{Op: "open", Path: dir, Err: err}
	}
	defer windows.CloseHandle(h)
	if err := CheckVolumeHandle(h); err != nil {
		if e, ok := err.(*Error); ok {
			e.Path = dir
		}
		return err
	}
	return nil
}

// remotePath reports a UNC path, including \\wsl$ and \\wsl.localhost, in
// either spelling; a \\?\ or \\.\ prefix on a drive path is local.
func remotePath(p string) bool {
	p = strings.ReplaceAll(p, "/", `\`)
	upper := strings.ToUpper(p)
	if strings.HasPrefix(upper, `\\?\UNC\`) || strings.HasPrefix(upper, `\\.\UNC\`) {
		return true
	}
	if strings.HasPrefix(p, `\\?\`) || strings.HasPrefix(p, `\\.\`) {
		return false
	}
	return strings.HasPrefix(p, `\\`)
}

// CheckVolumeHandle accepts the volume of an open file only when it is NTFS
// on a fixed disk. A file on a network share has no volume GUID path, so
// mapped drives and subst drives of a share are refused too.
func CheckVolumeHandle(h windows.Handle) error {
	fs := make([]uint16, windows.MAX_PATH+1)
	if err := windows.GetVolumeInformationByHandle(h, nil, 0, nil, nil, nil, &fs[0], uint32(len(fs))); err != nil {
		return &Error{Code: "filesystem_unsupported", Err: err}
	}
	if name := windows.UTF16ToString(fs); name != "NTFS" {
		return &Error{Code: "filesystem_unsupported", Err: errFilesystem(name)}
	}
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), volumeNameGUID)
	if err != nil || n == 0 || int(n) >= len(buf) {
		return &Error{Code: "filesystem_unsupported", Err: err}
	}
	final := windows.UTF16ToString(buf[:n])
	// \\?\Volume{guid}\rest → \\?\Volume{guid}\
	end := strings.Index(final[len(`\\?\`):], `\`)
	if !strings.HasPrefix(final, `\\?\Volume{`) || end < 0 {
		return &Error{Code: "filesystem_unsupported"}
	}
	root, err := windows.UTF16PtrFromString(final[:len(`\\?\`)+end+1])
	if err != nil {
		return err
	}
	if windows.GetDriveType(root) != windows.DRIVE_FIXED {
		return &Error{Code: "filesystem_unsupported", Err: errFilesystem("not a fixed disk")}
	}
	return nil
}

// volumeNameGUID asks GetFinalPathNameByHandle for a \\?\Volume{guid}\ path
// (VOLUME_NAME_GUID in fileapi.h; x/sys does not define it).
const volumeNameGUID = 0x1

type errFilesystem string

func (e errFilesystem) Error() string { return string(e) }
