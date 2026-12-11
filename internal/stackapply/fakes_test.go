package stackapply

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/testutil/fakeagent"
)

// choice builds a stack choice from its five values in order.
func choice(language, version, framework, frameworkVersion, build string) stack.Choice {
	return stack.Choice{Language: language, LanguageVersion: version, Framework: framework, FrameworkVersion: frameworkVersion, Build: build}
}

// fakePrograms are the fake generators of testdata/fakes (SC-007).
var fakePrograms = []string{"spring", "gradle", "mvn", "go", "uv", "uvx", "npm", "specify", "java", "node"}

// fakePATH copies the fake generators into a private directory and returns
// it, for use as the whole PATH, with the log file they append to. On
// Windows each runs with Git for Windows' sh (fakeagent.InstallScript).
func fakePATH(t *testing.T) (dir, log string) {
	t.Helper()
	dir = t.TempDir()
	shared, err := os.ReadFile(filepath.Join("testdata", "fakes", "fake.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fake.sh"), shared, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range fakePrograms {
		data, err := os.ReadFile(filepath.Join("testdata", "fakes", name))
		if err != nil {
			t.Fatal(err)
		}
		fakeagent.InstallScript(t, dir, name, data)
	}
	for _, v := range fakeagent.ScriptEnv(t) {
		name, value, _ := strings.Cut(v, "=")
		t.Setenv(name, value)
	}
	return dir, filepath.Join(t.TempDir(), "calls.log")
}

// pathWith is a PATH of dir and the system's own programs.
func pathWith(dir string) string {
	if runtime.GOOS == "windows" {
		return dir + string(os.PathListSeparator) + os.Getenv("SystemRoot") + `\System32`
	}
	return dir + ":/usr/bin:/bin"
}

// runFake runs one fake by its absolute path in workdir, with only the
// given environment besides PATH and the log.
func runFake(t *testing.T, dir, log, workdir string, env []string, program string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(filepath.Join(dir, program), args...)
	cmd.Dir = workdir
	cmd.Env = append(append([]string{"PATH=" + pathWith(dir), "AI_DEV_FAKE_LOG=" + log}, fakeagent.ScriptEnv(t)...), env...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Lstat(path)
	return err == nil
}

// The fakes record their call and write the manifest the real program
// would (T011).
func TestFakesWriteTheirTree(t *testing.T) {
	dir, log := fakePATH(t)
	cases := []struct {
		program string
		args    []string
		files   []string
	}{
		{"spring", []string{"init", "--type=gradle-project-kotlin", "--extract", "project"}, []string{"project/build.gradle.kts", "project/src/test/java/AppTests.java"}},
		{"spring", []string{"init", "--type=maven-project", "--extract", "project"}, []string{"project/pom.xml"}},
		{"gradle", []string{"init", "--project-name", "shop"}, []string{"build.gradle.kts", "settings.gradle.kts", "gradlew"}},
		{"mvn", []string{"-B", "-DartifactId=shop"}, []string{"shop/pom.xml", "shop/src/test/java/AppTest.java"}},
		{"go", []string{"mod", "init", "example.com/svc"}, []string{"go.mod"}},
		{"uv", []string{"init", "--app", "--name", "tool"}, []string{"pyproject.toml", "main.py"}},
		{"uvx", []string{"--from", "django==6.1.3", "django-admin", "startproject", "site", "."}, []string{"manage.py", "site/settings.py"}},
		{"npm", []string{"exec", "--yes", "--", "create-vite", "project", "--template", "react-ts"}, []string{"project/package.json", "project/src/main.ts"}},
		{"specify", []string{"init", "--here"}, []string{".specify/memory/constitution.md"}},
	}
	for _, c := range cases {
		work := t.TempDir()
		if out, err := runFake(t, dir, log, work, []string{"NO_COLOR=1"}, c.program, c.args...); err != nil {
			t.Fatalf("%s: %v\n%s", c.program, err, out)
		}
		for _, f := range c.files {
			if !exists(t, filepath.Join(work, f)) {
				t.Errorf("%s %v: no %s", c.program, c.args, f)
			}
		}
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "go [mod] [init] [example.com/svc]\n") || !strings.Contains(string(data), " NO_COLOR=1 ") {
		t.Errorf("log:\n%s", data)
	}
}

func TestFakeModes(t *testing.T) {
	dir, log := fakePATH(t)
	work := t.TempDir()
	if _, err := runFake(t, dir, log, work, []string{"AI_DEV_FAKE_MODE=exit3"}, "go", "mod", "init", "m"); err == nil {
		t.Fatal("exit3 succeeded")
	} else if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 3 {
		t.Fatalf("exit3: %v", err)
	}
	for mode, path := range map[string]string{"symlink": "link", "dotgit": "sub/inner/.git", "fifo": "fifo", "big": "big.bin", "prettierrc": ".prettierrc.json"} {
		if mode == "fifo" && runtime.GOOS == "windows" {
			continue // posix-mechanism: Windows has no FIFO in the file system
		}
		work := t.TempDir()
		if out, err := runFake(t, dir, log, work, []string{"AI_DEV_FAKE_MODE=" + mode}, "go", "mod", "init", "m"); err != nil {
			t.Fatalf("%s: %v\n%s", mode, err, out)
		}
		if !exists(t, filepath.Join(work, path)) {
			t.Errorf("%s: no %s", mode, path)
		}
	}
	// A mode limited to another program does nothing.
	work = t.TempDir()
	if _, err := runFake(t, dir, log, work, []string{"AI_DEV_FAKE_MODE=exit3", "AI_DEV_FAKE_MODE_ON=npm"}, "go", "mod", "init", "m"); err != nil {
		t.Fatalf("mode on another program: %v", err)
	}
	// specify keeps an existing constitution, unless told to replace it.
	work = t.TempDir()
	constitution := filepath.Join(work, ".specify", "memory", "constitution.md")
	if err := os.MkdirAll(filepath.Dir(constitution), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(constitution, []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runFake(t, dir, log, work, nil, "specify", "init", "--here"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(constitution); string(data) != "base\n" {
		t.Errorf("constitution replaced: %q", data)
	}
	if _, err := runFake(t, dir, log, work, []string{"AI_DEV_FAKE_MODE=constitution"}, "specify", "init", "--here"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(constitution); string(data) == "base\n" {
		t.Error("constitution mode kept the file")
	}
	if out, err := runFake(t, dir, log, t.TempDir(), nil, "node", "--version"); err != nil || out != "v24.21.0\n" {
		t.Errorf("node: %q %v", out, err)
	}
}
