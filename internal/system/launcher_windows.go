package system

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// shimLimit bounds how much of a batch file is read to recognize it.
const shimLimit = 64 << 10

const (
	reasonUnrecognized = "is a batch file ai-dev does not recognize; ai-dev never passes an instruction through cmd.exe; install the agent's native executable"
	reasonArgument     = "is a batch file and an argument holds a character cmd.exe interprets"
	reasonPath         = "is a batch file whose path holds a character cmd.exe interprets"
)

// findProgram resolves name as exec.Command and Cmd.Start would on Windows:
// a bare name through PATH and PATHEXT, a path through PATHEXT relative to
// dir, and returns it absolute.
func findProgram(name, dir string) (string, error) {
	if !strings.ContainsAny(name, `\/`) && filepath.VolumeName(name) == "" {
		found, err := exec.LookPath(name)
		if err != nil {
			return "", err
		}
		return filepath.Abs(found)
	}
	path := name
	if !filepath.IsAbs(path) && dir != "" {
		path = filepath.Join(dir, path)
	}
	found, err := exec.LookPath(path)
	if err != nil {
		return "", err
	}
	return filepath.Abs(found)
}

// resolveProgram applies spec.Batch to the program spec.Name names
// (F020-FR-008, research R-10). It finds the program exactly as os/exec
// would (PATH and PATHEXT, a relative path against spec.Dir) and returns the
// absolute path it checked, so exec starts that very file (review R1). A
// program that is not a batch file starts as found; an npm launcher is
// replaced by its interpreter and script; any other batch file runs only
// under BatchCatalogArgs, with inert arguments and an inert path.
func resolveProgram(spec Spec) (string, []string, error) {
	path, err := findProgram(spec.Name, spec.Dir)
	if err != nil {
		return spec.Name, spec.Args, nil // exec reports it as not found
	}
	// Win32 drops trailing dots and spaces: "claude.cmd." is claude.cmd.
	if ext := strings.ToLower(filepath.Ext(strings.TrimRight(path, ". "))); ext != ".cmd" && ext != ".bat" {
		return path, spec.Args, nil
	}
	// cmd.exe parses the batch file's own path too (review R6).
	if strings.ContainsAny(path, `%!^&|<>()"`) {
		return "", nil, &UnsafeLauncherError{Path: path, Reason: reasonPath}
	}
	if spec.Batch == BatchCatalogArgs {
		for _, arg := range spec.Args {
			if !inertArg(arg) {
				return "", nil, &UnsafeLauncherError{Path: path, Reason: reasonArgument}
			}
		}
		return path, spec.Args, nil
	}
	refuse := &UnsafeLauncherError{Path: path, Reason: reasonUnrecognized}
	file, err := os.Open(path)
	if err != nil {
		return "", nil, refuse
	}
	content, err := io.ReadAll(io.LimitReader(file, shimLimit+1))
	file.Close()
	if err != nil || len(content) > shimLimit {
		return "", nil, refuse
	}
	rel, ok := parseCmdShim(content)
	if !ok || !filepath.IsLocal(rel) {
		return "", nil, refuse
	}
	dir := filepath.Dir(path)
	script := filepath.Join(dir, rel)
	if info, err := os.Lstat(script); err != nil || !info.Mode().IsRegular() {
		return "", nil, refuse
	}
	// The shim's own choice: node.exe beside it, else node on the PATH,
	// which must be a program, not another batch file.
	interpreter := filepath.Join(dir, "node.exe")
	if info, err := os.Lstat(interpreter); err != nil || !info.Mode().IsRegular() {
		if interpreter, err = exec.LookPath("node"); err != nil || !strings.EqualFold(filepath.Ext(interpreter), ".exe") {
			return "", nil, refuse
		}
	}
	return interpreter, append([]string{script}, spec.Args...), nil
}
