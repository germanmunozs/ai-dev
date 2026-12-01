package system

import (
	"context"
	"io"
)

// Spec describes one process without attaching domain-specific meaning to it.
type Spec struct {
	Name   string
	Args   []string
	Dir    string
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	// Env holds NAME=value entries added to, or replacing, the parent's
	// environment. When empty, the process inherits the parent's
	// environment unchanged.
	Env []string
	// ProcessGroup starts the process in its own process group. Cancelling
	// it signals the whole group, and when it ends any process left in the
	// group is killed, so no descendant outlives it (Feature 017 review M1).
	// It has effect on Unix systems only.
	ProcessGroup bool
}

// ExitStatus distinguishes a normal process exit from signal termination.
type ExitStatus struct {
	Exited   bool
	ExitCode int
	Canceled bool
}

// Handle waits for a launched process to stop.
type Handle interface {
	Wait() (ExitStatus, error)
}

// Launcher starts a process and forwards context cancellation to it.
type Launcher interface {
	Launch(ctx context.Context, spec Spec) (Handle, error)
}
