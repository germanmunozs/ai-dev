package app

import (
	"fmt"
	"io"
	"io/fs"
	"runtime"
	"strings"

	"github.com/germanmunozs/ai-dev/internal/agent"
	"github.com/germanmunozs/ai-dev/internal/guide"
	"github.com/germanmunozs/ai-dev/internal/report"
	"github.com/germanmunozs/ai-dev/internal/sdd"
	"github.com/germanmunozs/ai-dev/internal/selection"
	"github.com/germanmunozs/ai-dev/internal/system"
)

const workflowGuideUsage = "Usage: ai-dev workflow guide [--format text|json] [--shell posix|powershell] <feature-id>"

// defaultGuideShell is the shell guide templates are written for unless
// --shell says otherwise: PowerShell on Windows, POSIX elsewhere
// (F020-FR-012). Tests replace it.
var defaultGuideShell = guideShellFor(runtime.GOOS)

func guideShellFor(goos string) report.Shell {
	if goos == "windows" {
		return report.ShellPowerShell
	}
	return report.ShellPOSIX
}

// RunWorkflowGuide evaluates and reports one read-only guidance request. The
// executor is reached only through the 003 selector's registry, which uses
// executable lookup alone; guidance starts no process and reads no stdin.
// The role assignment in effect comes from the Feature 011 project
// configuration (A2).
func RunWorkflowGuide(args []string, root fs.FS, executor system.Executor, stdout, stderr io.Writer) int {
	return runWorkflowGuide(args, root, stdout, stderr, func(root fs.FS, featureID string) guide.Report {
		assignment, _, _, _ := loadAssignment(root)
		return guide.Evaluate(root, featureID, selection.NewSelectorFor(agent.NewRegistry(executor), assignment))
	})
}

func runWorkflowGuide(args []string, root fs.FS, stdout, stderr io.Writer, evaluate func(fs.FS, string) guide.Report) int {
	release := brokenPipeAsError()
	defer release()

	usage := func() { fmt.Fprintln(stderr, workflowGuideUsage) }
	flags := newFlagSet("workflow guide")
	format := flags.String("format", "text", "output format: text or json")
	shell := flags.String("shell", string(defaultGuideShell), "shell the templates are for: posix or powershell")
	if err := flags.Parse(args); err != nil || flags.NArg() != 1 || (*format != "text" && *format != "json") ||
		(*shell != string(report.ShellPOSIX) && *shell != string(report.ShellPowerShell)) {
		usage()
		return 2
	}
	featureID := flags.Arg(0)
	if strings.TrimSpace(featureID) == "" {
		usage()
		return 2
	}

	guideReport := evaluate(root, featureID)
	if !guideReport.Valid() {
		fmt.Fprintf(stderr, "ai-dev: internal error: workflow guide report cannot be rendered for feature %q\n", featureID)
		return 2
	}
	var err error
	if *format == "json" {
		err = report.WriteGuideJSONShell(stdout, guideReport, report.Shell(*shell))
	} else {
		err = report.WriteGuideTextShell(stdout, guideReport, report.Shell(*shell))
	}
	if err != nil {
		fmt.Fprintf(stderr, "write workflow guide report: %v\n", err)
		return 2
	}
	if guideReport.Outcome == sdd.StepRecommended || guideReport.Outcome == sdd.WorkflowTerminal {
		return 0
	}
	return 1
}
