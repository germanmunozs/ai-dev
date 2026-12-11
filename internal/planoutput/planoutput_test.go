//go:build (darwin && !ios) || (linux && !android) || windows

package planoutput

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func physicalTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func okParent(string) error { return nil }
func okPath([]byte) error   { return nil }
func okName(string) error   { return nil }
func expect(t *testing.T, rejection *Rejection, reason string) {
	t.Helper()
	if rejection == nil || rejection.Reason != reason {
		t.Fatalf("rejection %+v, want %s", rejection, reason)
	}
}

// entries lists every name under dir, so a refusal can be shown to create
// neither a destination nor a temporary file.
func entries(t *testing.T, dir string) []string {
	t.Helper()
	var names []string
	_ = filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
		if err == nil {
			names = append(names, path)
		}
		return nil
	})
	return names
}

func TestWrite(t *testing.T) {
	project := physicalTempDir(t)
	outside := physicalTempDir(t)
	req := Request{WorkingDir: outside, Prohibited: []string{project}, CheckPath: okPath, CheckParent: okParent, CheckName: okName}
	data := []byte("{\"plan\":1}\n")

	req.Path = "plan.json" // relative to the working directory
	written, rejection := Write(req, data)
	if rejection != nil || written != filepath.Join(outside, "plan.json") {
		t.Fatalf("write %q %+v", written, rejection)
	}
	info, err := os.Lstat(written)
	got, _ := os.ReadFile(written)
	// On Windows the file inherits its directory's access control list.
	if err != nil || (info.Mode().Perm() != 0o600 && runtime.GOOS != "windows") || !bytes.Equal(got, data) {
		t.Fatalf("output %v %v", info, err)
	}
	// Never overwritten.
	_, rejection = Write(req, []byte("other"))
	expect(t, rejection, ReasonOutputExists)
	if again, _ := os.ReadFile(written); !bytes.Equal(again, data) {
		t.Fatal("existing plan overwritten")
	}
	// A dangling symbolic link at the destination also exists.
	dangling := filepath.Join(outside, "dangling.json")
	if err := os.Symlink(filepath.Join(outside, "nowhere"), dangling); err != nil {
		t.Fatal(err)
	}
	req.Path = dangling
	_, rejection = Write(req, data)
	expect(t, rejection, ReasonOutputExists)

	// A sibling whose name only shares a prefix with an area is allowed.
	sibling := project + "2"
	if err := os.Mkdir(sibling, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(sibling) })
	req.Path = filepath.Join(sibling, "plan.json")
	if _, rejection := Write(req, data); rejection != nil {
		t.Fatalf("sibling refused: %+v", rejection)
	}
}

func TestWriteRefusesUnsafeDestinations(t *testing.T) {
	project := physicalTempDir(t)
	if err := os.MkdirAll(filepath.Join(project, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitDir := physicalTempDir(t)
	aliasDir := physicalTempDir(t)
	alias := filepath.Join(aliasDir, "project-alias")
	if err := os.Symlink(project, alias); err != nil {
		t.Fatal(err)
	}
	outside := physicalTempDir(t)
	base := Request{WorkingDir: "/", Prohibited: []string{project, gitDir}, CheckPath: okPath, CheckParent: okParent, CheckName: okName}
	data := []byte("plan\n")
	for name, path := range map[string]string{
		"project root":           filepath.Join(project, "plan.json"),
		"project subdirectory":   filepath.Join(project, "sub", "plan.json"),
		"git directory":          filepath.Join(gitDir, "plan.json"),
		"symlink to the project": filepath.Join(alias, "plan.json"),
		"directory name":         outside + "/",
		"dot":                    outside + "/.",
		"dot dot":                outside + "/..",
		"empty":                  "",
		"nul":                    outside + "/a\x00b",
		"unresolvable parent":    filepath.Join(outside, "missing", "plan.json"),
	} {
		before := entries(t, project)
		req := base
		req.Path = path
		_, rejection := Write(req, data)
		expect(t, rejection, ReasonUnsafeOutputPath)
		if after := entries(t, project); len(after) != len(before) {
			t.Fatalf("%s: refusal wrote into the project", name)
		}
	}
	for name, req := range map[string]Request{
		"relative with relative working directory": {Path: "plan.json", WorkingDir: "rel", CheckPath: okPath, CheckParent: okParent, CheckName: okName},
		"parent check fails":                       {Path: filepath.Join(outside, "plan.json"), CheckPath: okPath, CheckParent: func(string) error { return errors.New("tmpfs") }},
		"no parent check":                          {Path: filepath.Join(outside, "plan.json"), CheckPath: okPath},
		"path bounds":                              {Path: filepath.Join(outside, "plan.json"), CheckPath: func([]byte) error { return errors.New("long") }, CheckParent: okParent},
		"no path check":                            {Path: filepath.Join(outside, "plan.json"), CheckParent: okParent},
	} {
		_, rejection := Write(req, data)
		if rejection == nil || rejection.Reason != ReasonUnsafeOutputPath {
			t.Fatalf("%s: %+v", name, rejection)
		}
	}
	if names := entries(t, outside); len(names) != 1 {
		t.Fatalf("refusal created a file: %v", names)
	}
}

// A failure after creation removes only the file this call created.
func TestWritePartialFailure(t *testing.T) {
	outside := physicalTempDir(t)
	req := Request{Path: filepath.Join(outside, "plan.json"), CheckPath: okPath, CheckParent: okParent, CheckName: okName,
		WriteData: func(file *os.File, data []byte) error {
			_, _ = file.Write(data[:len(data)/2])
			return errors.New("disk full")
		}}
	_, rejection := Write(req, []byte("0123456789"))
	expect(t, rejection, ReasonOutputFailed)
	if _, err := os.Lstat(req.Path); !os.IsNotExist(err) {
		t.Fatal("partial plan file left behind")
	}
	if strings.Contains(rejection.Detail, outside) {
		t.Fatal("detail names the path")
	}
}

// 016 review M1: on a case-insensitive filesystem, a destination typed in
// another letter case is still inside the area it names.
func TestWriteRefusesAnAreaInAnotherLetterCase(t *testing.T) {
	base := physicalTempDir(t)
	project := filepath.Join(base, "Proj")
	if err := os.MkdirAll(filepath.Join(project, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(base, "PROJ")); err != nil {
		t.Skip("the filesystem is case-sensitive")
	}
	for _, path := range []string{filepath.Join(base, "proj", "plan.json"), filepath.Join(base, "PROJ", ".GIT", "plan.json")} {
		_, rejection := Write(Request{Path: path, WorkingDir: project, Prohibited: []string{project, filepath.Join(project, ".git")}, CheckPath: okPath, CheckParent: okParent, CheckName: okName}, []byte("plan\n"))
		expect(t, rejection, ReasonUnsafeOutputPath)
		if rejection.Code != "prohibited_area" {
			t.Errorf("%s: code %q", path, rejection.Code)
		}
	}
	if names := entries(t, project); len(names) != 2 {
		t.Fatalf("written: %v", names)
	}
}
