package main

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/germanmunozs/ai-dev/internal/app"
	"github.com/germanmunozs/ai-dev/internal/configstore"
	"github.com/germanmunozs/ai-dev/internal/gatestore"
	"github.com/germanmunozs/ai-dev/internal/system"
	"github.com/germanmunozs/ai-dev/internal/update"
)

func main() {
	// On Windows an update leaves the replaced binary beside the new one
	// until no process runs it; any start removes it, silently.
	if exe, err := os.Executable(); err == nil {
		update.CleanupOld(filepath.Dir(exe))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	code := app.RunWithDependencies(ctx, os.Args[1:], app.Dependencies{
		Executor:    system.OSExecutor{},
		Launcher:    system.OSLauncher{},
		Root:        os.DirFS("."),
		GateStore:   gatestore.New("."),
		ConfigStore: configstore.New("."),
		Git:         app.DefaultGitManagementDependencies(),
		Update:      app.DefaultUpdateDependencies(),
		Stdin:       os.Stdin,
		Stdout:      os.Stdout,
		Stderr:      os.Stderr,
	})
	os.Exit(code)
}
