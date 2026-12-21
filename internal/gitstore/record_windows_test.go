package gitstore

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// ensurePrivateDirectory on Windows: a fresh directory inherits the state
// root's owner-only DACL; an existing one must be a real directory, not a
// reparse point, owned by this user.
func TestEnsurePrivateDirectoryWindows(t *testing.T) {
	base := privateTempDir(t)
	root, err := os.OpenRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := ensurePrivateDirectory(root, "fresh"); err != nil {
		t.Fatal(err)
	}
	if err := ensurePrivateDirectory(root, "fresh"); err != nil {
		t.Fatalf("existing private directory refused: %v", err)
	}
	if err := os.Symlink(filepath.FromSlash(base+"/fresh"), filepath.FromSlash(base+"/linked")); err != nil {
		t.Fatalf("symlink (the Windows CI runners run elevated): %v", err)
	}
	makeJunction(t, base+"/junction", base+"/fresh")
	if err := os.WriteFile(filepath.FromSlash(base+"/file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.FromSlash(base+"/foreign"), 0o700); err != nil {
		t.Fatal(err)
	}
	setOwner(t, base+"/foreign", windows.WinLocalServiceSid)
	for _, name := range []string{"linked", "junction", "file", "foreign"} {
		if err := ensurePrivateDirectory(root, name); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

// G-05.3–4: a record held open by another program without delete sharing
// delays a replacement for the bounded rename retry, which then fails and
// leaves the record as it was; once the holder is gone it succeeds.
func TestReplaceAHeldRecordWindows(t *testing.T) {
	r, dir, _ := newTestRecords(t)
	if _, err := r.publish("records", "auth.json", []byte("v1")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "auth.json")
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(path), windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	next := func([]byte) ([]byte, error) { return []byte("v2"), nil }
	err = r.replace("records", "auth.json", next)
	windows.CloseHandle(h)
	if err == nil {
		t.Fatal("a held record was replaced")
	}
	if data, _ := os.ReadFile(path); string(data) != "v1" {
		t.Fatalf("the held record is %q", data)
	}
	if err := r.replace("records", "auth.json", next); err != nil {
		t.Fatalf("replace once released: %v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "v2" {
		t.Fatalf("record %q", data)
	}
}
