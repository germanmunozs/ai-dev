package gitmanager

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The project configuration on NTFS: .ai-dev is created once; config.json
// is published by a hard link from a temporary owned by its file ID, never
// over an existing file, and never through a reparse point.
func TestProjectConfigWindows(t *testing.T) {
	root := physicalTempDir(t)
	if err := createConfigDirectory(osFiles, root); err != nil {
		t.Fatal(err)
	}
	if err := createConfigDirectory(osFiles, root); err == nil {
		t.Fatal(".ai-dev was created twice")
	}
	var temporary *configTemporary
	own := func(c *configTemporary) error { temporary = c; return nil }
	data := []byte(`{"project":"x"}` + "\n")
	if err := writeProjectConfig(osFiles, root, data, newFakeRandomSource(make([]byte, 16)), own); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.FromSlash(root + "/.ai-dev/config.json")); string(got) != string(data) {
		t.Fatalf("config.json %q", got)
	}
	if temporary == nil || !temporary.published || temporary.identity.ID == "" {
		t.Fatalf("temporary %+v", temporary)
	}
	if _, err := os.Lstat(filepath.FromSlash(temporary.path)); !os.IsNotExist(err) {
		t.Fatal("the temporary remains")
	}

	// An existing config.json is never overwritten; the owned temporary is
	// left to the audited release, which removes it.
	err := writeProjectConfig(osFiles, root, []byte("other\n"), newFakeRandomSource(append([]byte{1}, make([]byte, 15)...)), own)
	if !errors.Is(err, errConfigExists) {
		t.Fatalf("write over an existing config.json: %v", err)
	}
	if got, _ := os.ReadFile(filepath.FromSlash(root + "/.ai-dev/config.json")); string(got) != string(data) {
		t.Fatalf("config.json overwritten: %q", got)
	}
	if named, err := lstatFile(temporary.path); err != nil || !sameInode(named, temporary.identity) {
		t.Fatalf("the temporary is not the owned file: %+v %v", named, err)
	}
	if err := temporary.release(context.Background()); err != nil {
		t.Fatalf("release: %v", err)
	}
	if _, err := os.Lstat(filepath.FromSlash(temporary.path)); !os.IsNotExist(err) {
		t.Fatal("the released temporary remains")
	}

	// .ai-dev as a junction is not the directory the write checks.
	other := physicalTempDir(t)
	makeJunction(t, other+"/.ai-dev", root+"/.ai-dev")
	if err := writeProjectConfig(osFiles, other, data, newFakeRandomSource(make([]byte, 16)), own); !errors.Is(err, errLiteralFile) {
		t.Fatalf("write through a junction: %v", err)
	}
}
