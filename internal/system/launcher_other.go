//go:build !windows

package system

// resolveProgram: only Windows starts batch files through cmd.exe.
func resolveProgram(spec Spec) (string, []string, error) { return spec.Name, spec.Args, nil }
