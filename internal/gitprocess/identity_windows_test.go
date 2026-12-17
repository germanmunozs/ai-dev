package gitprocess

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"golang.org/x/sys/windows"
)

// T100 (Feature 020, research-git.md G-01.2–4): Git for Windows is found
// through its launcher, cmd\git.exe or bin\git.exe, and ai-dev runs the real
// Git, <root>\<msys>\bin\git.exe, directly; the toolchain's identity is the
// volume serial number and file ID; the minimum version depends on the
// architecture of the real Git.

// gitForm is path in Git's form: forward slashes, upper-case drive letter.
func gitForm(t *testing.T, path string) string {
	t.Helper()
	long := path
	if p, err := windows.UTF16PtrFromString(path); err == nil {
		buf := make([]uint16, windows.MAX_LONG_PATH)
		if n, err := windows.GetLongPathName(p, &buf[0], uint32(len(buf))); err == nil && n > 0 && int(n) < len(buf) {
			long = windows.UTF16ToString(buf[:n])
		}
	}
	form, err := hostGitPath(long)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return form
}

// windowsEnvironment is a private environment under a fresh state root.
func windowsEnvironment(t *testing.T) (gitmanager.EnvironmentProfile, []byte) {
	t.Helper()
	base := gitForm(t, t.TempDir())
	stateRoot := base + "/state/ai-dev/git"
	if err := os.MkdirAll(filepath.FromSlash(stateRoot+"/environment"), 0o700); err != nil {
		t.Fatal(err)
	}
	environment, err := gitmanager.NewEnvironmentProfile(gitmanager.NewObservedPath([]byte(stateRoot)))
	if err != nil {
		t.Fatal(err)
	}
	project := base + "/project"
	if err := os.Mkdir(filepath.FromSlash(project), 0o700); err != nil {
		t.Fatal(err)
	}
	return environment, []byte(project)
}

func expectCapabilityMissing(t *testing.T, what string, err error) {
	t.Helper()
	var buildErr *BuildError
	if !errors.As(err, &buildErr) || buildErr.Reason != gitmanager.ReasonGitCapabilityMissing {
		t.Fatalf("%s: %v, want git_capability_missing", what, err)
	}
}

func TestHostGitPath(t *testing.T) {
	for in, want := range map[string]string{
		`C:\Program Files\Git\cmd\git.exe`: "C:/Program Files/Git/cmd/git.exe",
		`c:\tools\git.exe`:                 "C:/tools/git.exe",
		"D:/a/b":                           "D:/a/b",
	} {
		if got, err := hostGitPath(in); err != nil || got != want {
			t.Errorf("hostGitPath(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{`\\server\share\git.exe`, `\\?\C:\git.exe`, "git.exe", `\git.exe`, "C:git.exe"} {
		if _, err := hostGitPath(in); err == nil {
			t.Errorf("hostGitPath(%q) accepted", in)
		}
	}
}

func TestLocateGitChoosesTheModeByLayout(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"cmd", "bin", `mingw64\bin`, "tools"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, dir, "git.exe"), []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATHEXT", ".COM;.EXE;.BAT;.CMD")
	for dir, want := range map[string]gitmanager.InvocationMode{
		"cmd":         gitmanager.InvocationModeLauncher,
		"bin":         gitmanager.InvocationModeLauncher,
		`mingw64\bin`: gitmanager.InvocationModeDirect,
		"tools":       gitmanager.InvocationModeDirect,
	} {
		path, mode, err := LocateGit(filepath.Join(root, dir))
		if err != nil || mode != want || path != filepath.Join(root, dir, "git.exe") {
			t.Errorf("%s: %q %s %v; want mode %s", dir, path, mode, err, want)
		}
	}
}

// fakeInstallation copies the real Git's bytes into <root>\<msys>\bin of a
// fresh root, with a launcher in <root>\cmd that is not the real Git.
func fakeInstallation(t *testing.T, real string, msysNames ...string) string {
	t.Helper()
	data, err := os.ReadFile(real)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "cmd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "cmd", "git.exe"), []byte("MZ launcher"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, msys := range msysNames {
		if err := os.MkdirAll(filepath.Join(root, msys, "bin"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, msys, "bin", "git.exe"), data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// windowsGits are the installations the tests identify: the runner's Git
// and, when CI provides it, PortableGit 2.45.0 (AI_DEV_PORTABLE_GIT names
// its cmd\git.exe, T090).
func windowsGits(t *testing.T) []string {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("the runner has no Git: %v", err)
	}
	gits := []string{git}
	if portable := os.Getenv("AI_DEV_PORTABLE_GIT"); portable != "" {
		gits = append(gits, portable)
	}
	return gits
}

// installationRoot is the root of the Git for Windows installation git
// belongs to, whether PATH names its launcher (<root>\cmd\git.exe) or its
// real Git (<root>\<msys>\bin\git.exe), as on the runners.
func installationRoot(git string) string {
	dir := filepath.Dir(git)
	parent := filepath.Dir(dir)
	for _, msys := range msysNames {
		if strings.EqualFold(filepath.Base(parent), msys) {
			return filepath.Dir(parent)
		}
	}
	return parent
}

func TestIdentifyWindowsLauncherRunsTheRealGit(t *testing.T) {
	for _, git := range windowsGits(t) {
		t.Run(filepath.Base(installationRoot(git)), func(t *testing.T) {
			environment, directory := windowsEnvironment(t)
			launcher := filepath.Join(installationRoot(git), "cmd", "git.exe")
			if _, err := os.Stat(launcher); err != nil {
				t.Fatalf("no cmd launcher beside %s: %v", git, err)
			}
			tool, err := Identify(context.Background(), gitmanager.InvocationModeLauncher, launcher, nil, environment, directory)
			if err != nil {
				t.Fatal(err)
			}
			root := gitForm(t, installationRoot(git))
			msys := strings.TrimSuffix(strings.TrimPrefix(tool.ExecPath, root+"/"), "/libexec/git-core")
			switch msys {
			case "mingw64", "ucrt64", "clangarm64":
			default:
				t.Fatalf("exec path %s is not <root>/<msys>/libexec/git-core under %s", tool.ExecPath, root)
			}
			if want := root + "/" + msys + "/bin/git.exe"; tool.EffectiveExecutablePath != want {
				t.Fatalf("effective executable %s, want %s", tool.EffectiveExecutablePath, want)
			}
			if tool.InvocationPath != gitForm(t, launcher) || tool.InvocationMode != gitmanager.InvocationModeLauncher ||
				tool.InvocationPathDigest == tool.EffectiveExecutableDigest || len(tool.EnvironmentSelectors()) != 0 || tool.Validate() != nil {
				t.Fatalf("launcher identity %+v", tool)
			}
			for _, value := range []string{tool.InvocationDevice, tool.InvocationInode} {
				if err := gitmanager.ValidateDecimalIdentity(value); err != nil {
					t.Fatalf("identity %q: %v", value, err)
				}
			}
			invocation, err := Build(OpStatus, Context{Tool: tool, Environment: environment, Directory: directory}, Parameters{})
			if err != nil || invocation.Executable != tool.EffectiveExecutablePath {
				t.Fatalf("invocation runs %q (%v), want the real Git", invocation.Executable, err)
			}

			// The real Git identifies directly, never as a launcher; the
			// launcher never identifies directly.
			real := filepath.FromSlash(tool.EffectiveExecutablePath)
			if _, err := Identify(context.Background(), gitmanager.InvocationModeDirect, real, nil, environment, directory); err != nil {
				t.Fatalf("direct identify of %s: %v", real, err)
			}
			_, err = Identify(context.Background(), gitmanager.InvocationModeLauncher, real, nil, environment, directory)
			expectCapabilityMissing(t, "the real Git as a launcher", err)
			_, err = Identify(context.Background(), gitmanager.InvocationModeDirect, launcher, nil, environment, directory)
			expectCapabilityMissing(t, "the launcher in direct mode", err)
			_, err = Identify(context.Background(), gitmanager.InvocationModeLauncher, launcher,
				map[string]string{"DEVELOPER_DIR": "C:/x"}, environment, directory)
			expectCapabilityMissing(t, "a selector on Windows", err)
		})
	}
}

func TestIdentifyWindowsRefusesUnverifiedLaunchers(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	environment, directory := windowsEnvironment(t)
	probe, err := Identify(context.Background(), gitmanager.InvocationModeLauncher,
		filepath.Join(installationRoot(git), "cmd", "git.exe"), nil, environment, directory)
	if err != nil {
		t.Fatal(err)
	}
	real := filepath.FromSlash(probe.EffectiveExecutablePath)
	msys := filepath.Base(filepath.Dir(filepath.Dir(real)))

	// Each refusal comes from the layout and the launcher's bytes, before
	// anything runs: a copied git.exe without its DLLs never starts.
	none := fakeInstallation(t, real)
	_, err = Identify(context.Background(), gitmanager.InvocationModeLauncher, filepath.Join(none, "cmd", "git.exe"), nil, environment, directory)
	expectCapabilityMissing(t, "a launcher with no real Git", err)

	other := "mingw64"
	if msys == "mingw64" {
		other = "ucrt64"
	}
	two := fakeInstallation(t, real, msys, other)
	_, err = Identify(context.Background(), gitmanager.InvocationModeLauncher, filepath.Join(two, "cmd", "git.exe"), nil, environment, directory)
	expectCapabilityMissing(t, "a launcher with two real Gits", err)

	unknown := fakeInstallation(t, real, "usr")
	_, err = Identify(context.Background(), gitmanager.InvocationModeLauncher, filepath.Join(unknown, "cmd", "git.exe"), nil, environment, directory)
	expectCapabilityMissing(t, "a launcher beside an unknown msys directory", err)

	same := fakeInstallation(t, real, msys)
	data, err := os.ReadFile(real)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(same, "cmd", "git.exe"), data, 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = Identify(context.Background(), gitmanager.InvocationModeLauncher, filepath.Join(same, "cmd", "git.exe"), nil, environment, directory)
	expectCapabilityMissing(t, "a launcher with the real Git's bytes", err)

	elsewhere := t.TempDir()
	if err := os.WriteFile(filepath.Join(elsewhere, "git.exe"), []byte("MZ launcher"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = Identify(context.Background(), gitmanager.InvocationModeLauncher, filepath.Join(elsewhere, "git.exe"), nil, environment, directory)
	expectCapabilityMissing(t, "a launcher outside cmd or bin", err)
}

func TestWindowsMinimumVersionByArchitecture(t *testing.T) {
	for _, c := range []struct {
		machine uint16
		version string
		ok      bool
	}{
		{0x8664, "2.45.0", true},
		{0x8664, "2.56.1", true},
		{0xaa64, "2.48.1", true},
		{0xaa64, "2.56.1", true},
		{0xaa64, "2.48.0", false},
		{0xaa64, "2.45.0", false},
		{0x014c, "2.56.1", false},
		{0x01c4, "2.56.1", false},
	} {
		err := requireArchitectureMinimum(c.machine, c.version)
		if (err == nil) != c.ok {
			t.Errorf("machine %#x, Git %s: %v, want ok=%v", c.machine, c.version, err, c.ok)
		}
		if err != nil {
			expectCapabilityMissing(t, c.version, err)
		}
	}
	for _, git := range windowsGits(t) {
		machine, err := executableMachine(git)
		if err != nil || (machine != 0x8664 && machine != 0xaa64) {
			t.Errorf("%s: machine %#x, %v", git, machine, err)
		}
	}
}
