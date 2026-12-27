package winfs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// FinalPath resolves a junction, an 8.3 spelling and a case variant to the
// stored long path on its drive.
func TestFinalPath(t *testing.T) {
	dir := t.TempDir()
	long := filepath.Join(dir, "Long Directory Name")
	if err := os.Mkdir(long, 0o700); err != nil {
		t.Fatal(err)
	}
	want := finalPathOf(t, long)
	if !strings.HasSuffix(want, `\Long Directory Name`) || want[1] != ':' {
		t.Fatalf("final path %q", want)
	}
	link := filepath.Join(dir, "link")
	junction(t, link, long)
	short := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetShortPathName(windows.StringToUTF16Ptr(long), &short[0], uint32(len(short)))
	if err != nil {
		t.Fatal(err)
	}
	for _, alias := range []string{link, strings.ToUpper(long), windows.UTF16ToString(short[:n])} {
		if got := finalPathOf(t, alias); got != want {
			t.Errorf("%s: %q, want %q", alias, got, want)
		}
	}
}

func finalPathOf(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	final, err := FinalPath(f)
	if err != nil {
		t.Fatal(err)
	}
	return final
}

// OpenEntry opens a junction itself, and Owner reads its owner, which the
// current process accepts (CurrentOwners).
func TestOpenEntryOwner(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link")
	junction(t, link, dir)
	entry, err := OpenEntry(link)
	if err != nil {
		t.Fatal(err)
	}
	defer entry.Close()
	if reparse, err := IsReparseFile(entry); err != nil || !reparse {
		t.Fatalf("OpenEntry followed the junction: %v %v", reparse, err)
	}
	owner, err := Owner(entry)
	if err != nil {
		t.Fatal(err)
	}
	owners, err := CurrentOwners()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, sid := range owners {
		found = found || sid == owner
	}
	if !found {
		t.Fatalf("owner %s not in %q", owner, owners)
	}
	elevated := windows.GetCurrentProcessToken().IsElevated()
	if (len(owners) == 2) != elevated {
		t.Fatalf("elevated %v, owners %q", elevated, owners)
	}
}
