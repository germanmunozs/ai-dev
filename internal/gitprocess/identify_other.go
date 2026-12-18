//go:build !windows

package gitprocess

import (
	"bytes"
	"context"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// gitBinaryName is the Git binary's name in its exec path.
const gitBinaryName = "git"

// hostGitPath is the path Git is run by; POSIX paths are used as given.
func hostGitPath(path string) (string, error) { return path, nil }

// launcherTarget is what runs to identify a launcher: on POSIX the launcher
// itself.
func launcherTarget(invocationPath string, _ map[string]string) (string, error) {
	return invocationPath, nil
}

type launcherInput struct {
	invocationPath, runPath, execPath string
	effectivePath                     string
	effective                         fileIdentity
	selectors                         map[string]string
	environment                       gitmanager.EnvironmentProfile
	directory                         []byte
}

// freezeLauncher freezes DEVELOPER_DIR to the developer directory the exec
// path belongs to (the macOS /usr/bin/git shim), and proves the frozen
// selector resolves to the same exec path.
func freezeLauncher(ctx context.Context, in launcherInput) (map[string]string, string, fileIdentity, error) {
	fail := func(detail string) (map[string]string, string, fileIdentity, error) {
		return nil, "", fileIdentity{}, refuse(OpIdentifyVersion, gitmanager.ReasonGitCapabilityMissing, detail)
	}
	developerDir, found := strings.CutSuffix(in.execPath, developerDirSuffix)
	if !found || developerDir == "" {
		return fail("exec path " + in.execPath + " is not inside a developer directory")
	}
	if supplied, ok := in.selectors["DEVELOPER_DIR"]; ok && supplied != developerDir {
		return fail("DEVELOPER_DIR does not name the resolved developer directory")
	}
	selectors := map[string]string{"DEVELOPER_DIR": developerDir}
	frozen, err := runIdentify(ctx, OpIdentifyExecPath, in.invocationPath, selectors, in.environment, in.directory)
	if err != nil {
		return nil, "", fileIdentity{}, err
	}
	if string(bytes.TrimSuffix(frozen, []byte("\n"))) != in.execPath {
		return fail("frozen DEVELOPER_DIR resolves to another exec path")
	}
	return selectors, in.effectivePath, in.effective, nil
}

// requireToolchainArchitecture has nothing to check beyond the version on
// POSIX.
func requireToolchainArchitecture(string, string) error { return nil }

// invocationExecutable is what an invocation runs: the frozen invocation
// path, launcher or not.
func invocationExecutable(tool gitmanager.GitToolIdentity) string { return tool.InvocationPath }

// platformEnvironment is added to the controlled environment. Off Windows
// nothing is inherited, so Git's messages are untranslated already.
var platformEnvironment []string
