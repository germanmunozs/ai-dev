package gitmanager

import (
	"encoding/binary"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"unicode/utf16"

	"github.com/germanmunozs/ai-dev/internal/winfs"
	"golang.org/x/sys/windows"
)

// physicalTempDir is a new temporary directory in Git's form with its
// stored spelling, so tests compare paths with what ResolveProjectRoot and
// locateRepository report (the runner's %TEMP% has an 8.3 component).
func physicalTempDir(t *testing.T) string {
	t.Helper()
	dir, err := physicalPath(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// makeJunction makes link a directory junction to target, as mklink /J
// does: a mount point reparse point, which needs no privilege.
func makeJunction(t *testing.T, link, target string) {
	t.Helper()
	if err := os.Mkdir(link, 0o755); err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(link), windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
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

// setOwner changes the owner of path, as icacls /setowner does; an owner
// other than the caller needs SeRestorePrivilege, which the elevated
// runner holds.
func setOwner(t *testing.T, path string, owner *windows.SID) {
	t.Helper()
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

func wellKnownSID(t *testing.T, kind windows.WELL_KNOWN_SID_TYPE) *windows.SID {
	t.Helper()
	sid, err := windows.CreateWellKnownSid(kind)
	if err != nil {
		t.Fatal(err)
	}
	return sid
}

func shortPath(t *testing.T, long string) string {
	t.Helper()
	buffer := make([]uint16, windows.MAX_LONG_PATH)
	n, err := syscall.GetShortPathName(windows.StringToUTF16Ptr(filepath.FromSlash(long)), &buffer[0], uint32(len(buffer)))
	if err != nil || n == 0 {
		t.Fatalf("short name of %s: %v", long, err)
	}
	return syscall.UTF16ToString(buffer[:n])
}

// The project root is the physical directory in Git's form, with its
// volume serial and file ID; a relative request resolves against the
// working directory; a case-variant, 8.3 or junction spelling is an alias
// of the same root.
func TestResolveProjectRootWindows(t *testing.T) {
	base := physicalTempDir(t)
	root := base + "/Long Project Name"
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	resolved, err := ResolveProjectRoot(filepath.FromSlash(root), `C:\`)
	if err != nil {
		t.Fatal(err)
	}
	if string(resolved.Identity.ReversiblePathBytes()) != root || resolved.Aliased {
		t.Fatalf("root %q aliased %v", resolved.Identity.ReversiblePathBytes(), resolved.Aliased)
	}
	identity, err := lstatIdentity(root)
	if err != nil || resolved.Identity.DeviceDecimal() != identity.DeviceDecimal || resolved.Identity.InodeDecimal() != identity.InodeDecimal {
		t.Fatalf("identity %s:%s, lstat %+v %v", resolved.Identity.DeviceDecimal(), resolved.Identity.InodeDecimal(), identity, err)
	}

	short := shortPath(t, root)
	aliases := map[string][2]string{
		"relative":        {"Long Project Name", filepath.FromSlash(base)},
		"forward slashes": {root, `C:\`},
		"case variant":    {strings.ToUpper(filepath.FromSlash(root)), `C:\`},
		"8.3":             {short, `C:\`},
	}
	junction := base + "/through-junction"
	makeJunction(t, junction, root)
	aliases["junction"] = [2]string{filepath.FromSlash(junction), `C:\`}
	for name, request := range aliases {
		t.Run(name, func(t *testing.T) {
			if name == "8.3" && strings.EqualFold(short, filepath.FromSlash(root)) {
				t.Skip("ntfs-name: 8.3 names are disabled on this volume")
			}
			got, err := ResolveProjectRoot(request[0], request[1])
			if err != nil {
				t.Fatal(err)
			}
			if string(got.Identity.ReversiblePathBytes()) != root || got.Identity.Digest() != resolved.Identity.Digest() {
				t.Fatalf("%q resolved to %q", request[0], got.Identity.ReversiblePathBytes())
			}
			wantAlias := name != "relative" && name != "forward slashes"
			if got.Aliased != wantAlias {
				t.Fatalf("%q: aliased %v, want %v", request[0], got.Aliased, wantAlias)
			}
		})
	}
	for _, request := range []string{"", "a\x00b", base + "/missing", base + "/Long Project Name/file"} {
		if request == base+"/Long Project Name/file" {
			writeTestFile(t, filepath.FromSlash(request), nil)
		}
		if _, err := ResolveProjectRoot(request, `C:\`); err == nil {
			t.Errorf("%q resolved", request)
		}
	}
	if _, err := ResolveProjectRoot("relative", "not-absolute"); err == nil {
		t.Error("a relative request against a relative working directory resolved")
	}
}

// G-04.1: the user's SID and, when elevated with Administrators enabled,
// BUILTIN\Administrators are accepted owners; LOCAL SERVICE is dubious
// ownership, reported and never repaired.
func TestOwnershipWindows(t *testing.T) {
	owners := currentOwners()
	admins := wellKnownSID(t, windows.WinBuiltinAdministratorsSid)
	token := windows.GetCurrentProcessToken()
	me, err := token.GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	if len(owners) == 0 || owners[0] != OwnerIdentity(me.User.Sid.String()) {
		t.Fatalf("current owners %q, user %s", owners, me.User.Sid)
	}
	elevated := token.IsElevated()
	if slices.Contains(owners, OwnerIdentity(admins.String())) != elevated {
		t.Fatalf("elevated %v, owners %q", elevated, owners)
	}
	for _, test := range []struct {
		name  string
		owner *windows.SID
		ok    bool
	}{
		{"user", me.User.Sid, true},
		{"Administrators", admins, elevated},
		{"LOCAL SERVICE", wellKnownSID(t, windows.WinLocalServiceSid), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := physicalTempDir(t)
			if observation := runIsolatedGit(t, hostGits(t)[0], root, hostileGitSentinels{}, "", nil, "init", "-q", "--", root); observation.err != nil {
				t.Fatalf("init: %v: %s", observation.err, observation.output)
			}
			setOwner(t, root, test.owner)
			setOwner(t, root+"/.git", test.owner)
			resolved, err := ResolveProjectRoot(root, `C:\`)
			if err != nil {
				t.Fatal(err)
			}
			if resolved.Owner != OwnerIdentity(test.owner.String()) || resolved.OwnedByCurrentUser != test.ok {
				t.Fatalf("owner %s owned %v", resolved.Owner, resolved.OwnedByCurrentUser)
			}
			s := &inspection{root: root}
			s.location = locateRepository([]byte(root))
			s.checkOwnership(resolved)
			dubious := 0
			for _, incompatibility := range s.incompatibilities {
				if incompatibility.Reason == ReasonDubiousOwnership {
					dubious++
				}
			}
			if want := map[bool]int{true: 0, false: 2}[test.ok]; dubious != want {
				t.Fatalf("dubious ownership %d times, want %d: %v", dubious, want, s.incompatibilities)
			}
			for _, path := range []string{root, root + "/.git"} {
				if owner, err := fileOwner(path); err != nil || owner != OwnerIdentity(test.owner.String()) {
					t.Fatalf("%s owner %s after the inspection: %v", path, owner, err)
				}
			}
		})
	}
}

// 008's repository kinds on NTFS, from the filesystem alone: absent,
// normal, nested, ancestor, a linked worktree and a submodule, whose .git
// files hold gitdir: C:/…, and a .git that is a junction or a symbolic
// link, which 008 refuses as it refuses a symlink.
func TestLocateRepositoryWindows(t *testing.T) {
	git := hostGits(t)[0]
	run := func(dir string, args ...string) {
		t.Helper()
		if observation := runIsolatedGit(t, git, dir, hostileGitSentinels{}, "", gitIdentityEnvironment(), args...); observation.err != nil {
			t.Fatalf("git %q: %v: %s", args, observation.err, observation.output)
		}
	}
	base := physicalTempDir(t)
	if location := locateRepository([]byte(base)); location.Kind != RepositoryKindAbsent {
		t.Fatalf("empty directory: %+v", location)
	}

	outer := base + "/outer"
	run(base, "init", "-q", "--", outer)
	if location := locateRepository([]byte(outer)); location.Kind != RepositoryKindNormal || string(location.GitDir) != outer+"/.git" {
		t.Fatalf("normal: %+v", location)
	}
	inner := outer + "/inner"
	if err := os.Mkdir(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	if location := locateRepository([]byte(inner)); location.Kind != RepositoryKindAncestor || string(location.GitDir) != outer+"/.git" {
		t.Fatalf("ancestor: %+v", location)
	}
	run(inner, "init", "-q", "--", inner)
	if location := locateRepository([]byte(inner)); location.Kind != RepositoryKindNested {
		t.Fatalf("nested: %+v", location)
	}

	run(outer, "commit", "-q", "--allow-empty", "-m", "initial")
	worktree := base + "/worktree"
	run(outer, "worktree", "add", "-q", "-b", "side", worktree)
	pointer, err := os.ReadFile(filepath.FromSlash(worktree + "/.git"))
	if err != nil || !strings.HasPrefix(string(pointer), "gitdir: ") {
		t.Fatalf(".git file %q: %v", pointer, err)
	}
	location := locateRepository([]byte(worktree))
	if location.Kind != RepositoryKindLinkedWorktree || string(location.CommonDir) != outer+"/.git" || string(location.GitDir) != outer+"/.git/worktrees/worktree" {
		t.Fatalf("linked worktree: %+v", location)
	}

	super := base + "/super"
	run(base, "init", "-q", "--", super)
	module := super + "/.git/modules/sub"
	run(base, "init", "-q", "--bare", "--", module)
	sub := super + "/sub"
	writeTestFile(t, filepath.FromSlash(sub+"/.git"), []byte("gitdir: "+module+"\n"))
	if location := locateRepository([]byte(sub)); location.Kind != RepositoryKindSubmodule || string(location.GitDir) != module {
		t.Fatalf("submodule: %+v", location)
	}
	writeTestFile(t, filepath.FromSlash(sub+"/.git"), []byte("gitdir: ../.git/modules/sub\n"))
	if location := locateRepository([]byte(sub)); location.Kind != RepositoryKindSubmodule || string(location.GitDir) != module {
		t.Fatalf("relative gitdir: %+v", location)
	}

	for name, link := range map[string]func(t *testing.T, link, target string){
		"junction": makeJunction,
		"symbolic link": func(t *testing.T, link, target string) {
			if err := os.Symlink(filepath.FromSlash(target), filepath.FromSlash(link)); err != nil {
				t.Fatalf("symlink (the Windows CI runners run elevated): %v", err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			project := base + "/" + strings.ReplaceAll(name, " ", "-")
			if err := os.Mkdir(project, 0o755); err != nil {
				t.Fatal(err)
			}
			link(t, project+"/.git", outer+"/.git")
			if location := locateRepository([]byte(project)); location.Kind != RepositoryKindAmbiguous {
				t.Fatalf(".git as a %s: %+v", name, location)
			}
		})
	}
}

func TestParentDirectory(t *testing.T) {
	for path, want := range map[string]string{"C:/a/b": "C:/a", "C:/a": "C:/", "C:/": "C:/"} {
		if got := parentDirectory(path); got != want {
			t.Errorf("%s: %s, want %s", path, got, want)
		}
	}
}

// statIdentity is the volume serial number and file ID of path, following
// a final reparse point as syscall.Stat does on POSIX.
func statIdentity(t *testing.T, path string) (string, string) {
	t.Helper()
	f, err := os.Open(filepath.FromSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	volume, id, err := winfs.FileIdentity(f)
	if err != nil {
		t.Fatal(err)
	}
	return volume, id
}

// makeFifo is unreachable on Windows: NTFS has no named pipes in the file
// system, and the FIFO cases skip there.
func makeFifo(t *testing.T, _ string) { t.Helper(); t.Fatal("NTFS has no FIFO") }

// setUmask does nothing: Windows has no umask.
func setUmask(int) int { return 0 }

// hasMode compares only the file type: permission bits have no meaning on
// Windows.
func hasMode(info os.FileInfo, want os.FileMode) bool { return info.Mode().Type() == want.Type() }

// hasPerm is always true: permission bits have no meaning on Windows.
func hasPerm(os.FileInfo, os.FileMode) bool { return true }

// platformIOFaults are Windows' own I/O errors the fault matrices inject
// besides EIO, ENOSPC and EDQUOT: what a handle held without delete
// sharing gives a rename or a removal (research-git.md G-05.3).
var platformIOFaults = []error{windows.ERROR_SHARING_VIOLATION, windows.ERROR_ACCESS_DENIED}

// T090 (research-git.md G-04.2, owner decision Q3): run as a local standard
// user, whom GitHub's elevated runners cannot measure, the only accepted
// owner is the user's own SID: a project the user created is owned, and
// one Administrators own is dubious ownership. The git-minimum-windows job
// runs it as that user, with the directory it prepared as the argument.
func TestOwnershipStandardUserWindows(t *testing.T) {
	args := flag.Args()
	if len(args) != 1 {
		t.Skip("tool-missing: runs only as the local standard user of the git-minimum-windows CI job, which passes its directory")
	}
	root := filepath.ToSlash(args[0])
	token := windows.GetCurrentProcessToken()
	me, err := token.GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	if token.IsElevated() {
		t.Fatal("the process is elevated, not a standard user")
	}
	if owners := currentOwners(); !slices.Equal(owners, []OwnerIdentity{OwnerIdentity(me.User.Sid.String())}) {
		t.Fatalf("current owners %q, want only %s", owners, me.User.Sid)
	}
	own := root + "/own-project"
	if err := os.MkdirAll(filepath.FromSlash(own), 0o755); err != nil {
		t.Fatal(err)
	}
	resolved, err := ResolveProjectRoot(own, `C:\`)
	if err != nil {
		t.Fatal(err)
	}
	if !resolved.OwnedByCurrentUser || len(ownershipIncompatibilities(resolved.Owner, "", currentOwners(), false)) != 0 {
		t.Fatalf("the user's own project: owner %s owned %v", resolved.Owner, resolved.OwnedByCurrentUser)
	}
	admins := wellKnownSID(t, windows.WinBuiltinAdministratorsSid)
	foreign, err := ResolveProjectRoot(root+"/admin-owned", `C:\`)
	if err != nil {
		t.Fatal(err)
	}
	if foreign.Owner != OwnerIdentity(admins.String()) || foreign.OwnedByCurrentUser {
		t.Fatalf("the Administrators' project: owner %s owned %v", foreign.Owner, foreign.OwnedByCurrentUser)
	}
	found := ownershipIncompatibilities(foreign.Owner, "", currentOwners(), false)
	if len(found) != 1 || found[0].Reason != ReasonDubiousOwnership {
		t.Fatalf("the Administrators' project: %v, want dubious ownership", found)
	}
}
