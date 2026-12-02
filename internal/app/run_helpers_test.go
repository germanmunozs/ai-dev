package app

import (
	"context"
	"io"
	"io/fs"

	"github.com/germanmunozs/ai-dev/internal/gate"
	"github.com/germanmunozs/ai-dev/internal/system"
)

// Run and RunWithGateStore are the tests' shorthand for RunWithDependencies
// with the commonly varied dependencies; the binary uses only
// RunWithDependencies.

// Run executes the CLI application and returns its process exit code.
func Run(ctx context.Context, args []string, executor system.Executor, launcher system.Launcher, root fs.FS, stdin io.Reader, stdout, stderr io.Writer) int {
	return RunWithGateStore(ctx, args, executor, launcher, root, nil, stdin, stdout, stderr)
}

// RunWithGateStore executes the CLI application with the Human Gate store.
func RunWithGateStore(ctx context.Context, args []string, executor system.Executor, launcher system.Launcher, root fs.FS, store gate.Store, stdin io.Reader, stdout, stderr io.Writer) int {
	return RunWithDependencies(ctx, args, Dependencies{
		Executor:  executor,
		Launcher:  launcher,
		Root:      root,
		GateStore: store,
		Git:       unavailableGitManagementDependencies(),
		Stdin:     stdin,
		Stdout:    stdout,
		Stderr:    stderr,
	})
}

// unavailableGitManagementDependencies supplies no Git Management
// capability, so every Git command reports it unavailable.
func unavailableGitManagementDependencies() GitManagementDependencies {
	return GitManagementDependencies{}
}
