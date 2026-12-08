package access

import (
	"strings"
	"testing"
	"unsafe"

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
	// An elevated process with SeBackupPrivilege enabled, as on the CI
	// runners, reads through any DACL when it opens with backup semantics,
	// which Go does for directories.
	disablePrivilege(t, "SeBackupPrivilege")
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

// disablePrivilege disables a privilege of the process token until the
// test ends, if the token holds it enabled.
func disablePrivilege(t testing.TB, name string) {
	t.Helper()
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token); err != nil {
		t.Fatal(err)
	}
	var luid windows.LUID
	if err := windows.LookupPrivilegeValue(nil, windows.StringToUTF16Ptr(name), &luid); err != nil {
		token.Close()
		t.Fatal(err)
	}
	disable := windows.Tokenprivileges{PrivilegeCount: 1}
	disable.Privileges[0] = windows.LUIDAndAttributes{Luid: luid}
	var previous windows.Tokenprivileges
	var size uint32
	if err := windows.AdjustTokenPrivileges(token, false, &disable, uint32(unsafe.Sizeof(previous)), &previous, &size); err != nil {
		token.Close()
		t.Fatalf("disable %s: %v", name, err)
	}
	t.Cleanup(func() {
		defer token.Close()
		if previous.PrivilegeCount > 0 {
			_ = windows.AdjustTokenPrivileges(token, false, &previous, 0, nil, nil)
		}
	})
}
