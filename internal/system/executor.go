// Package system contains the application's narrow external-process boundary.
package system

import (
	"context"
	"os/exec"
)

// Executor locates executables and runs them with fixed argument vectors.
type Executor interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, name string, args ...string) (string, error)
}

// OSExecutor delegates process operations to os/exec.
type OSExecutor struct{}

func (OSExecutor) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

// Run's arguments are ai-dev's own (versions, tool probes, git), so a batch
// file may run only when every one is inert to cmd.exe (F020-FR-008,
// review R2).
func (OSExecutor) Run(ctx context.Context, name string, args ...string) (string, error) {
	name, args, err := resolveProgram(Spec{Name: name, Args: args, Batch: BatchCatalogArgs})
	if err != nil {
		return "", err
	}
	out, err := exec.CommandContext(ctx, name, args...).Output()
	return string(out), err
}
