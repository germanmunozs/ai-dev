package winfs

import (
	"os"
	"path/filepath"
	"testing"
)

// T100 (Feature 020, research-git.md G-01.3): a file's identity is its
// volume serial number and 128-bit file ID, as decimal strings; a hard link
// shares it, a copy with the same bytes does not.
func TestFileIdentity(t *testing.T) {
	dir := t.TempDir()
	a, b, link := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "link")
	for _, path := range []string{a, b} {
		if err := os.WriteFile(path, []byte("same"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Link(a, link); err != nil {
		t.Fatal(err)
	}
	identity := func(path string) (string, string) {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		volume, id, err := FileIdentity(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, value := range []string{volume, id} {
			if value == "" || (value[0] == '0' && value != "0") {
				t.Fatalf("%s: identity %q is not a canonical decimal", path, value)
			}
			for _, c := range value {
				if c < '0' || c > '9' {
					t.Fatalf("%s: identity %q is not decimal", path, value)
				}
			}
		}
		return volume, id
	}
	va, ia := identity(a)
	vb, ib := identity(b)
	vl, il := identity(link)
	if va != vb || va != vl {
		t.Fatalf("one directory, several volumes: %s %s %s", va, vb, vl)
	}
	if ia == ib {
		t.Fatal("two files share a file ID")
	}
	if ia != il {
		t.Fatalf("a hard link has another file ID: %s, %s", ia, il)
	}
}
