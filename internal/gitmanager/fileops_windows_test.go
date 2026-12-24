package gitmanager

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// holdWithoutDeleteSharing opens path as os.Open, many scanners and
// indexers do: without delete sharing, so a rename over it or a removal
// fails until it is closed (research-git.md G-05).
func holdWithoutDeleteSharing(t *testing.T, path string) windows.Handle {
	t.Helper()
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(filepath.FromSlash(path)), windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// readNoFollow refuses a reparse point and identifies what it read; the
// dispatcher creates only exclusively, never through an existing entry.
func TestFileOpsWindows(t *testing.T) {
	dir := physicalTempDir(t)
	file := dir + "/file"
	writeTestFile(t, filepath.FromSlash(file), []byte("data"))
	data, identity, err := readNoFollow(file)
	named, namedErr := lstatFile(file)
	if err != nil || string(data) != "data" || namedErr != nil || !sameInode(identity, named) || !regularStat(identity) || identity.Size != 4 {
		t.Fatalf("read %q %+v %v; lstat %+v %v", data, identity, err, named, namedErr)
	}
	link := dir + "/link"
	if err := os.Symlink(filepath.FromSlash(file), filepath.FromSlash(link)); err != nil {
		t.Fatalf("symlink (the Windows CI runners run elevated): %v", err)
	}
	if _, _, err := readNoFollow(link); err == nil {
		t.Fatal("readNoFollow followed a symbolic link")
	}
	junction := dir + "/junction"
	makeJunction(t, junction, dir)
	if _, err := openWindowsFile(junction, os.O_RDONLY, 0); err == nil {
		t.Fatal("a directory junction was opened")
	}
	for _, existing := range []string{file, link, junction} {
		if created, err := osFiles.openFile(existing, os.O_WRONLY|os.O_CREATE|os.O_EXCL|noFollowFlags, 0o644); err == nil {
			created.Close()
			t.Fatalf("%s was created over an existing entry", existing)
		}
	}
	if _, err := osFiles.openFile(dir+"/new", os.O_WRONLY|os.O_CREATE, 0o644); !errors.Is(err, errNotExclusive) {
		t.Fatalf("a non-exclusive create: %v", err)
	}

	// A created file is renamed and removed while this attempt holds it.
	created, err := osFiles.openFile(dir+"/created", os.O_WRONLY|os.O_CREATE|os.O_EXCL|noFollowFlags, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer created.Close()
	if _, err := osFiles.write(created, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := osFiles.sync(created); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if err := osFiles.rename(dir+"/created", dir+"/renamed"); err != nil {
		t.Fatalf("rename of a held file: %v", err)
	}
	if err := osFiles.remove(dir + "/renamed"); err != nil {
		t.Fatalf("removal of a held file: %v", err)
	}
	// A directory cannot be flushed: the NTFS-journaled rename is the
	// commit, as in the gate store (R-04).
	if err := osFiles.syncDir(dir); err != nil {
		t.Fatalf("directory flush: %v", err)
	}

	// A rename over a target another program holds without delete sharing
	// waits briefly for it, then fails and leaves both files.
	writeTestFile(t, filepath.FromSlash(dir+"/source"), []byte("new"))
	writeTestFile(t, filepath.FromSlash(dir+"/target"), []byte("old"))
	held := holdWithoutDeleteSharing(t, dir+"/target")
	start := time.Now()
	err = osFiles.rename(dir+"/source", dir+"/target")
	windows.CloseHandle(held)
	if err == nil || time.Since(start) < time.Second {
		t.Fatalf("rename over a held target: %v after %s", err, time.Since(start))
	}
	if data, _ := os.ReadFile(filepath.FromSlash(dir + "/target")); string(data) != "old" {
		t.Fatalf("target %q", data)
	}
	if err := osFiles.rename(dir+"/source", dir+"/target"); err != nil {
		t.Fatalf("rename once released: %v", err)
	}
}
