package winfs

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

// OpenEntry opens path itself, never the target of a reparse point, to
// read its attributes, identity and owner, with every sharing mode. It
// opens directories, symbolic links and junctions as well as files; the
// handle cannot read content.
func OpenEntry(path string) (*os.File, error) {
	h, err := openNoFollow(path, windows.FILE_READ_ATTRIBUTES|windows.READ_CONTROL)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

// GetFinalPathNameByHandle flags: a normalized name with a drive letter.
const (
	fileNameNormalized = 0x0
	volumeNameDOS      = 0x0
)

// FinalPath is the path of the open file f as stored on its volume: every
// reparse point resolved, long names in place of 8.3 ones and each
// component in its stored case, as an absolute path on a drive (C:\…).
// A file reached only through a UNC path or a volume without a drive
// letter has no such path.
func FinalPath(f *os.File) (string, error) {
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetFinalPathNameByHandle(windows.Handle(f.Fd()), &buf[0], uint32(len(buf)), fileNameNormalized|volumeNameDOS)
	if err != nil {
		return "", &os.PathError{Op: "final path", Path: f.Name(), Err: err}
	}
	if n == 0 || int(n) >= len(buf) {
		return "", &os.PathError{Op: "final path", Path: f.Name(), Err: windows.ERROR_INSUFFICIENT_BUFFER}
	}
	final := windows.UTF16ToString(buf[:n])
	local, ok := strings.CutPrefix(final, `\\?\`)
	if !ok || strings.HasPrefix(local, `UNC\`) || len(local) < 3 || local[1] != ':' || local[2] != '\\' {
		return "", &Error{Code: "not_on_a_drive", Path: final}
	}
	return local, nil
}

// Owner is the string form of the owner SID of the open file f (S-1-…).
// f needs READ_CONTROL, as OpenEntry and os.Open give.
func Owner(f *os.File) (string, error) {
	sd, err := windows.GetSecurityInfo(windows.Handle(f.Fd()), windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return "", &os.PathError{Op: "security", Path: f.Name(), Err: err}
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return "", &Error{Code: "no_owner", Path: f.Name(), Err: err}
	}
	return owner.String(), nil
}

// CurrentOwners are the owners Git accepts for the current process: its
// user's SID and, when its token has BUILTIN\Administrators enabled (an
// elevated member), that group, which owns what such a process creates
// (research-git.md G-04.1; the editor's pipe check applies the same rule).
func CurrentOwners() ([]string, error) {
	user, err := currentUser()
	if err != nil {
		return nil, err
	}
	owners := []string{user.String()}
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return nil, err
	}
	// A null token checks the calling thread's effective token, in which a
	// filtered (not elevated) administrator has Administrators deny-only.
	member, err := windows.Token(0).IsMember(admins)
	if err != nil {
		return nil, fmt.Errorf("check Administrators membership: %w", err)
	}
	if member {
		owners = append(owners, admins.String())
	}
	return owners, nil
}

// CreateExclusive creates path, which must not exist as any entry (a
// symbolic link or junction there is an existing entry), for reading and
// writing. Unlike os.OpenFile, the handle allows delete sharing, so the
// file can be renamed or removed while it stays open, as on POSIX.
func CreateExclusive(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, &os.PathError{Op: "create", Path: path, Err: err}
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, &os.PathError{Op: "create", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}
