package gitmanager

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A source on NTFS is read as Git reads it, with its file ID as physical
// identity; anything that is not one regular file at an absolute path in
// Git's form is never read as empty.
func TestReadSourceWindows(t *testing.T) {
	dir := physicalTempDir(t)
	file := dir + "/config"
	writeTestFile(t, filepath.FromSlash(file), []byte("[core]\n"))
	source := readSource("global", []byte(file), 0, nil)
	named, err := lstatFile(file)
	if err != nil || source.identity.ReadState != SourceReadRead || string(source.data) != "[core]\n" ||
		source.identity.PhysicalIdentityDigest != sourceIdentityDigest(named.Volume, named.ID) {
		t.Fatalf("source %+v %q (%+v %v)", source.identity, source.data, named, err)
	}
	for path, want := range map[string]SourceReadState{
		dir + "/missing":                    SourceReadAbsent,
		dir + "/missing/config":             SourceReadAbsent,
		dir:                                 SourceReadAmbiguous,
		"config":                            SourceReadAmbiguous,
		strings.ToLower(dir[:1]) + file[1:]: SourceReadAmbiguous,
		strings.ReplaceAll(file, "/", `\`):  SourceReadAmbiguous,
	} {
		if got := readSource("global", []byte(path), 0, nil).identity.ReadState; got != want {
			t.Errorf("%s: %s, want %s", path, got, want)
		}
	}
	link := dir + "/link"
	if err := os.Symlink(filepath.FromSlash(file), filepath.FromSlash(link)); err != nil {
		t.Fatalf("symlink (the Windows CI runners run elevated): %v", err)
	}
	if got := readSource("global", []byte(link), 0, nil).identity.ReadState; got != SourceReadRead {
		t.Errorf("a global source through a symbolic link: %s, want read", got)
	}
	if got := readTreeSource("tree", []byte(link), 0, nil).identity.ReadState; got != SourceReadAmbiguous {
		t.Errorf("an in-tree symbolic link: %s, want ambiguous", got)
	}
}
