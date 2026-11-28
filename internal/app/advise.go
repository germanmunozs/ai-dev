package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/germanmunozs/ai-dev/internal/advise"
	"github.com/germanmunozs/ai-dev/internal/agent"
	"github.com/germanmunozs/ai-dev/internal/projectconfig"
	"github.com/germanmunozs/ai-dev/internal/report"
	"github.com/germanmunozs/ai-dev/internal/selection"
	"github.com/germanmunozs/ai-dev/internal/system"
)

const (
	adviseUsage             = "Usage: ai-dev advise [--format text|json] [--kind <kind>] [--agent <id>]"
	adviseCapabilitiesUsage = "Usage: ai-dev advise capabilities [--format text|json] [--agent <id>] [--kind <kind>]"
)

// remoteURLsArgs is the only process advise starts: a read-only Git
// configuration read that starts no editor or pager (F016-FR-015, R-07).
var remoteURLsArgs = []string{"config", "--get-regexp", `^remote\..*\.url$`}

// RunAdvise implements "ai-dev advise" (Feature 016). It writes nothing and
// starts only the Git remote read; it reads the project through deps.Root.
func RunAdvise(ctx context.Context, args []string, deps Dependencies) int {
	if len(args) > 0 && args[0] == "capabilities" {
		return runAdviseCapabilities(args[1:], deps)
	}
	format, filters, ok := parseAdviseOptions("advise", args)
	if !ok {
		fmt.Fprintln(deps.Stderr, adviseUsage)
		return 2
	}
	targets := adviseTargets(deps.Root, filters.Agent)
	result := advise.Evaluate(deps.Root, targets, readRemotes(ctx, deps.Executor), filters)
	if format == "json" {
		deps.Stdout.Write(advise.EncodeReportJSON(result))
	} else {
		deps.Stdout.Write(advise.RenderReportText(result, report.ShellInertQuote))
	}
	if result.Outcome == "configuration_invalid" {
		return 1
	}
	return 0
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
	flags := newFlagSet(name)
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
