package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"

	"github.com/germanmunozs/ai-dev/internal/advise"
	"github.com/germanmunozs/ai-dev/internal/adviseapply"
	"github.com/germanmunozs/ai-dev/internal/agent"
	"github.com/germanmunozs/ai-dev/internal/execution"
	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/planoutput"
	"github.com/germanmunozs/ai-dev/internal/projectconfig"
	"github.com/germanmunozs/ai-dev/internal/report"
	"github.com/germanmunozs/ai-dev/internal/selection"
	"github.com/germanmunozs/ai-dev/internal/system"
)

const (
	adviseUsage             = "Usage: ai-dev advise [--format text|json] [--kind <kind>] [--agent <id>] [--ask <id>]"
	adviseCapabilitiesUsage = "Usage: ai-dev advise capabilities [--format text|json] [--agent <id>] [--kind <kind>]"
	advisePlanUsage         = "Usage: ai-dev advise plan --select <id> [--select <id>]... --output <file> [--format text|json]"
	adviseApplyUsage        = "Usage: ai-dev advise apply --plan <file> --confirm-plan sha256:<digest> [--format text|json]"
)

// The Git reads of plan and apply (research R-08): the project's Git areas
// and its linked worktrees, both read-only and starting no editor or pager.
var (
	gitAreasArgs     = []string{"rev-parse", "--path-format=absolute", "--show-toplevel", "--git-dir", "--git-common-dir"}
	worktreeListArgs = []string{"worktree", "list", "--porcelain"}
)

// adviseApplyGOOS is the platform apply checks; tests replace it.
var adviseApplyGOOS = runtime.GOOS

// maxPlanFile bounds the plan file apply reads.
const maxPlanFile = 64 << 20

// remoteURLsArgs is the only process advise starts: a read-only Git
// configuration read that starts no editor or pager (F016-FR-015, R-07).
var remoteURLsArgs = []string{"config", "--get-regexp", `^remote\..*\.url$`}

// RunAdvise implements "ai-dev advise" (Feature 016). It writes nothing and
// starts only the Git remote read; it reads the project through deps.Root.
func RunAdvise(ctx context.Context, args []string, deps Dependencies) int {
	// SIGTERM, and SIGHUP when the terminal closes, cancel like the
	// terminal's SIGINT, which the entrypoint already turns into
	// cancellation, so an agent started by --ask is stopped with ai-dev.
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	if len(args) > 0 {
		switch args[0] {
		case "capabilities":
			return runAdviseCapabilities(args[1:], deps)
		case "plan":
			return runAdvisePlan(ctx, args[1:], deps)
		case "apply":
			return runAdviseApply(ctx, args[1:], deps)
		}
	}
	format, filters, ask, ok := parseAdviseReportOptions(args)
	if !ok {
		fmt.Fprintln(deps.Stderr, adviseUsage)
		return 2
	}
	result := evaluateAdvice(ctx, deps.Root, deps.Executor, filters)
	if format == "json" {
		deps.Stdout.Write(advise.EncodeReportJSON(result))
	} else {
		deps.Stdout.Write(advise.RenderReportText(result, report.ShellInertQuote))
	}
	code := 0
	if result.Outcome == "configuration_invalid" {
		code = 1
	}
	if ask != "" && askAgent(ctx, ask, deps) != 0 {
		code = 1
	}
	return code
}

// evaluateAdvice is the report of ai-dev advise; the cockpit's Advisor area
// uses it too (016 R-13).
func evaluateAdvice(ctx context.Context, root fs.FS, executor system.Executor, filters advise.Filters) advise.Report {
	return advise.Evaluate(root, adviseTargets(root, filters.Agent), readRemotes(ctx, executor), filters)
}

// parseAdviseReportOptions parses the report's options: those of
// parseAdviseOptions and --ask, a catalog identifier given at most once
// and only with --format text (R-10).
func parseAdviseReportOptions(args []string) (string, advise.Filters, string, bool) {
	var ask onceValue
	format, filters, ok := parseAdviseOptionsWith("advise", args, func(flags *flag.FlagSet) { flags.Var(&ask, "ask", "") })
	if !ok || ask.set && (format != "text" || !agent.Known(agent.ID(ask.value))) {
		return "", advise.Filters{}, "", false
	}
	return format, filters, ask.value, true
}

// askAgent prints the fixed header, then runs the agent with the fixed
// instruction through the same execution as agent run; its 002 outcome
// decides the result (F016-FR-016, F016-FR-017).
func askAgent(ctx context.Context, id string, deps Dependencies) int {
	label := id
	for _, a := range agent.Catalog() {
		if string(a.ID) == id {
			label = a.DisplayLabel
		}
	}
	io.WriteString(deps.Stdout, advise.AskHeader(label))
	workdir, err := adviseWorkingDir(deps)
	result := execution.Report{RequestedAgentID: id, Outcome: execution.ExecutionFailed}
	if err != nil {
		result.Explanation = fmt.Sprintf("determine current working directory: %v", err)
	} else {
		result = runCatalogAgent(ctx, deps.Executor, deps.Launcher, deps.Stdin, workdir, id, advise.AskInstruction, deps.Stdout, deps.Stderr)
	}
	return finishAgentRun("text", result, deps.Stdout, deps.Stderr)
}

func runAdviseCapabilities(args []string, deps Dependencies) int {
	format, filters, ok := parseAdviseOptions("advise capabilities", args)
	if !ok {
		fmt.Fprintln(deps.Stderr, adviseCapabilitiesUsage)
		return 2
	}
	entries := advise.Capabilities(filters)
	if format == "json" {
		deps.Stdout.Write(advise.EncodeCapabilitiesJSON(entries))
	} else {
		deps.Stdout.Write(advise.RenderCapabilitiesText(entries))
	}
	return 0
}

// onceValue is a string option that may be given at most once.
type onceValue struct {
	value string
	set   bool
}

func (o *onceValue) String() string { return o.value }

func (o *onceValue) Set(v string) error {
	if o.set {
		return errors.New("given twice")
	}
	o.value, o.set = v, true
	return nil
}

// parseAdviseOptions parses --format, --kind and --agent; a repeated,
// unknown or empty value is a usage error.
func parseAdviseOptions(name string, args []string) (string, advise.Filters, bool) {
	return parseAdviseOptionsWith(name, args, nil)
}

// parseAdviseOptionsWith is parseAdviseOptions with extra options.
func parseAdviseOptionsWith(name string, args []string, extra func(*flag.FlagSet)) (string, advise.Filters, bool) {
	flags := newFlagSet(name)
	if extra != nil {
		extra(flags)
	}
	format := &onceValue{value: "text"}
	var kind, agentID onceValue
	flags.Var(format, "format", "")
	flags.Var(&kind, "kind", "")
	flags.Var(&agentID, "agent", "")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || (format.value != "text" && format.value != "json") {
		return "", advise.Filters{}, false
	}
	var filters advise.Filters
	if kind.set {
		k, ok := advise.ParseKind(kind.value)
		if !ok {
			return "", advise.Filters{}, false
		}
		filters.Kind = &k
	}
	if agentID.set {
		if !agent.Known(agent.ID(agentID.value)) {
			return "", advise.Filters{}, false
		}
		id := agentID.value
		filters.Agent = &id
	}
	return format.value, filters, true
}

// adviseTargets resolves the agents recommendations are for: --agent, the
// valid project configuration (011), or the built-in assignment (003) when
// there is none (F016-FR-013).
func adviseTargets(root fs.FS, agentOption *string) advise.Targets {
	if agentOption != nil {
		return advise.Targets{Source: advise.SourceAgentOption, Agents: []string{*agentOption}}
	}
	config, state, reasons := projectconfig.Load(root)
	switch state {
	case projectconfig.Valid:
		var agents []string
		for _, id := range config.Agents() {
			agents = append(agents, string(id))
		}
		return advise.Targets{Source: advise.SourceProjectConfiguration, Agents: agents}
	case projectconfig.Invalid:
		var out []advise.TargetReason
		for _, r := range reasons {
			out = append(out, advise.TargetReason{Code: r.Code, Value: r.Value})
		}
		return advise.Targets{Source: advise.SourceConfigurationInvalid, Reasons: out}
	}
	builtin := selection.BuiltIn()
	var agents []string
	for _, a := range agent.Catalog() {
		for _, r := range projectconfig.Roles() {
			if id, ok := builtin.AgentFor(r); ok && id == a.ID && !slices.Contains(agents, string(id)) {
				agents = append(agents, string(id))
			}
		}
	}
	return advise.Targets{Source: advise.SourceBuiltinAssignment, Agents: agents}
}

// readRemotes runs the Git remote read; any failure, including Git missing
// or no remotes, gives none. The output never reaches a report or error.
func readRemotes(ctx context.Context, executor system.Executor) []advise.Remote {
	if executor == nil {
		return nil
	}
	out, err := executor.Run(ctx, "git", remoteURLsArgs...)
	if err != nil {
		return nil
	}
	return advise.ParseRemotes(out)
}

// selections is the repeatable --select option; an empty or repeated
// identifier is a usage error.
type selections []string

func (s *selections) String() string { return strings.Join(*s, " ") }

func (s *selections) Set(v string) error {
	if v == "" || slices.Contains(*s, v) {
		return errors.New("empty or repeated")
	}
	*s = append(*s, v)
	return nil
}

// runAdvisePlan writes the plan of the selected recommendations outside the
// project, under 008's plan-output rules (F016-FR-018, research R-08). It
// writes nothing in the project.
func runAdvisePlan(ctx context.Context, args []string, deps Dependencies) int {
	flags := newFlagSet("advise plan")
	format := &onceValue{value: "text"}
	var output onceValue
	var selected selections
	flags.Var(format, "format", "")
	flags.Var(&output, "output", "")
	flags.Var(&selected, "select", "")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || (format.value != "text" && format.value != "json") ||
		len(selected) == 0 || !output.set || output.value == "" {
		fmt.Fprintln(deps.Stderr, advisePlanUsage)
		return 2
	}
	plan, refusal := advise.BuildPlan(selectionReport(ctx, deps, selected), selected, deps.Root)
	areas, repository := readGitAreas(ctx, deps.Executor, true)
	if refusal != nil {
		return writeAdviseResult(deps, format.value, withGit(advise.Refused(*refusal), repository), nil)
	}
	workingDir, err := adviseWorkingDir(deps)
	if err != nil {
		fmt.Fprintf(deps.Stderr, "ai-dev: advise plan: %v\n", err)
		return 2
	}
	plan.Project = physicalPath(workingDir)
	written, rejection := planoutput.Write(planoutput.Request{
		Path:        output.value,
		WorkingDir:  workingDir,
		Prohibited:  append([]string{physicalPath(workingDir)}, areas...),
		CheckPath:   gitmanager.CheckPathBytes,
		CheckParent: planOutputParentCheck(deps.Git.ObserveFilesystem),
		CheckName:   planOutputNameCheck,
	}, advise.EncodePlanFile(plan))
	if rejection != nil {
		return writeAdviseResult(deps, format.value, withGit(advise.Refused(advise.Refusal{Outcome: rejection.Reason, Reason: rejection.Code}), repository), nil)
	}
	result := withGit(advise.NewApplyResult("plan_written"), repository)
	digest := advise.PlanDigest(plan)
	result.PlanDigest, result.Output = &digest, &written
	return writeAdviseResult(deps, format.value, result, &plan)
}

// selectionReport evaluates the project for the agents the selection
// names, whatever the project configuration says: each identifier names its
// one agent. plan builds from it, and apply checks each target against it.
func selectionReport(ctx context.Context, deps Dependencies, selected []string) advise.Report {
	var agents []string
	for _, id := range selected {
		if _, agentID, ok := strings.Cut(id, "/"); ok && advise.KnownAgent(agentID) && !slices.Contains(agents, agentID) {
			agents = append(agents, agentID)
		}
	}
	targets := advise.Targets{Source: advise.SourceAgentOption, Agents: agents}
	return advise.Evaluate(deps.Root, targets, readRemotes(ctx, deps.Executor), advise.Filters{})
}

// sameDirectory reports whether a and b are the same directory, by
// identity, so letter case and links do not matter.
func sameDirectory(a, b string) bool {
	ai, errA := os.Stat(a)
	bi, errB := os.Stat(b)
	return errA == nil && errB == nil && ai.IsDir() && os.SameFile(ai, bi)
}

// runAdviseApply writes the confirmed plan into the project, atomically per
// file (F016-FR-021, F016-FR-022, research R-09). Nothing is staged.
func runAdviseApply(ctx context.Context, args []string, deps Dependencies) int {
	flags := newFlagSet("advise apply")
	format := &onceValue{value: "text"}
	var planPath, confirm onceValue
	flags.Var(format, "format", "")
	flags.Var(&planPath, "plan", "")
	flags.Var(&confirm, "confirm-plan", "")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || (format.value != "text" && format.value != "json") ||
		!planPath.set || planPath.value == "" || !advise.ValidDigest(confirm.value) {
		fmt.Fprintln(deps.Stderr, adviseApplyUsage)
		return 2
	}
	if adviseApplyGOOS != "darwin" && adviseApplyGOOS != "linux" && adviseApplyGOOS != "windows" {
		return writeAdviseResult(deps, format.value, advise.Refused(advise.Refusal{Outcome: "platform_unsupported"}), nil)
	}
	workingDir, err := adviseWorkingDir(deps)
	if err != nil {
		fmt.Fprintf(deps.Stderr, "ai-dev: advise apply: %v\n", err)
		return 2
	}
	_, repository := readGitAreas(ctx, deps.Executor, false)
	data, err := readAdvisePlanFile(workingDir, planPath.value)
	if err != nil {
		return writeAdviseResult(deps, format.value, withGit(advise.Refused(advise.Refusal{Outcome: "plan_invalid", Reason: "unreadable"}), repository), nil)
	}
	plan, refusal := advise.ParsePlan(data)
	if refusal != nil {
		return writeAdviseResult(deps, format.value, withGit(advise.Refused(*refusal), repository), nil)
	}
	if advise.PlanDigest(plan) != confirm.value {
		return writeAdviseResult(deps, format.value, withGit(advise.Refused(advise.Refusal{Outcome: "digest_mismatch"}), repository), nil)
	}
	// A plan applies only in the directory it was made in (review M2).
	if !sameDirectory(plan.Project, workingDir) {
		return writeAdviseResult(deps, format.value, withGit(advise.Refused(advise.Refusal{Outcome: "project_mismatch"}), repository), nil)
	}
	root, err := os.OpenRoot(workingDir)
	if err != nil {
		fmt.Fprintf(deps.Stderr, "ai-dev: advise apply: %v\n", err)
		return 2
	}
	defer root.Close()
	// Each target apply writes must be what the rules plan for the project
	// now, so a plan file cannot write anything else (review H1).
	report := selectionReport(ctx, deps, plan.Selected)
	reproduces := func(t advise.Target) bool { return advise.Reproduces(report, plan.Selected, deps.Root, t) }
	return writeAdviseResult(deps, format.value, withGit(adviseapply.Apply(root, plan, reproduces), repository), nil)
}

func withGit(r advise.ApplyResult, repository bool) advise.ApplyResult {
	r.Git = advise.GitNotRepository
	if repository {
		r.Git = advise.GitRepository
	}
	return r
}

// writeAdviseResult prints a plan or apply result, with the plan itself
// before a plan_written text, and returns its exit code.
func writeAdviseResult(deps Dependencies, format string, r advise.ApplyResult, plan *advise.Plan) int {
	if format == "json" {
		deps.Stdout.Write(advise.EncodeApplyJSON(r))
	} else {
		if plan != nil {
			deps.Stdout.Write(advise.RenderPlanText(*plan, report.ShellInertQuote))
		}
		deps.Stdout.Write(advise.RenderApplyText(r, report.ShellInertQuote))
	}
	return adviseResultExit(r)
}

// adviseResultExit maps an outcome to the contract's exit code.
func adviseResultExit(r advise.ApplyResult) int {
	switch r.Outcome {
	case "plan_written", "applied", "already_applied":
		return 0
	case "partially_applied":
		if r.Interrupted {
			return 2
		}
		return 0
	case "output_exists", "unsafe_output_path", "output_failed", "write_failed":
		return 2
	}
	return 1
}

func adviseWorkingDir(deps Dependencies) (string, error) {
	if deps.Git.WorkingDir != nil {
		return deps.Git.WorkingDir()
	}
	return os.Getwd()
}

func physicalPath(p string) string {
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		return resolved
	}
	return p
}

// readGitAreas runs the read-only Git area reads of research R-08. Any
// failure means the project is not a Git repository; its output never
// reaches a result. With worktrees, linked worktrees are read too.
func readGitAreas(ctx context.Context, executor system.Executor, worktrees bool) ([]string, bool) {
	if executor == nil {
		return nil, false
	}
	out, err := executor.Run(ctx, "git", gitAreasArgs...)
	if err != nil {
		return nil, false
	}
	var areas []string
	for _, line := range strings.Split(out, "\n") {
		if line != "" {
			areas = append(areas, physicalPath(line))
		}
	}
	if worktrees {
		if list, err := executor.Run(ctx, "git", worktreeListArgs...); err == nil {
			for _, line := range strings.Split(list, "\n") {
				if p, ok := strings.CutPrefix(line, "worktree "); ok && p != "" {
					areas = append(areas, physicalPath(p))
				}
			}
		}
	}
	return areas, true
}

// readAdvisePlanFile reads at most maxPlanFile bytes of the plan, a path relative
// to the working directory unless absolute.
func readAdvisePlanFile(workingDir, name string) ([]byte, error) {
	if !filepath.IsAbs(name) {
		name = filepath.Join(workingDir, name)
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxPlanFile+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxPlanFile {
		return nil, errors.New("the plan file is too large")
	}
	return data, nil
}
