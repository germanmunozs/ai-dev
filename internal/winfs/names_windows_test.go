package winfs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// F020-FR-005, research R-08, data-model "Path Name Rules".
func TestValidName(t *testing.T) {
	for _, name := range []string{"CON", "con", "nul.txt", "COM1", "COM¹", "LPT9.md", "aux .md", "spec.", "plan ", "spec.md:hidden",
		"COM0", "lpt0.txt", "CONIN$", "conout$",
		"a<b", "a>b", "a:b", `a"b`, "a/b", `a\b`, "a|b", "a?b", "a*b", "a\x00b", "a\x1bb", "a\nb", "", ".", "..",
		"\xa8", "\xc3", "spec\xff.md"} {
		if err := ValidName(name); reasonOf(err) != "invalid_name" {
			t.Errorf("ValidName(%q) = %v, want invalid_name", name, err)
		}
	}
	for _, name := range []string{"001-feature", "spec.md", "ñandú.md", "CONSOLE", "com10", "nul-not", ".ai-dev", "a b"} {
		if err := ValidName(name); err != nil {
			t.Errorf("ValidName(%q) = %v", name, err)
		}
	}
}

func TestIsReparsePoint(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	sub := filepath.Join(dir, "sub")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	junction(t, filepath.Join(dir, "junction"), sub)
	if err := os.Symlink(sub, filepath.Join(dir, "dirlink")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, filepath.Join(dir, "filelink")); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"file": false, "sub": false, "junction": true, "dirlink": true, "filelink": true} {
		got, err := IsReparsePoint(filepath.Join(dir, name))
		if err != nil || got != want {
			t.Errorf("%s: %v, %v; want %v", name, got, err, want)
		}
	}
}

func TestSameFile(t *testing.T) {
	dir := t.TempDir()
	long := filepath.Join(dir, "LongFileName-Spec.md")
	other := filepath.Join(dir, "other.md")
	for _, f := range []string{long, other} {
		if err := os.WriteFile(f, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	short := make([]uint16, windows.MAX_PATH)
	n, err := windows.GetShortPathName(windows.StringToUTF16Ptr(long), &short[0], uint32(len(short)))
	if err != nil {
		t.Fatal(err)
	}
	shortName := windows.UTF16ToString(short[:n])
	if shortName == long {
		t.Logf("8.3 names are disabled on this volume; the short-name case is the long name")
	}
	for _, alias := range []string{long, strings.ToUpper(long), strings.ToLower(long), shortName} {
		if same, err := SameFile(long, alias); err != nil || !same {
			t.Errorf("SameFile(%s, %s) = %v, %v", long, alias, same, err)
		}
	}
	if same, err := SameFile(long, other); err != nil || same {
		t.Errorf("SameFile of two files = %v, %v", same, err)
	}
}

// FuzzWindowsName: a name ValidName accepts is stored and listed with
// exactly its spelling.
func FuzzWindowsName(f *testing.F) {
	for _, seed := range []string{"spec.md", "CON", "a:b", "x.", "ñ", "com10.txt"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		if ValidName(name) != nil || len(name) > 200 {
			return
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			return // a name NTFS cannot store at all is not an alias
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].Name() != name {
			t.Fatalf("ValidName accepted %q, stored as %v", name, entries)
		}
	})
}
