package gitprocess

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// T098 (Feature 020, research-git.md G-01): an invocation is built with a
// path in either of Git's forms; the runner starts Git on Windows only with
// Git for Windows' form, an upper-case drive letter, a colon and forward
// slashes.
func TestAbsolutePathWindows(t *testing.T) {
	for _, path := range []string{"C:/", "C:/Users/u/project", "D:/a b/ü", "/home/u"} {
		if err := absolutePath([]byte(path)); err != nil {
			t.Errorf("absolutePath(%q) = %v", path, err)
		}
	}
	for _, path := range []string{
		"", "C:", "C:x", "c:/x", `C:\x`, `\x`, `\\server\share`,
		`\\?\C:\x`, `\\.\pipe\x`, "C:/a\x00b",
	} {
		if err := absolutePath([]byte(path)); err == nil {
			t.Errorf("absolutePath(%q) accepted", path)
		}
	}
}

func TestValidateInvocationWindows(t *testing.T) {
	const root = "C:/Users/u/AppData/Local/ai-dev/state/git"
	max := gitmanager.LimitCapturedStreamBytes.Max()
	valid := func() gitmanager.GitInvocation {
		return gitmanager.GitInvocation{
			Executable: "C:/Program Files/Git/mingw64/bin/git.exe",
			Directory:  "C:/Users/u/project",
			Environment: []string{
				"HOME=" + root + "/" + gitmanager.EnvironmentHomeLeaf,
				"XDG_CONFIG_HOME=" + root + "/" + gitmanager.EnvironmentXDGLeaf,
			},
			StdoutLimit: max, StderrLimit: max,
		}
	}
	leaves, err := validateInvocation(valid())
	if err != nil {
		t.Fatal(err)
	}
	if len(leaves) != 2 || !strings.HasPrefix(leaves[0], root+"/") || !strings.HasPrefix(leaves[1], root+"/") {
		t.Fatalf("leaves = %q", leaves)
	}
	for name, mutate := range map[string]func(*gitmanager.GitInvocation){
		"backslash executable": func(v *gitmanager.GitInvocation) { v.Executable = `C:\Program Files\Git\mingw64\bin\git.exe` },
		"relative executable":  func(v *gitmanager.GitInvocation) { v.Executable = "git.exe" },
		"rooted executable":    func(v *gitmanager.GitInvocation) { v.Executable = "/mingw64/bin/git.exe" },
		"unc executable":       func(v *gitmanager.GitInvocation) { v.Executable = "//server/share/git.exe" },
		"backslash directory":  func(v *gitmanager.GitInvocation) { v.Directory = `C:\Users\u\project` },
		"drive-relative":       func(v *gitmanager.GitInvocation) { v.Directory = "C:project" },
		"lower-case drive":     func(v *gitmanager.GitInvocation) { v.Directory = "c:/Users/u/project" },
		"posix home":           func(v *gitmanager.GitInvocation) { v.Environment[0] = "HOME=/home/u" },
		"backslash xdg": func(v *gitmanager.GitInvocation) {
			v.Environment[1] = `XDG_CONFIG_HOME=C:\Users\u\AppData\Local\ai-dev\state\git\environment\nonexistent-xdg-v1`
		},
	} {
		invocation := valid()
		mutate(&invocation)
		if _, err := validateInvocation(invocation); !errors.Is(err, ErrInvalidInvocation) {
			t.Errorf("%s: %v, want ErrInvalidInvocation", name, err)
		}
	}
}

func TestNewInvocationWindows(t *testing.T) {
	directory := []byte("C:/Users/u/project")
	if _, err := newInvocation(OpIdentifyVersion, "C:/Program Files/Git/mingw64/bin/git.exe", []string{"version"}, directory, nil, nil); err != nil {
		t.Fatal(err)
	}
	for _, executable := range []string{`C:\Program Files\Git\mingw64\bin\git.exe`, "git.exe", "c:/git.exe"} {
		if _, err := newInvocation(OpIdentifyVersion, executable, []string{"version"}, directory, nil, nil); err == nil {
			t.Errorf("newInvocation(%q) accepted", executable)
		}
	}
	if _, err := newInvocation(OpIdentifyVersion, "C:/Program Files/Git/mingw64/bin/git.exe", []string{"version"}, []byte(`C:\Users\u\project`), nil, nil); err == nil {
		t.Error("a backslash working directory was accepted")
	}
}

// T106 (research-git.md G-03): core.longpaths is replayed, so Git sees the
// person's value; core.fscache, a cache with identical results, is not.
func TestReplayableKeysWindows(t *testing.T) {
	ctx := testContext(t)
	ctx.Overrides = Overrides{Replay: []ConfigReplay{{Key: "core.longpaths", Value: "true"}}}
	invocation, err := Build(OpStatus, ctx, Parameters{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(invocation.Args, "core.longpaths=true") {
		t.Fatalf("argv %q does not replay core.longpaths", invocation.Args)
	}
	ctx.Overrides = Overrides{Replay: []ConfigReplay{{Key: "core.fscache", Value: "true"}}}
	_, err = Build(OpStatus, ctx, Parameters{})
	var buildErr *BuildError
	if !errors.As(err, &buildErr) || buildErr.Reason != gitmanager.ReasonAttributesIncompatible {
		t.Fatalf("core.fscache: %v, want attributes_incompatible", err)
	}
}

// T106: the controlled environment sets the C locale on Windows, so Git
// for Windows reports a path it could not open in English whatever the
// system's language.
func TestControlledEnvironmentLocaleWindows(t *testing.T) {
	invocation, err := Build(OpStatus, testContext(t), Parameters{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(invocation.Environment, "LC_ALL=C") {
		t.Fatalf("environment %q has no LC_ALL=C", invocation.Environment)
	}
}
