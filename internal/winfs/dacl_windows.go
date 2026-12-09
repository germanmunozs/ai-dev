package winfs

import (
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// currentUser is the SID of the user the process runs as.
func currentUser() (*windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return user.User.Sid.Copy()
}

// ownerOnly is the security descriptor of a per-person directory (research
// R-06): owned by the user, with a protected DACL that allows only the
// user, SYSTEM and Administrators, inherited by everything inside.
func ownerOnly(user *windows.SID) (*windows.SECURITY_DESCRIPTOR, error) {
	sid := user.String()
	return windows.SecurityDescriptorFromString("O:" + sid + "D:P(A;OICI;FA;;;" + sid + ")(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
}

// MkdirOwnerOnly creates path as an owner-only directory. An existing
// directory is accepted only if ValidateOwnerOnly accepts it; it is never
// changed.
func MkdirOwnerOnly(path string) error {
	user, err := currentUser()
	if err != nil {
		return err
	}
	sd, err := ownerOnly(user)
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	attrs := &windows.SecurityAttributes{SecurityDescriptor: sd}
	attrs.Length = uint32(unsafe.Sizeof(*attrs))
	err = windows.CreateDirectory(name, attrs)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return ValidateOwnerOnly(path)
	}
	if err != nil {
		return &os.PathError{Op: "mkdir", Path: path, Err: err}
	}
	return nil
}

// MkdirAllOwnerOnly creates path and any missing parent as owner-only
// directories; parents that already exist are left as they are.
func MkdirAllOwnerOnly(path string) error {
	path = filepath.Clean(path)
	if _, err := os.Lstat(path); err == nil {
		return ValidateOwnerOnly(path)
	}
	var missing []string
	for dir := path; ; dir = filepath.Dir(dir) {
		if _, err := os.Lstat(dir); err == nil {
			break
		}
		missing = append(missing, dir)
		if filepath.Dir(dir) == dir {
			break
		}
	}
	for i := len(missing) - 1; i >= 0; i-- {
		if err := MkdirOwnerOnly(missing[i]); err != nil {
			return err
		}
	}
	return nil
}

// ValidateOwnerOnly accepts a directory that is not a reparse point, is
// owned by the user, SYSTEM or Administrators, and has a protected DACL
// whose allow entries name only those three. Deny entries only restrict
// access and are accepted.
func ValidateOwnerOnly(path string) error {
	h, err := openNoFollow(path, windows.READ_CONTROL|windows.FILE_READ_ATTRIBUTES)
	if err != nil {
		return &os.PathError{Op: "open", Path: path, Err: err}
	}
	defer windows.CloseHandle(h)
	if reparse, err := isReparseHandle(h); err != nil {
		return &os.PathError{Op: "stat", Path: path, Err: err}
	} else if reparse {
		return &Error{Code: "reparse_point", Path: path}
	}
	sd, err := windows.GetSecurityInfo(h, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return &os.PathError{Op: "security", Path: path, Err: err}
	}
	user, err := currentUser()
	if err != nil {
		return err
	}
	system, err := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
	if err != nil {
		return err
	}
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return err
	}
	trusted := func(sid *windows.SID) bool { return sid.Equals(user) || sid.Equals(system) || sid.Equals(admins) }

	owner, _, err := sd.Owner()
	if err != nil || owner == nil || !trusted(owner) {
		return &Error{Code: "foreign_owner", Path: path, Err: err}
	}
	control, _, err := sd.Control()
	if err != nil || control&windows.SE_DACL_PROTECTED == 0 {
		return &Error{Code: "too_open", Path: path, Err: err}
	}
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil {
		// A missing DACL grants everyone every right.
		return &Error{Code: "too_open", Path: path, Err: err}
	}
	for i := uint32(0); i < uint32(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return &Error{Code: "too_open", Path: path, Err: err}
		}
		switch ace.Header.AceType {
		case windows.ACCESS_DENIED_ACE_TYPE:
			continue
		case windows.ACCESS_ALLOWED_ACE_TYPE:
			if trusted((*windows.SID)(unsafe.Pointer(&ace.SidStart))) {
				continue
			}
		}
		return &Error{Code: "too_open", Path: path}
	}
	return nil
}
