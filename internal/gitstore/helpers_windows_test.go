package gitstore

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/winfs"
	"golang.org/x/sys/windows"
)

// privateTempDir is a new owner-only directory (research R-06), in Git's
// form with its stored spelling, as the state root's parent is.
func privateTempDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "private")
	if err := winfs.MkdirOwnerOnly(dir); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	final, err := winfs.FinalPath(f)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(final)
}

func stateRootPath(t *testing.T) (gitmanager.ObservedPath, string) {
	t.Helper()
	path := privateTempDir(t) + "/state/ai-dev/git"
	return gitmanager.NewObservedPath([]byte(path)), path
}

// hasPrivateMode is always true on Windows: file modes have no meaning
// there, and records are private through the state root's owner-only DACL.
func hasPrivateMode(os.FileInfo, os.FileMode) bool { return true }

// makeJunction makes link a directory junction to target, as mklink /J
// does; Feature 008 tests may not start processes.
func makeJunction(t *testing.T, link, target string) {
	t.Helper()
	if err := os.Mkdir(link, 0o755); err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(filepath.FromSlash(link)), windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	target = filepath.FromSlash(target)
	substitute, print := utf16.Encode([]rune(`\??\`+target)), utf16.Encode([]rune(target))
	names := append(append(append(substitute, 0), print...), 0)
	const ioReparseTagMountPoint, fsctlSetReparsePoint = 0xA0000003, 0x000900A4
	length := 8 + 2*len(names)
	buffer := make([]byte, 8+length)
	binary.LittleEndian.PutUint32(buffer[0:], ioReparseTagMountPoint)
	binary.LittleEndian.PutUint16(buffer[4:], uint16(length))
	binary.LittleEndian.PutUint16(buffer[10:], uint16(2*len(substitute)))
	binary.LittleEndian.PutUint16(buffer[12:], uint16(2*(len(substitute)+1)))
	binary.LittleEndian.PutUint16(buffer[14:], uint16(2*len(print)))
	for i, unit := range names {
		binary.LittleEndian.PutUint16(buffer[16+2*i:], unit)
	}
	var returned uint32
	if err := windows.DeviceIoControl(h, fsctlSetReparsePoint, &buffer[0], uint32(len(buffer)), nil, 0, &returned, nil); err != nil {
		t.Fatalf("set the junction %s: %v", link, err)
	}
}

// setOwner changes the owner of path, as icacls /setowner does, with the
// SeRestorePrivilege the elevated runner holds.
func setOwner(t *testing.T, path string, kind windows.WELL_KNOWN_SID_TYPE) {
	t.Helper()
	owner, err := windows.CreateWellKnownSid(kind)
	if err != nil {
		t.Fatal(err)
	}
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token); err != nil {
		t.Fatal(err)
	}
	defer token.Close()
	var luid windows.LUID
	if err := windows.LookupPrivilegeValue(nil, windows.StringToUTF16Ptr("SeRestorePrivilege"), &luid); err != nil {
		t.Fatal(err)
	}
	privileges := windows.Tokenprivileges{PrivilegeCount: 1}
	privileges.Privileges[0] = windows.LUIDAndAttributes{Luid: luid, Attributes: windows.SE_PRIVILEGE_ENABLED}
	if err := windows.AdjustTokenPrivileges(token, false, &privileges, 0, nil, nil); err != nil || windows.GetLastError() == windows.ERROR_NOT_ALL_ASSIGNED {
		t.Fatalf("enable SeRestorePrivilege: %v (the Windows CI runners run elevated)", err)
	}
	if err := windows.SetNamedSecurityInfo(filepath.FromSlash(path), windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION, owner, nil, nil, nil); err != nil {
		t.Fatalf("set the owner of %s: %v", path, err)
	}
}

// platformStoreFaults are Windows' own I/O errors the record fault tests
// inject: what a handle held without delete sharing gives a rename
// (research-git.md G-05.3).
var platformStoreFaults = []error{windows.ERROR_SHARING_VIOLATION, windows.ERROR_ACCESS_DENIED}
