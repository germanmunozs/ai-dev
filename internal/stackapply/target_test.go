package stackapply

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/system"
)

// physicalTempDir is t.TempDir with its symbolic links resolved (macOS's
// /var is a link to /private/var).
func physicalTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func outcomeOf(r *stack.Refusal) string {
	if r == nil {
		return ""
	}
	return r.Outcome
}

// R-08 step 1, US1 scenario 4, spec Edge Cases: the target must be absent
// or an empty directory, and its parent must exist.
func TestCheckTarget(t *testing.T) {
	parent := physicalTempDir(t)
	mk := func(name string, setup func(string)) string {
		p := filepath.Join(parent, name)
		if setup != nil {
			setup(p)
		}
		return p
	}
	mkdir := func(p string) {
		if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		path string
		want string
	}{
		{mk("absent", nil), ""},
		{mk("empty", mkdir), ""},
		{mk("full", func(p string) { mkdir(p); os.WriteFile(filepath.Join(p, "f"), nil, 0o644) }), "target_not_empty"},
		{mk("gitonly", func(p string) { mkdir(p); mkdir(filepath.Join(p, ".git")) }), "target_not_empty"},
		{mk("file", func(p string) { os.WriteFile(p, nil, 0o644) }), "target_not_empty"},
		{mk("link", func(p string) { os.Symlink(parent, p) }), "target_not_empty"},
		{filepath.Join(parent, "missing", "app"), "target_parent_missing"},
		{filepath.Join(parent, "file", "app"), "target_parent_missing"},
	}
	for _, c := range cases {
		got, refusal := CheckTarget(c.path)
		if outcomeOf(refusal) != c.want {
			t.Errorf("%s: %q, want %q", c.path, outcomeOf(refusal), c.want)
		}
		if refusal == nil && got != c.path {
			t.Errorf("%s resolved to %s", c.path, got)
		}
	}
	// A relative path and a path through a link resolve to the physical path.
	t.Chdir(parent)
	if got, refusal := CheckTarget("absent"); refusal != nil || got != filepath.Join(parent, "absent") {
		t.Errorf("relative: %q %+v", got, refusal)
	}
	alias := filepath.Join(physicalTempDir(t), "alias")
	if err := os.Symlink(parent, alias); err != nil {
		t.Fatal(err)
	}
	if got, refusal := CheckTarget(filepath.Join(alias, "absent")); refusal != nil || got != filepath.Join(parent, "absent") {
		t.Errorf("through a link: %q %+v", got, refusal)
	}
}

// US1 scenario 5: the first program that is not found, with its official
// installation reference.
func TestMissingProgram(t *testing.T) {
	plan, refusal := stack.BuildPlan(stack.Request{Target: "/work/site", Choice: choice("python", "3.15", "django", "6.1.3", "uv")})
	if refusal != nil {
		t.Fatal(*refusal)
	}
	look := func(found ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			if slices.Contains(found, name) {
				return "/bin/" + name, nil
			}
			return "", errors.New("not found")
		}
	}
	if p, ref := MissingProgram(plan, look("uv", "uvx")); p != "" || ref != "" {
		t.Errorf("all found: %q %q", p, ref)
	}
	if p, ref := MissingProgram(plan, look("uv")); p != "uvx" || ref != "https://docs.astral.sh/uv/getting-started/installation/" {
		t.Errorf("uvx missing: %q %q", p, ref)
	}
}

// recordingLauncher answers every launch with a fixed result and records
// what was launched; it never starts a process.
type recordingLauncher struct {
	launched []system.Spec
	stdout   string
	stderr   string
	exit     int
	err      error
}

func (l *recordingLauncher) Launch(_ context.Context, spec system.Spec) (system.Handle, error) {
	l.launched = append(l.launched, spec)
	if l.err != nil {
		return nil, l.err
	}
	if spec.Stdout != nil {
		io.WriteString(spec.Stdout, l.stdout)
	}
	if spec.Stderr != nil {
		io.WriteString(spec.Stderr, l.stderr)
	}
	return recordedHandle{l.exit}, nil
}

type recordedHandle struct{ exit int }

func (h recordedHandle) Wait() (system.ExitStatus, error) {
	if h.exit != 0 {
		return system.ExitStatus{Exited: true, ExitCode: h.exit}, errors.New("exit status")
	}
	return system.ExitStatus{Exited: true}, nil
}

// Spec Edge Cases and the second analysis (U4): the language's read-only
// version command, never the macOS /usr/bin/java stub; the notice never
// blocks.
func TestLanguageNotice(t *testing.T) {
	java25 := choice("java", "25", "none", "", "gradle")
	cases := []struct {
		name   string
		choice stack.Choice
		goos   string
		l      recordingLauncher
		argv   []string
		notice string
	}{
		{"java_home finds it", java25, "darwin", recordingLauncher{stdout: "/Library/Java/jdk-25\n"}, []string{"/usr/libexec/java_home", "-v", "25"}, ""},
		{"java_home does not", java25, "darwin", recordingLauncher{exit: 1}, []string{"/usr/libexec/java_home", "-v", "25"}, "language_version_missing"},
		{"linux java 25", java25, "linux", recordingLauncher{stderr: "openjdk version \"25.0.1\" 2026-10-21\n"}, []string{"java", "-version"}, ""},
		{"linux java 21", java25, "linux", recordingLauncher{stderr: "openjdk version \"21.0.9\"\n"}, []string{"java", "-version"}, "language_version_missing"},
		{"kotlin uses java", choice("kotlin", "21", "none", "", "gradle"), "linux", recordingLauncher{stderr: "openjdk version \"21.0.9\"\n"}, []string{"java", "-version"}, ""},
		{"no java", java25, "linux", recordingLauncher{err: errors.New("not found")}, []string{"java", "-version"}, "language_version_missing"},
		{"go same", choice("go", "1.27", "none", "", "go"), "darwin", recordingLauncher{stdout: "go version go1.27.4 darwin/arm64\n"}, []string{"go", "version"}, ""},
		{"go older", choice("go", "1.27", "none", "", "go"), "linux", recordingLauncher{stdout: "go version go1.26.11 linux/amd64\n"}, []string{"go", "version"}, "language_version_missing"},
		{"python found", choice("python", "3.15", "none", "", "uv"), "linux", recordingLauncher{stdout: "/usr/bin/python3.15\n"}, []string{"uv", "python", "find", "3.15"}, ""},
		{"python not", choice("python", "3.15", "none", "", "uv"), "darwin", recordingLauncher{exit: 2}, []string{"uv", "python", "find", "3.15"}, "language_version_missing"},
		{"node same", choice("typescript", "24", "none", "", "npm"), "darwin", recordingLauncher{stdout: "v24.21.0\n"}, []string{"node", "--version"}, ""},
		{"node other", choice("javascript", "22", "none", "", "npm"), "linux", recordingLauncher{stdout: "v24.21.0\n"}, []string{"node", "--version"}, "language_version_missing"},
		{"java on windows", java25, "windows", recordingLauncher{stdout: "openjdk version \"25.0.1\" 2025-10-21\n"}, []string{"java", "-version"}, ""},
		{"other system", java25, "freebsd", recordingLauncher{}, nil, ""},
	}
	for _, c := range cases {
		l := c.l
		if got := LanguageNotice(context.Background(), c.choice, c.goos, &l); got != c.notice {
			t.Errorf("%s: %q", c.name, got)
		}
		var argv []string
		if len(l.launched) == 1 {
			argv = append([]string{l.launched[0].Name}, l.launched[0].Args...)
			if l.launched[0].Stdin != nil {
				t.Errorf("%s: stdin given", c.name)
			}
		} else if len(l.launched) > 1 {
			t.Errorf("%s: %d launches", c.name, len(l.launched))
		}
		if !slices.Equal(argv, c.argv) {
			t.Errorf("%s: launched %q", c.name, argv)
		}
	}
}
