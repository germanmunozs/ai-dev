package planoutput

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// T097: a plan file named as NTFS would not store it is refused before
// anything is created.
func TestWriteRefusesWindowsNames(t *testing.T) {
	outside := physicalTempDir(t)
	for _, name := range []string{"CON", "con.json", "plan.", "plan.json ", "spec.md:x", "a|b.json"} {
		_, rejection := Write(Request{Path: filepath.Join(outside, name), CheckPath: okPath, CheckParent: okParent, CheckName: winfs.ValidName}, []byte("plan\n"))
		expect(t, rejection, ReasonUnsafeOutputPath)
		if rejection.Code != "invalid_name" {
			t.Errorf("%q: code %q", name, rejection.Code)
		}
	}
	if names := entries(t, outside); len(names) != 1 {
		t.Fatalf("refusal created a file: %v", names)
	}
	// Without the rule, nothing is written either.
	_, rejection := Write(Request{Path: filepath.Join(outside, "plan.json"), CheckPath: okPath, CheckParent: okParent}, []byte("plan\n"))
	expect(t, rejection, ReasonUnsafeOutputPath)
}

// An area named in another letter case, or with the other separator, is
// still the area.
func TestInsideAreaFold(t *testing.T) {
	for _, c := range []struct {
		path, area string
		inside     bool
	}{
		{`C:\Work\Proj`, `C:\work\proj`, true},
		{`C:\Work\Proj\sub`, `c:\work\PROJ`, true},
		{`C:\Work\Proj2`, `C:\Work\Proj`, false},
		{`C:\Work`, `C:\Work\Proj`, false},
		{`C:\`, `C:\`, true},
		{`C:\x`, `C:\`, true},
	} {
		if got := insideAreaFold(c.path, c.area); got != c.inside {
			t.Errorf("insideAreaFold(%q, %q) = %v", c.path, c.area, got)
		}
	}
}

// A relative destination is resolved against the working directory.
func TestWriteRelativeOnWindows(t *testing.T) {
	outside := physicalTempDir(t)
	_, rejection := Write(Request{Path: `sub\plan.json`, WorkingDir: outside, CheckPath: okPath, CheckParent: okParent, CheckName: winfs.ValidName}, []byte("x"))
	expect(t, rejection, ReasonUnsafeOutputPath) // sub does not exist
	if err := os.Mkdir(filepath.Join(outside, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	written, rejection := Write(Request{Path: `sub\plan.json`, WorkingDir: outside, CheckPath: okPath, CheckParent: okParent, CheckName: winfs.ValidName}, []byte("x"))
	if rejection != nil || written != filepath.Join(outside, "sub", "plan.json") {
		t.Fatalf("%q %+v", written, rejection)
	}
}
