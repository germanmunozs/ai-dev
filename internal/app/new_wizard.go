package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/germanmunozs/ai-dev/internal/advise"
	"github.com/germanmunozs/ai-dev/internal/gitmanager"
	"github.com/germanmunozs/ai-dev/internal/report"
	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/stackapply"
	"github.com/germanmunozs/ai-dev/internal/system"
)

const newWizardUsage = "Usage: ai-dev new [--project-dir PATH]"

// newDeps are what `ai-dev new` uses: the launcher for the generators and
// the version command, the program lookup, the operating system, and the
// terminal.
type newDeps struct {
	Launcher    system.Launcher
	LookPath    func(string) (string, error)
	GOOS        string
	Stdin       io.Reader
	Interactive bool
	Stdout      io.Writer
	Stderr      io.Writer
	Apply       stackapply.Options
	// Executor reads the Git areas the plan output must avoid; WorkingDir
	// resolves relative paths; CheckParent checks the output's filesystem.
	Executor    system.Executor
	WorkingDir  func() (string, error)
	CheckParent func(string) error
	// Today dates the base constitution (YYYY-MM-DD).
	Today func() string
	// Executable is this ai-dev binary, run for the offers of init and setup.
	Executable func() (string, error)
}

// RunNew implements `ai-dev new` (Feature 017).
func RunNew(ctx context.Context, args []string, deps Dependencies) int {
	nd := newDeps{
		Launcher:    deps.Launcher,
		LookPath:    deps.Executor.LookPath,
		GOOS:        runtime.GOOS,
		Stdin:       deps.Stdin,
		Interactive: isTerminal(deps.Stdin) && writerIsTerminal(deps.Stdout),
		Stdout:      deps.Stdout,
		Stderr:      deps.Stderr,
		Today:       func() string { return time.Now().Format(time.DateOnly) },
		Executable:  os.Executable,
		Executor:    deps.Executor,
		WorkingDir:  deps.Git.WorkingDir,
		CheckParent: gitmanager.ProductionParentCheck(deps.Git.ObserveFilesystem),
	}
	nd.Apply = stackapply.Options{LookPath: nd.LookPath, Stdout: deps.Stdout, Stderr: deps.Stderr}
	return runNewCommand(ctx, args, nd)
}

// newWizard is the line-based assistant of `ai-dev new` (research R-11),
// on the pattern of `ai-dev setup`: numbered options, the number or the
// identifier, q to cancel, an empty line for the default.
type newWizard struct {
	setupWizard
	// want asks the reader for one more line. The reader reads only when
	// asked, so no read is pending on the terminal while init or setup run.
	want chan<- struct{}
}

// readLinesOnDemand reads one line of r each time want receives, so the
// terminal can be handed to a child process between questions.
func readLinesOnDemand(r io.Reader) (chan<- struct{}, <-chan lineRead) {
	want := make(chan struct{})
	lines := make(chan lineRead)
	go func() {
		defer close(lines)
		reader := bufio.NewReader(r)
		var failed error
		for range want {
			if failed != nil {
				// After the end of input, every question gets that answer.
				lines <- lineRead{"", failed}
				continue
			}
			line, err := reader.ReadString('\n')
			failed = err
			lines <- lineRead{line, err}
		}
	}()
	return want, lines
}

// ask prints a prompt and returns the trimmed answer; the end of input and
// a cancelled context cancel, as in setup.
func (w *newWizard) ask(prompt string) (string, error) {
	fmt.Fprint(w.out, prompt)
	select {
	case <-w.ctx.Done():
		fmt.Fprintln(w.out)
		return "", errWizardCancelled
	case w.want <- struct{}{}:
	}
	select {
	case <-w.ctx.Done():
		fmt.Fprintln(w.out)
		return "", errWizardCancelled
	case read, ok := <-w.lines:
		if !ok || read.err != nil {
			return "", errWizardCancelled
		}
		return strings.TrimSpace(read.line), nil
	}
}

var errNewInvalid = errors.New("invalid")

// choose asks for one of options. An empty answer takes def, or asks again
// when there is none; an unknown answer asks again; q cancels.
func (w *newWizard) choose(title string, options []string, def string) (string, error) {
	fmt.Fprintf(w.out, "%s:\n", title)
	for i, option := range options {
		fmt.Fprintf(w.out, "  %d. %s\n", i+1, option)
	}
	prompt := "Choose (number or name, q to cancel)"
	if def != "" {
		prompt += " [" + def + "]"
	}
	for {
		answer, err := w.ask(prompt + ": ")
		if err != nil {
			return "", err
		}
		if answer == "q" {
			return "", errWizardCancelled
		}
		if answer == "" && def != "" {
			return def, nil
		}
		if picked, err := pickOptions(answer, options); err == nil && len(picked) == 1 {
			return picked[0], nil
		}
		fmt.Fprintln(w.out, "Not one of the options.")
	}
}

// chooseMany asks for several of options, comma-separated, or "none". An
// empty answer takes def.
func (w *newWizard) chooseMany(title string, options, def []string) ([]string, error) {
	fmt.Fprintf(w.out, "%s:\n", title)
	for i, option := range options {
		fmt.Fprintf(w.out, "  %d. %s\n", i+1, option)
	}
	shown := "none"
	if len(def) > 0 {
		shown = strings.Join(def, ",")
	}
	for {
		answer, err := w.ask("Choose (numbers or names, comma-separated; none; q to cancel) [" + shown + "]: ")
		if err != nil {
			return nil, err
		}
		switch answer {
		case "q":
			return nil, errWizardCancelled
		case "":
			return slices.Clone(def), nil
		case "none":
			return []string{}, nil
		}
		if picked, err := pickOptions(answer, options); err == nil {
			return picked, nil
		}
		fmt.Fprintln(w.out, "Not a list of the options.")
	}
}

// pickOptions resolves a comma-separated answer of 1-based numbers or
// exact names against options; unknown or repeated choices are invalid.
func pickOptions(answer string, options []string) ([]string, error) {
	var picked []string
	for _, field := range strings.Split(answer, ",") {
		field = strings.TrimSpace(field)
		value := ""
		if n, err := strconv.Atoi(field); err == nil && n >= 1 && n <= len(options) {
			value = options[n-1]
		} else if slices.Contains(options, field) {
			value = field
		}
		if value == "" || slices.Contains(picked, value) {
			return nil, errNewInvalid
		}
		picked = append(picked, value)
	}
	return picked, nil
}

// text asks for a free value checked by valid; an empty answer takes def,
// or asks again when there is none.
func (w *newWizard) text(prompt, def string, valid func(string) bool) (string, error) {
	if def != "" {
		prompt += " [" + def + "]"
	}
	for {
		answer, err := w.ask(prompt + ": ")
		if err != nil {
			return "", err
		}
		if answer == "q" {
			return "", errWizardCancelled
		}
		if answer == "" {
			if def == "" {
				continue
			}
			answer = def
		}
		if valid(answer) {
			return answer, nil
		}
		fmt.Fprintln(w.out, "Not a valid value.")
	}
}

// runNewWizard asks for the target, the stack, the metadata, the harness
// components and the agents, shows the plan, and creates the project only
// after the developer types the whole digest (F017-FR-017).
func runNewWizard(ctx context.Context, args []string, nd newDeps) int {
	flags := newFlagSet("new")
	projectDir := flags.String("project-dir", "", "the directory to create")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		fmt.Fprintln(nd.Stderr, newWizardUsage)
		return 2
	}
	if !nd.Interactive {
		fmt.Fprintln(nd.Stderr, "ai-dev: new: refused: interactive_terminal_required; use ai-dev new plan and ai-dev new apply")
		return 2
	}
	want, lines := readLinesOnDemand(nd.Stdin)
	defer close(want)
	w := &newWizard{setupWizard: setupWizard{ctx: ctx, lines: lines, out: nd.Stdout}, want: want}
	request, code, err := w.collect(*projectDir, nd)
	switch {
	case errors.Is(err, errWizardCancelled):
		fmt.Fprintln(nd.Stdout, "Cancelled. Nothing was created.")
		return 2
	case err != nil:
		return code
	}
	plan, refusal := stack.BuildPlan(request)
	if refusal != nil {
		fmt.Fprintf(nd.Stderr, "ai-dev: new: refused: %s %s\n", refusal.Reason, report.ShellInertQuote(refusal.Subject))
		return newRefusalExit(refusal)
	}
	if program, reference := stackapply.MissingProgram(plan, nd.LookPath); program != "" {
		fmt.Fprintf(nd.Stderr, "ai-dev: new: generator_missing: %s is not installed; see %s. Nothing was created.\n", report.ShellInertQuote(program), reference)
		return 1
	}
	writeNewPlan(nd.Stdout, plan)
	if notice := stackapply.LanguageNotice(ctx, request.Choice, nd.GOOS, nd.Launcher); notice != "" {
		fmt.Fprintf(nd.Stdout, "Notice: %s: %s %s does not seem installed; the project's own commands will need it.\n",
			notice, request.Choice.Language, request.Choice.LanguageVersion)
	}
	digest := stack.PlanDigest(plan)
	answer, err := w.ask("Type the plan digest to create the project: ")
	if err != nil || answer != digest {
		fmt.Fprintln(nd.Stdout, "Cancelled. Nothing was created.")
		return 2
	}
	result := stackapply.Apply(ctx, plan, nd.Launcher, nd.Apply)
	exit := writeNewApplyText(nd, plan, result)
	if result.Outcome == "created" {
		w.offer(nd, "Initialise Git now with ai-dev init? [y/N] ", plan.Choices.Target, "init", "--project-dir", plan.Choices.Target)
		w.offer(nd, "Configure the project's agents with ai-dev setup? [y/N] ", plan.Choices.Target, "setup")
	}
	return exit
}

// offer runs this ai-dev binary with args in the created project, exactly
// as typed there, only when the developer answers yes (F017-FR-019). The
// command keeps its own confirmations; its outcome does not change this
// one's, since the project is created.
func (w *newWizard) offer(nd newDeps, prompt, dir string, args ...string) {
	answer, err := w.ask(prompt)
	if err != nil || (answer != "y" && answer != "yes") {
		return
	}
	exe, err := nd.Executable()
	if err != nil {
		fmt.Fprintf(nd.Stderr, "ai-dev: new: cannot find the ai-dev executable to run %s\n", args[0])
		return
	}
	// The command gets the terminal's own signals, as when typed; the
	// assistant's cancellation never signals it (review M5).
	handle, err := nd.Launcher.Launch(context.WithoutCancel(w.ctx), system.Spec{Name: exe, Args: args, Dir: dir, Stdin: nd.Stdin, Stdout: nd.Stdout, Stderr: nd.Stderr})
	if err != nil {
		fmt.Fprintf(nd.Stderr, "ai-dev: new: ai-dev %s did not start\n", args[0])
		return
	}
	if status, _ := handle.Wait(); !status.Exited || status.ExitCode != 0 {
		fmt.Fprintf(nd.Stdout, "ai-dev %s ended with exit code %d.\n", args[0], status.ExitCode)
	}
}

// collect asks every question in the order of F017-FR-017. A refusal it
// reports itself comes back as errNewInvalid with the exit code.
func (w *newWizard) collect(projectDir string, nd newDeps) (stack.Request, int, error) {
	var request stack.Request
	var err error
	if projectDir == "" {
		if projectDir, err = w.text("Project directory (absent or empty)", "", func(string) bool { return true }); err != nil {
			return request, 0, err
		}
	}
	projectDir, err = nd.resolve(projectDir)
	if err != nil {
		return request, 2, errNewInvalid
	}
	target, refusal := stackapply.CheckTarget(projectDir)
	if refusal != nil {
		fmt.Fprintf(nd.Stderr, "ai-dev: new: refused: %s: %s must be absent or an empty directory whose parent exists\n",
			refusal.Outcome, report.ShellInertQuote(refusal.Subject))
		return request, 1, errNewInvalid
	}
	request.Target = target

	catalog := stack.Builtin()
	ch := &request.Choice
	if ch.Language, err = w.choose("Language", catalog.Compatible(*ch, stack.FieldLanguage), ""); err != nil {
		return request, 0, err
	}
	lang, _ := catalog.Language(ch.Language)
	versions := catalog.Compatible(*ch, stack.FieldLanguageVersion)
	def := ""
	if slices.Contains(versions, lang.Default) {
		def = lang.Default
	}
	if ch.LanguageVersion, err = w.choose("Language version", versions, def); err != nil {
		return request, 0, err
	}
	if ch.Framework, err = w.choose("Framework", catalog.Compatible(*ch, stack.FieldFramework), "none"); err != nil {
		return request, 0, err
	}
	if fwVersions := catalog.Compatible(*ch, stack.FieldFrameworkVersion); len(fwVersions) > 0 {
		if ch.FrameworkVersion, err = w.choose("Framework version", fwVersions, fwVersions[len(fwVersions)-1]); err != nil {
			return request, 0, err
		}
	}
	builds := catalog.Compatible(*ch, stack.FieldBuild)
	if ch.Build, err = w.choose("Build tool", builds, builds[0]); err != nil {
		return request, 0, err
	}

	given := map[string]string{}
	for _, field := range stack.MetadataFields(*ch) {
		def := ""
		if m, refusal := stack.ResolveMetadata(*ch, filepath.Base(target), given); refusal == nil {
			def = map[string]string{"name": m.Name, "group": m.Group, "artifact": m.Artifact, "package": m.Package, "module": m.Module}[field]
		}
		value, err := w.text("Project "+field, def, func(v string) bool {
			try := map[string]string{field: v}
			for k, x := range given {
				try[k] = x
			}
			_, refusal := stack.ResolveMetadata(*ch, filepath.Base(target), try)
			return refusal == nil
		})
		if err != nil {
			return request, 0, err
		}
		given[field] = value
	}
	request.Metadata = given

	fw, _ := lang.Framework(ch.Framework)
	if len(fw.Dependencies) > 0 {
		if request.Dependencies, err = w.chooseMany("Dependencies", fw.Dependencies, nil); err != nil {
			return request, 0, err
		}
	}
	if request.Components, err = w.chooseMany("Harness components", stack.Components, stack.Components); err != nil {
		return request, 0, err
	}
	if slices.Contains(request.Components, "agent-harness") || slices.Contains(request.Components, "speckit-constitution") {
		if request.Agents, err = w.chooseMany("Agents", advise.MatrixAgents(), stack.DefaultAgents); err != nil {
			return request, 0, err
		}
	}
	if slices.Contains(request.Components, "speckit-constitution") {
		request.CreatedOn = nd.Today()
	}
	return request, 0, nil
}

// newRefusalExit is the exit code of a planning refusal: 2 for a usage
// refusal, otherwise the contract's code for the outcome (review L4).
func newRefusalExit(refusal *stack.Refusal) int {
	if refusal.Outcome == stack.OutcomeUsage {
		return 2
	}
	return newExit(refusal.Outcome)
}

// writeNewApplyText reports an apply in text and returns its exit code
// (contracts/new.md).
func writeNewApplyText(nd newDeps, plan stack.Plan, result stackapply.Result) int {
	stdout, stderr := nd.Stdout, nd.Stderr
	if result.StagingLeft != "" {
		fmt.Fprintf(stderr, "ai-dev: new: warning: the staging folder %s could not be removed\n", report.ShellInertQuote(result.StagingLeft))
	}
	if result.Outcome == "created" {
		fmt.Fprintf(stdout, "Created %s.\n", report.ShellInertQuote(plan.Choices.Target))
		if replacedWorkingDir(nd, plan.Choices.Target) {
			fmt.Fprintln(stdout, "The project replaced the directory you are in; run `cd .` to see it.")
		}
		return 0
	}
	line := "ai-dev: new: " + result.Outcome
	if result.Subject != "" {
		line += ": " + report.ShellInertQuote(result.Subject)
	}
	for _, s := range result.Steps {
		if s.ExitCode != 0 {
			line += fmt.Sprintf(" (%s exited %d)", report.ShellInertQuote(s.Program), s.ExitCode)
		}
	}
	fmt.Fprintln(stderr, line+". Nothing was created.")
	return newApplyExit(result.Outcome)
}

// replacedWorkingDir reports whether the target was the working directory,
// which the final rename replaced: a shell there sees the old, empty
// directory until it changes into it again (review L1).
func replacedWorkingDir(nd newDeps, target string) bool {
	wd, err := nd.workingDir()
	return err == nil && physicalPath(wd) == target
}

// newApplyExit is the exit code of an apply outcome.
func newApplyExit(outcome string) int {
	switch outcome {
	case "created":
		return 0
	case "internal_failure", "cancelled":
		return 2
	}
	return 1
}
