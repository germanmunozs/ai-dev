package gitprocess

import (
	"context"
	"debug/pe"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/winfs"
)

// gitBinaryName is the Git binary's name in its exec path.
const gitBinaryName = "git.exe"

// msysNames are the MSYS2 environments a Git for Windows installation
// keeps its real Git in, <root>\<msys>\bin\git.exe (research-git.md G-01).
var msysNames = []string{"mingw64", "ucrt64", "clangarm64"}

// hostGitPath converts an absolute Windows path to Git's form: forward
// slashes and an upper-case drive letter. UNC, device and driveless paths
// are refused.
func hostGitPath(p string) (string, error) {
	form := []byte(filepath.ToSlash(p))
	if len(form) >= 3 && form[0] >= 'a' && form[0] <= 'z' {
		form[0] -= 'a' - 'A'
	}
	if !gitmanager.IsHostAbsolutePath(form) {
		return "", fmt.Errorf("%s is not an absolute path on a drive", p)
	}
	return string(form), nil
}

// launcherTarget proves invocationPath is the launcher of a Git for Windows
// installation, <root>\cmd\git.exe or <root>\bin\git.exe, beside exactly one
// real Git, <root>\<msys>\bin\git.exe, whose bytes differ from it, and
// returns that real Git. The launcher itself never runs: it adds the
// environment the controlled environment excludes (research-git.md G-01.2).
func launcherTarget(invocationPath string, selectors map[string]string) (string, error) {
	if len(selectors) != 0 {
		return "", fmt.Errorf("an environment selector is not allowed for Git for Windows")
	}
	dir := path.Dir(invocationPath)
	if base := strings.ToLower(path.Base(dir)); base != "cmd" && base != "bin" {
		return "", fmt.Errorf("%s is not in the cmd or bin directory of a Git for Windows installation", invocationPath)
	}
	root := path.Dir(dir)
	var real []string
	for _, msys := range msysNames {
		candidate := root + "/" + msys + "/bin/" + gitBinaryName
		if info, err := os.Lstat(filepath.FromSlash(candidate)); err == nil && info.Mode().IsRegular() {
			real = append(real, candidate)
		}
	}
	if len(real) != 1 {
		return "", fmt.Errorf("%s has %d real Gits under %s, want one of %s", invocationPath, len(real), root, strings.Join(msysNames, ", "))
	}
	launcher, err := executableIdentity(invocationPath)
	if err != nil {
		return "", err
	}
	target, err := executableIdentity(real[0])
	if err != nil {
		return "", err
	}
	if launcher.digest == target.digest || launcher.device == target.device && launcher.inode == target.inode {
		return "", fmt.Errorf("%s is the Git binary itself, not a launcher", invocationPath)
	}
	return real[0], nil
}

type launcherInput struct {
	invocationPath, runPath, execPath string
	effectivePath                     string
	effective                         fileIdentity
	selectors                         map[string]string
	environment                       gitmanager.EnvironmentProfile
	directory                         []byte
}

// freezeLauncher proves the real Git reports its own installation's exec
// path, <root>/<msys>/libexec/git-core, and that the exec path's Git has
// the real Git's bytes; the real Git is then the effective executable.
// Nothing beyond the identity is frozen: there is no selector.
func freezeLauncher(_ context.Context, in launcherInput) (map[string]string, string, fileIdentity, error) {
	fail := func(detail string) (map[string]string, string, fileIdentity, error) {
		return nil, "", fileIdentity{}, refuse(OpIdentifyVersion, gitmanager.ReasonGitCapabilityMissing, detail)
	}
	msysDir := path.Dir(path.Dir(in.runPath))
	expected := msysDir + "/libexec/git-core"
	if same, err := winfs.SameFile(filepath.FromSlash(in.execPath), filepath.FromSlash(expected)); err != nil || !same {
		return fail("exec path " + in.execPath + " is not " + expected)
	}
	real, err := executableIdentity(in.runPath)
	if err != nil {
		return fail(err.Error())
	}
	if real.digest != in.effective.digest {
		return fail(in.runPath + " differs from the Git binary of its exec path")
	}
	return nil, in.runPath, real, nil
}

// Machine types of the PE header.
const (
	machineAMD64 = 0x8664
	machineARM64 = 0xaa64
)

// requireToolchainArchitecture applies the minimum of the real Git's
// architecture (owner decision Q1 of research-git.md).
func requireToolchainArchitecture(executable, version string) error {
	machine, err := executableMachine(executable)
	if err != nil {
		return refuse(OpIdentifyVersion, gitmanager.ReasonGitCapabilityMissing, err.Error())
	}
	return requireArchitectureMinimum(machine, version)
}

// requireArchitectureMinimum accepts x64 Git 2.45.0 or later, on either
// architecture, and native arm64 Git 2.48.1 or later, the first Git for
// Windows published for arm64.
func requireArchitectureMinimum(machine uint16, version string) error {
	var minimum [3]int
	switch machine {
	case machineAMD64:
		minimum = minimumGitVersion
	case machineARM64:
		minimum = [3]int{2, 48, 1}
	default:
		return refuse(OpIdentifyVersion, gitmanager.ReasonGitCapabilityMissing, fmt.Sprintf("Git for machine type %#x is unsupported", machine))
	}
	var parts [3]int
	if _, err := fmt.Sscanf(version, "%d.%d.%d", &parts[0], &parts[1], &parts[2]); err != nil {
		return refuse(OpIdentifyVersion, gitmanager.ReasonGitCapabilityMissing, "unrecognized version "+version)
	}
	for i := range parts {
		if parts[i] != minimum[i] {
			if parts[i] < minimum[i] {
				return refuse(OpIdentifyVersion, gitmanager.ReasonGitCapabilityMissing,
					fmt.Sprintf("Git %s for machine type %#x is older than the required %d.%d.%d", version, machine, minimum[0], minimum[1], minimum[2]))
			}
			break
		}
	}
	return nil
}

// executableMachine reads the machine type from an executable's PE header.
func executableMachine(executable string) (uint16, error) {
	file, err := pe.Open(filepath.FromSlash(executable))
	if err != nil {
		return 0, fmt.Errorf("read the PE header of %s: %w", executable, err)
	}
	defer file.Close()
	return file.Machine, nil
}

// invocationExecutable is what an invocation runs: the real Git, also when
// it was found through its launcher.
func invocationExecutable(tool gitmanager.GitToolIdentity) string {
	if tool.InvocationMode == gitmanager.InvocationModeLauncher {
		return tool.EffectiveExecutablePath
	}
	return tool.InvocationPath
}

// platformEnvironment is added to the controlled environment. Git for
// Windows translates its messages to the system's language when no locale
// is set; the C locale keeps them in English, so the readers can recognize
// a path Git reports it could not open (research-git.md G-03.2).
var platformEnvironment = []string{"LC_ALL=C"}
