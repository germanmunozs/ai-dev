package gitmanager

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// An allowlisted file on NTFS is one literal regular file beneath the root,
// spelled as stored, with its file ID, size and last write time as the
// metadata identity.
func TestReadLiteralFileWindows(t *testing.T) {
	root := physicalTempDir(t)
	writeTestFile(t, filepath.FromSlash(root+"/sub/File.txt"), []byte("content"))
	content, err := readLiteralFile([]byte(root), "sub/File.txt", 1024)
	named, namedErr := lstatFile(root + "/sub/File.txt")
	if err != nil || namedErr != nil || string(content.Data) != "content" || content.Identity.DeviceDecimal != named.Volume ||
		content.Identity.InodeDecimal != named.ID || content.Identity.Size != 7 || !content.Identity.Mode.IsRegular() {
		t.Fatalf("content %+v %v (%+v %v)", content, err, named, namedErr)
	}
	var limit *LimitError
	if _, err := readLiteralFile([]byte(root), "sub/File.txt", 3); !errors.As(err, &limit) {
		t.Fatalf("over the limit: %v", err)
	}
	makeJunction(t, root+"/linked", root+"/sub")
	if err := os.Symlink(filepath.FromSlash(root+"/sub/File.txt"), filepath.FromSlash(root+"/link.txt")); err != nil {
		t.Fatalf("symlink (the Windows CI runners run elevated): %v", err)
	}
	for _, rel := range []string{"SUB/File.txt", "sub/file.txt", "linked/File.txt", "link.txt", "sub", "sub/missing"} {
		if _, err := readLiteralFile([]byte(root), rel, 1024); !errors.Is(err, errLiteralFile) {
			t.Errorf("%s: %v, want errLiteralFile", rel, err)
		}
	}
}
