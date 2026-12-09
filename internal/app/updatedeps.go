package app

import (
	"os"
	"path"
	"runtime"
	"strings"
	"time"

	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/system"
	"github.com/germanmunozs/ai-dev/internal/update"
	"github.com/germanmunozs/ai-dev/internal/version"
)

// UpdateDependencies are what `ai-dev update` and the new-version notice
// use (Feature 019). A nil Source disables every lookup and notice, which
// is what tests get unless they test this feature (SC-006).
type UpdateDependencies struct {
	Source     *update.Source
	LookupEnv  func(string) (string, bool)
	Now        func() time.Time
	Executable func() (string, error)
	Version    func() string
	GOOS       string
	GOARCH     string
	// Executor runs `gh attestation verify` and the staged binary.
	Executor system.Executor
}

// DefaultUpdateDependencies are the real ones: the official release source,
// fixed in the build (research R-03).
func DefaultUpdateDependencies() UpdateDependencies {
	return UpdateDependencies{
		Source:     update.DefaultSource(),
		LookupEnv:  os.LookupEnv,
		Now:        time.Now,
		Executable: os.Executable,
		Version:    func() string { return version.Read().Version },
		GOOS:       runtime.GOOS,
		GOARCH:     runtime.GOARCH,
		Executor:   system.OSExecutor{},
	}
}

// updateStateDir is the directory of the update-check cache: the parent of
// Git Management's state root, ai-dev's per-person state outside any
// project (research R-09).
func updateStateDir(deps UpdateDependencies) (string, bool) {
	if deps.LookupEnv == nil {
		return "", false
	}
	if deps.GOOS == "windows" {
		return windowsStateDir(deps.LookupEnv)
	}
	root, err := gitmanager.ResolveStateRoot(deps.GOOS, deps.LookupEnv)
	if err != nil {
		return "", false
	}
	// The root is a POSIX path whatever the host is.
	return path.Dir(string(root.Bytes())), true
}

// windowsStateDir is %LOCALAPPDATA%\ai-dev\state (F020-FR-004, research
// R-06). Git Management's state root joins it when Git Management comes to
// Windows (Feature 020, phase 9). A base that is not an absolute drive path
// is refused, so a network or relative location is never used.
func windowsStateDir(lookupEnv func(string) (string, bool)) (string, bool) {
	base, _ := lookupEnv("LOCALAPPDATA")
	base = strings.TrimRight(base, `\/`)
	// An absolute drive path: a letter, a colon and a separator.
	letter := len(base) > 0 && ('a' <= base[0] && base[0] <= 'z' || 'A' <= base[0] && base[0] <= 'Z')
	if len(base) < 3 || !letter || base[1] != ':' || (base[2] != '\\' && base[2] != '/') || strings.ContainsRune(base, 0) {
		return "", false
	}
	return base + `\ai-dev\state`, true
}
