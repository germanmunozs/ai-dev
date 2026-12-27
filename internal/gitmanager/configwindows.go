package gitmanager

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// Git for Windows' configuration sources (Feature 020, research-git.md
// G-02). These rules apply only when UserContext.Windows is set, so the
// POSIX evaluation is unchanged; they are pure functions of the user
// context and run on every host.

// WindowsUserContext is the user context Git for Windows sees: HOME as Git
// resolves it (HOME, else HOMEDRIVE+HOMEPATH when that is a directory, else
// USERPROFILE), XDG_CONFIG_HOME, APPDATA and GIT_ATTR_NOSYSTEM. Paths are
// in Git's form when they are absolute on a drive; any other value is kept
// as given, and the evaluation refuses it.
func WindowsUserContext(lookup func(string) (string, bool), isDir func(string) bool) UserContext {
	user := UserContext{Windows: true}
	home, ok := lookup("HOME")
	if !ok {
		drive, hasDrive := lookup("HOMEDRIVE")
		homePath, hasPath := lookup("HOMEPATH")
		if hasDrive && hasPath && drive+homePath != "" && isDir(drive+homePath) {
			home, ok = drive+homePath, true
		} else {
			home, ok = lookup("USERPROFILE")
		}
	}
	if ok {
		user.Home = windowsUserPath(home)
	}
	if xdg, ok := lookup("XDG_CONFIG_HOME"); ok && xdg != "" {
		user.XDGConfigHome = windowsUserPath(xdg)
	}
	if appData, ok := lookup("APPDATA"); ok && appData != "" {
		user.AppData = windowsUserPath(appData)
	}
	if value, ok := lookup("GIT_ATTR_NOSYSTEM"); ok {
		user.AttrNoSystem = []byte(value)
	}
	return user
}

func windowsUserPath(value string) []byte {
	if form, ok := windowsGitForm(value); ok {
		return []byte(form)
	}
	return []byte(value)
}

// windowsGitForm converts an absolute Windows path on a drive to Git's
// form: forward slashes and an upper-case drive letter. UNC, device,
// drive-relative and driveless paths are refused.
func windowsGitForm(value string) (string, bool) {
	form := []byte(strings.ReplaceAll(value, `\`, "/"))
	if len(form) >= 3 && form[0] >= 'a' && form[0] <= 'z' {
		form[0] -= 'a' - 'A'
	}
	if !isDrivePath(form) {
		return "", false
	}
	return string(form), true
}

// windowsConfiguredPath resolves a configured file path (core.excludesFile,
// core.attributesFile) as Git for Windows does: "~/" from HOME, or an
// absolute path on a drive. A path starting with "/" is relative to the
// current drive in Git for Windows, so it is refused, as is anything else.
func windowsConfiguredPath(value string, home []byte) ([]byte, bool) {
	if rest, ok := strings.CutPrefix(value, "~/"); ok {
		return []byte(string(home) + "/" + rest), len(home) > 0
	}
	form, ok := windowsGitForm(value)
	return []byte(form), ok
}

// windowsXDGFile is the file Git for Windows reads for name (config,
// attributes or ignore) in its XDG directory: $XDG_CONFIG_HOME/git/<name>
// when XDG_CONFIG_HOME is set; otherwise %APPDATA%/Git/<name> when only
// that one exists and Git is 2.46 or later, else $HOME/.config/git/<name>.
// When both exist, which one Git reads depends on its version, so the
// choice cannot be evaluated exactly and ok is false (G-02.2).
func windowsXDGFile(home, xdg, appData []byte, version, name string) ([]byte, bool) {
	if len(xdg) > 0 {
		form, ok := windowsGitForm(string(xdg))
		return []byte(form + "/git/" + name), ok
	}
	if !isDrivePath(home) {
		return nil, false
	}
	homeFile := string(home) + "/.config/git/" + name
	if len(appData) == 0 {
		return []byte(homeFile), true
	}
	appDataForm, ok := windowsGitForm(string(appData))
	if !ok {
		return nil, false
	}
	appDataFile := appDataForm + "/Git/" + name
	appDataExists, homeExists := sourceExists(appDataFile), sourceExists(homeFile)
	readsAppData, known := gitVersionAtLeast(version, 2, 46)
	switch {
	case !known || appDataExists && homeExists:
		return nil, false
	case appDataExists && readsAppData:
		return []byte(appDataFile), true
	}
	return []byte(homeFile), true
}

// sourceExists reports whether Git would find a file at name. Anything
// but a definite absence counts as present, so an unobservable file never
// silently drops a source.
func sourceExists(name string) bool {
	_, err := os.Stat(name)
	return err == nil || !errors.Is(err, fs.ErrNotExist)
}

// gitVersionAtLeast compares a frozen Git version with major.minor; known
// is false when the version does not parse.
func gitVersionAtLeast(version string, major, minor int) (atLeast, known bool) {
	var gotMajor, gotMinor int
	if _, err := fmt.Sscanf(version, "%d.%d", &gotMajor, &gotMinor); err != nil {
		return false, false
	}
	return gotMajor > major || gotMajor == major && gotMinor >= minor, true
}

// gitEnvironmentBool parses a boolean environment variable as Git does for
// the values it documents; anything else (Git dies on some, reads others
// as numbers) cannot be evaluated exactly and ok is false. Unset is false.
func gitEnvironmentBool(value []byte) (set, ok bool) {
	if value == nil {
		return false, true
	}
	switch strings.ToLower(string(value)) {
	case "1", "true", "yes", "on":
		return true, true
	case "", "0", "false", "no", "off":
		return false, true
	}
	return false, false
}

// windowsUserFiles resolves Git for Windows' global ignore and attribute
// files, and drops the system attributes when GIT_ATTR_NOSYSTEM is true
// (GIT_CONFIG_NOSYSTEM does not; it is a GIT_CONFIG* override, refused as
// on every platform).
func (s *inspection) windowsUserFiles(config ConfigEvaluation, ignoreInputs *IgnoreInputs, attributeInputs *AttributeInputs) {
	if noSystem, ok := gitEnvironmentBool(s.req.User.AttrNoSystem); !ok {
		s.incompatible(ReasonAttributesIncompatible, "GIT_ATTR_NOSYSTEM cannot be evaluated as Git evaluates it")
	} else if noSystem {
		attributeInputs.SystemFiles = nil
	}
	if file, _, ok := s.windowsUserFile(config, "core.excludesfile", "ignore"); ok {
		ignoreInputs.ExcludesFile = file
	} else {
		s.incompatible(ReasonAttributesIncompatible, "core.excludesFile cannot be resolved as Git for Windows resolves it")
	}
	if file, explicit, ok := s.windowsUserFile(config, "core.attributesfile", "attributes"); ok {
		attributeInputs.GlobalFile, attributeInputs.GlobalExplicit = file, explicit
	} else {
		s.incompatible(ReasonAttributesIncompatible, "core.attributesFile cannot be resolved as Git for Windows resolves it")
	}
}

// windowsUserFile is the file key names, or the XDG file name when key is
// unset (explicit false).
func (s *inspection) windowsUserFile(config ConfigEvaluation, key, name string) (file []byte, explicit, ok bool) {
	user := s.req.User
	if value, hasValue, found := config.Last(key); found {
		if !hasValue || value == "" {
			return nil, true, false
		}
		file, ok := windowsConfiguredPath(value, user.Home)
		return file, true, ok
	}
	file, ok = windowsXDGFile(user.Home, user.XDGConfigHome, user.AppData, s.req.Tool.Version, name)
	return file, false, ok
}

// windowsReplayDefaults are the XDG defaults Git for Windows would use, in
// the directory windowsXDGFile chooses, for the keys the configuration
// leaves unset.
func (s *inspection) windowsReplayDefaults(has func(string) bool) []GitConfigReplay {
	var replay []GitConfigReplay
	for _, def := range []struct{ key, name string }{{"core.excludesfile", "ignore"}, {"core.attributesfile", "attributes"}} {
		if has(def.key) {
			continue
		}
		user := s.req.User
		if file, ok := windowsXDGFile(user.Home, user.XDGConfigHome, user.AppData, s.req.Tool.Version, def.name); ok && sourceExists(string(file)) {
			replay = append(replay, GitConfigReplay{Key: def.key, Value: string(file)})
		}
	}
	return replay
}

// windowsReplayKeys are replayed besides replayKeys on Windows:
// core.longpaths decides whether Git for Windows sees paths beyond 260
// characters (G-03.2). core.fscache is a cache and is not replayed.
var windowsReplayKeys = []string{"core.longpaths"}

// reportsUnopenedPath reports whether Git's standard error names a path it
// could not open or read. Git still exits 0 from such a status, leaving out
// what it could not see, so the observation is an error (G-03.2). Messages
// are untranslated: the controlled environment sets LC_ALL=C on Windows.
func reportsUnopenedPath(stderr []byte) bool {
	for _, line := range strings.Split(string(stderr), "\n") {
		for _, marker := range []string{"could not open", "unable to open", "unable to access", "unable to stat", "Filename too long"} {
			if strings.Contains(line, marker) {
				return true
			}
		}
	}
	return false
}
