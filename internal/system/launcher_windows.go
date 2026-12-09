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
)

// resolveProgram applies spec.Batch to the program spec.Name names
// (F020-FR-008, research R-10): a program that is not a batch file is
// started as found; an npm launcher is replaced by its interpreter and
// script; any other batch file runs only under BatchCatalogArgs with inert
// arguments.
func resolveProgram(spec Spec) (string, []string, error) {
	path := spec.Name
	if !strings.ContainsAny(path, `\/`) && filepath.VolumeName(path) == "" {
		found, err := exec.LookPath(path)
		if err != nil {
			return spec.Name, spec.Args, nil // exec reports it as not found
		}
		path = found
	}
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".cmd" && ext != ".bat" {
		return spec.Name, spec.Args, nil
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
