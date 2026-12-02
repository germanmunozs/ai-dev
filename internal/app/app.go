// Package app assembles checks and implements the command-level behavior.
package app

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/agent"
	"github.com/germanmunozs/ai-dev/internal/doctor"
	"github.com/germanmunozs/ai-dev/internal/gate"
	"github.com/germanmunozs/ai-dev/internal/report"
	"github.com/germanmunozs/ai-dev/internal/system"
)

const doctorUsage = "Usage: ai-dev doctor [--format text|json]"

const workflowGroupUsage = "Usage: ai-dev workflow <state|transition|next|guide|approve|abandon> [options]"

const agentGroupUsage = "Usage: ai-dev agent <run|select> [options]"

// topLevelUsage names every command group (F009-FR-005, F010-FR-010,
// F014-FR-026, F015-FR-023, F016-FR-026, F017-FR-021).
const topLevelUsage = "Usage: ai-dev <doctor|agents|agent|workflow|init|git|setup|tui|open|watch|advise|new|version|help|completion> [options]"

// Dependencies is the composition bundle for one CLI invocation. Supplying a
// dependency grants no authority by itself: each command receives only the
// capabilities its own entry point declares.
type Dependencies struct {
	Executor  system.Executor
	Launcher  system.Launcher
	Root      fs.FS
	GateStore gate.Store
	// ConfigStore writes the Feature 011 project configuration; nil makes
	// every write report persistence_failed.
	ConfigStore ConfigStore
	Git         GitManagementDependencies
	Stdin       io.Reader
	Stdout      io.Writer
	Stderr      io.Writer
}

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

// RunWithDependencies routes one CLI invocation to its command.
func RunWithDependencies(ctx context.Context, args []string, deps Dependencies) int {
	if len(args) == 0 {
		fmt.Fprintln(deps.Stderr, topLevelUsage)
		return 2
	}
	// A help request is answered before routing, so no command code runs
	// and no dependency is used (F010-FR-003, F010-FR-004).
	if spec, ok := helpRequest(args); ok {
		return writeHelp(pathHelp(spec), deps.Stdout, deps.Stderr)
	}
	if run, rest, ok := findRoute(args); ok {
		return run(ctx, rest, deps)
	}
	usage := topLevelUsage
	for n := min(len(args), maxRouteDepth); n > 0; n-- {
		if group, ok := groupUsages[strings.Join(args[:n], " ")]; ok {
			usage = group
			break
		}
	}
	fmt.Fprintln(deps.Stderr, usage)
	return 2
}

// route runs one command with the arguments after its path.
type route func(ctx context.Context, args []string, deps Dependencies) int

// maxRouteDepth is the number of words in the longest route path.
const maxRouteDepth = 3

// routes maps each command path to its entry point; the longest path that
// prefixes the arguments wins. A path whose command routes its own
// subcommands (init, advise, new, setup) is one route. A test proves that
// every catalog command has a route and every route a catalog entry, so
// the help, completion and routing cannot drift apart. Each route passes
// only the dependencies its command declares.
var routes = map[string]route{
	"version": func(_ context.Context, args []string, deps Dependencies) int {
		return RunVersion(args, deps.Stdout, deps.Stderr)
	},
	"help": func(_ context.Context, args []string, deps Dependencies) int {
		return RunHelp(args, deps.Stdout, deps.Stderr)
	},
	"completion": func(_ context.Context, args []string, deps Dependencies) int {
		return RunCompletion(args, deps.Stdout, deps.Stderr)
	},
	"git commit validate": func(_ context.Context, args []string, deps Dependencies) int {
		return RunGitCommitValidate(args, deps.Stdout, deps.Stderr)
	},
	"init": func(ctx context.Context, args []string, deps Dependencies) int {
		return RunGitInit(ctx, args, deps.Git, deps.Stdin, isTerminal(deps.Stdin), deps.Stdout, deps.Stderr)
	},
	"tui": RunCockpit,
	"open": func(ctx context.Context, args []string, deps Dependencies) int {
		return RunOpen(ctx, args, defaultOpenDependencies(deps), deps.Stdin, deps.Stdout, deps.Stderr)
	},
	"watch": func(ctx context.Context, args []string, deps Dependencies) int {
		return RunWatch(ctx, args, Dependencies{Executor: deps.Executor, Root: deps.Root, Stdout: deps.Stdout, Stderr: deps.Stderr})
	},
	"advise": func(ctx context.Context, args []string, deps Dependencies) int {
		return RunAdvise(ctx, args, Dependencies{Executor: deps.Executor, Launcher: deps.Launcher, Root: deps.Root, Git: deps.Git,
			Stdin: deps.Stdin, Stdout: deps.Stdout, Stderr: deps.Stderr})
	},
	"new": RunNew,
	"agents": func(_ context.Context, args []string, deps Dependencies) int {
		return RunAgentsList(args, deps.Executor, deps.Stdout, deps.Stderr)
	},
	"agent run": func(ctx context.Context, args []string, deps Dependencies) int {
		return RunAgentRun(ctx, args, deps.Executor, deps.Launcher, deps.Stdin, readerIsInteractive(deps.Stdin), "", deps.Stdout, deps.Stderr)
	},
	"agent select": func(_ context.Context, args []string, deps Dependencies) int {
		return RunAgentSelect(args, agent.NewRegistry(deps.Executor), deps.Root, deps.Stdout, deps.Stderr)
	},
	"setup show": func(_ context.Context, args []string, deps Dependencies) int {
		return RunSetupShow(args, deps.Executor, deps.Root, deps.Stdout, deps.Stderr)
	},
	"setup apply": func(_ context.Context, args []string, deps Dependencies) int {
		return RunSetupApply(args, deps.Executor, deps.Root, deps.ConfigStore, deps.Stdout, deps.Stderr)
	},
	"setup": func(ctx context.Context, args []string, deps Dependencies) int {
		if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
			fmt.Fprintln(deps.Stderr, setupGroupUsage)
			return 2
		}
		interactive := isTerminal(deps.Stdin) && writerIsTerminal(deps.Stdout)
		return RunSetupWizard(ctx, args, deps.Executor, deps.Root, deps.ConfigStore, deps.Stdin, interactive, deps.Stdout, deps.Stderr)
	},
	"workflow approve": func(_ context.Context, args []string, deps Dependencies) int {
		return runWorkflowGateCommand(gate.Approval, args, deps)
	},
	"workflow abandon": func(_ context.Context, args []string, deps Dependencies) int {
		return runWorkflowGateCommand(gate.Abandonment, args, deps)
	},
	"workflow next": func(_ context.Context, args []string, deps Dependencies) int {
		return RunWorkflowNext(args, deps.Root, deps.Stdout, deps.Stderr)
	},
	"workflow guide": func(_ context.Context, args []string, deps Dependencies) int {
		return RunWorkflowGuide(args, deps.Root, deps.Executor, deps.Stdout, deps.Stderr)
	},
	"workflow state": func(_ context.Context, args []string, deps Dependencies) int {
		return RunWorkflowState(args, deps.Root, deps.Stdout, deps.Stderr)
	},
	"workflow transition": func(_ context.Context, args []string, deps Dependencies) int {
		return RunWorkflowTransition(args, deps.Root, deps.Stdout, deps.Stderr)
	},
	"doctor": runDoctorCommand,
}

// routeAliases are the option spellings of top-level commands. They are not
// catalog paths.
var routeAliases = map[string]string{"--version": "version", "--help": "help", "-h": "help"}

// groupUsages is the usage line written when the arguments name a group
// but no command of it.
var groupUsages = map[string]string{
	"agent":      agentGroupUsage,
	"workflow":   workflowGroupUsage,
	"git":        gitCommitValidateUsage,
	"git commit": gitCommitValidateUsage,
}

// findRoute returns the route of the longest path that prefixes args, and
// the arguments after that path.
func findRoute(args []string) (route, []string, bool) {
	if name, ok := routeAliases[args[0]]; ok {
		return routes[name], args[1:], true
	}
	for n := min(len(args), maxRouteDepth); n > 0; n-- {
		if run, ok := routes[strings.Join(args[:n], " ")]; ok {
			return run, args[n:], true
		}
	}
	return nil, nil, false
}

func runWorkflowGateCommand(decision gate.Decision, args []string, deps Dependencies) int {
	if deps.GateStore == nil {
		fmt.Fprintln(deps.Stderr, "ai-dev: internal error: human gate store unavailable")
		return 2
	}
	return RunWorkflowGate(decision, args, deps.Root, deps.GateStore, deps.Stdout, deps.Stderr)
}

func runDoctorCommand(ctx context.Context, args []string, deps Dependencies) int {
	flags := newFlagSet("doctor")
	format := flags.String("format", "text", "output format: text or json")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || (*format != "text" && *format != "json") {
		fmt.Fprintln(deps.Stderr, doctorUsage)
		return 2
	}
	reportValue := RunDoctor(ctx, deps.Executor, deps.Root)
	var err error
	if *format == "json" {
		err = report.WriteJSON(deps.Stdout, reportValue)
	} else {
		err = report.WriteText(deps.Stdout, reportValue)
	}
	if err != nil {
		fmt.Fprintf(deps.Stderr, "write report: %v\n", err)
		return 2
	}
	if reportValue.Overall == doctor.Pass {
		return 0
	}
	return 1
}

// writerIsTerminal reports whether writer is a terminal device.
func writerIsTerminal(writer io.Writer) bool {
	file, ok := writer.(*os.File)
	return ok && isTerminal(file)
}

func readerIsInteractive(reader io.Reader) bool {
	file, ok := reader.(interface {
		Stat() (os.FileInfo, error)
	})
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
