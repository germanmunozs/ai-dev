//go:build !windows

package gitprocess

import (
	"io/fs"
	"runtime"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
)

// gitNames are the file names a PATH directory may hold Git under.
func gitNames() []string { return []string{"git"} }

// executable reports an execute permission bit.
func executable(info fs.FileInfo) bool { return info.Mode().Perm()&0o111 != 0 }

// macOSLauncher is the Xcode command-line launcher, whose effective Git
// depends on the developer directory.
const macOSLauncher = "/usr/bin/git"

// invocationMode: the macOS launcher is a launcher, anything else direct.
func invocationMode(candidate string) gitmanager.InvocationMode {
	if runtime.GOOS == "darwin" && candidate == macOSLauncher {
		return gitmanager.InvocationModeLauncher
	}
	return gitmanager.InvocationModeDirect
}
