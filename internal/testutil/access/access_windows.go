package access

import (
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// DenyRead makes path unreadable to the current user until the test ends:
// a deny entry for FILE_READ_DATA, which is FILE_LIST_DIRECTORY on a
// directory. A generic right in an explicit entry would not be mapped to it.
func DenyRead(t testing.TB, path string) { deny(t, path, "0x1") }

// DenyWrite makes the directory path unwritable to the current user until
// the test ends: no file or directory may be added or deleted in it
// (FILE_ADD_FILE, FILE_ADD_SUBDIRECTORY, FILE_DELETE_CHILD).
func DenyWrite(t testing.TB, path string) { deny(t, path, "0x46") }

// deny puts a deny entry first in path's DACL, where it takes precedence
// over every allow entry, and restores the DACL when the test ends.
func deny(t testing.TB, path, rights string) {
	t.Helper()
	before, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	sddl := before.String()
	at := strings.Index(sddl, "(")
	if at < 0 {
		at = len(sddl)
	}
	sd, err := windows.SecurityDescriptorFromString(sddl[:at] + "(D;;" + rights + ";;;" + user.User.Sid.String() + ")" + sddl[at:])
	if err != nil {
		t.Fatal(err)
	}
	setDACL(t, path, sd)
	t.Cleanup(func() { setDACL(t, path, before) })
}

func setDACL(t testing.TB, path string, sd *windows.SECURITY_DESCRIPTOR) {
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		t.Fatalf("set DACL of %s: %v", path, err)
	}
}
