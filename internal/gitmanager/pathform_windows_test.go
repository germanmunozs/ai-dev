package gitmanager

import (
	"bytes"
	"errors"
	"testing"
)

// T098 (Feature 020, research-git.md G-01): Git runs on Windows only with
// paths in its form, an upper-case drive letter, a colon and forward slashes.
func TestIsHostAbsolutePathWindows(t *testing.T) {
	for path, want := range map[string]bool{
		"C:/":              true,
		"C:/Users/u":       true,
		"Z:/a b/c":         true,
		"":                 false,
		"C:":               false,
		"c:/Users/u":       false,
		`C:\Users\u`:       false,
		"C:Users":          false,
		"/Users/u":         false,
		`\Users\u`:         false,
		"//server/share/x": false,
		`\\server\share\x`: false,
		`\\?\C:\x`:         false,
		"//?/C:/x":         false,
		`\\.\pipe\x`:       false,
		"1:/x":             false,
		"CC:/x":            false,
		"C:/a\x00b":        false,
		"\xc3:/x":          false,
	} {
		if got := IsHostAbsolutePath([]byte(path)); got != want {
			t.Errorf("IsHostAbsolutePath(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestAbsoluteWindowsBase(t *testing.T) {
	for in, want := range map[string]string{
		`C:\Users\u\AppData\Local`: "C:/Users/u/AppData/Local",
		"c:/Users/u/":              "C:/Users/u",
		`C:\`:                      "C:/",
		"C:/":                      "C:/",
		`C:/a\b`:                   "C:/a/b",
		`D:\a b\ü`:                 "D:/a b/ü",
	} {
		got, err := absoluteWindowsBase([]byte(in))
		if err != nil || string(got) != want {
			t.Errorf("absoluteWindowsBase(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{
		`\\server\share\x`,
		"//server/share",
		`\\?\C:\x`,
		`\\.\pipe\x`,
		"C:x",
		"C:",
		"/x",
		`\x`,
		"x",
		"C:/a/../b",
		"C:/a/./b",
		"C:/a//b",
		`C:\a\\b`,
		"C:/CON/x",
		"C:/a/nul.txt",
		"C:/a:b",
		"C:/name./x",
		"C:/name /x",
		"C:/a*b",
		"C:/a\x00b",
		"C:/a\x01b",
		"C:/\xff",
	} {
		_, err := absoluteWindowsBase([]byte(in))
		var rootErr *StateRootError
		if !errors.As(err, &rootErr) || rootErr.Reason != ReasonAuditUnavailable {
			t.Errorf("absoluteWindowsBase(%q) = %v, want an %s refusal", in, err, ReasonAuditUnavailable)
		}
	}
}

func enableWindowsGit(t *testing.T) {
	t.Helper()
	previous := windowsGitEnabled
	windowsGitEnabled = true
	t.Cleanup(func() { windowsGitEnabled = previous })
}

func TestResolveStateRootWindows(t *testing.T) {
	env := func(values map[string]string) func(string) (string, bool) {
		return func(name string) (string, bool) { v, ok := values[name]; return v, ok }
	}
	local := map[string]string{"LOCALAPPDATA": `C:\Users\u\AppData\Local`, "HOME": "/home/u", "XDG_STATE_HOME": "/state"}

	// The T082 refusal stays until T092.
	_, err := ResolveStateRoot("windows", env(local))
	var rootErr *StateRootError
	if !errors.As(err, &rootErr) || rootErr.Reason != ReasonPlatformUnsupported || rootErr.Detail != WindowsDeferral {
		t.Fatalf("without windowsGitEnabled: %v, want the deferral", err)
	}

	enableWindowsGit(t)
	root, err := ResolveStateRoot("windows", env(local))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(root.Bytes()), "C:/Users/u/AppData/Local/ai-dev/state/git"; got != want {
		t.Fatalf("state root = %q, want %q", got, want)
	}
	for name, values := range map[string]map[string]string{
		"unset":    {"HOME": "/home/u"},
		"empty":    {"LOCALAPPDATA": ""},
		"relative": {"LOCALAPPDATA": `AppData\Local`},
		"rooted":   {"LOCALAPPDATA": `\Users\u\AppData\Local`},
		"unc":      {"LOCALAPPDATA": `\\server\share\Local`},
		"dotdot":   {"LOCALAPPDATA": `C:\Users\u\..\v`},
		"device":   {"LOCALAPPDATA": `C:\Users\u\CON`},
	} {
		_, err := ResolveStateRoot("windows", env(values))
		if !errors.As(err, &rootErr) || rootErr.Reason != ReasonAuditUnavailable {
			t.Errorf("%s: %v, want an %s refusal", name, err, ReasonAuditUnavailable)
		}
	}
}

func TestEnvironmentProfileWindows(t *testing.T) {
	root := NewObservedPath([]byte("C:/Users/u/AppData/Local/ai-dev/state/git"))
	profile, err := NewEnvironmentProfile(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"HOME=C:/Users/u/AppData/Local/ai-dev/state/git/" + EnvironmentHomeLeaf,
		"XDG_CONFIG_HOME=C:/Users/u/AppData/Local/ai-dev/state/git/" + EnvironmentXDGLeaf,
	}
	if got := profile.GitEnvironmentEntries(); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("entries = %q, want %q", got, want)
	}
	for _, bad := range []string{
		`C:\Users\u\AppData\Local\ai-dev\state\git`,
		"C:/Users/u/AppData/Local/ai-dev/state/git/",
		"c:/Users/u/state/git",
		"//server/share/git",
	} {
		if _, err := NewEnvironmentProfile(NewObservedPath([]byte(bad))); err == nil {
			t.Errorf("NewEnvironmentProfile(%q) accepted", bad)
		}
	}
	if !bytes.HasPrefix(profile.Home.Bytes(), root.Bytes()) {
		t.Fatalf("home %q outside the root", profile.Home.Bytes())
	}
}
