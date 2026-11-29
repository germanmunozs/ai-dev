package advise

import (
	"bytes"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// Evaluate produces the deterministic report: the same files, remotes and
// targets always give the same bytes (F016-FR-014, SC-005).
func Evaluate(root fs.FS, targets Targets, remotes []Remote, filters Filters) Report {
	r := newReader(root)
	signals := collectSignals(r, remotes)
	inventory := collectInventory(r)
	report := Report{
		SchemaVersion: ReportSchema, Outcome: "report_produced", RulesVersion: RulesVersion,
		Targets: Targets{Source: targets.Source, Agents: nonNil(slices.Clone(targets.Agents)), Reasons: nonNil(slices.Clone(targets.Reasons))},
		Filters: filters, Signals: signals,
	}
	if targets.Source == SourceConfigurationInvalid {
		report.Outcome = "configuration_invalid"
	}
	p := params{formatters: selectTools(formatters, signals), testers: selectTools(testers, signals)}
	var recs []Recommendation
	var notOffered []NotOffered
	for _, agent := range MatrixAgents() {
		if !slices.Contains(report.Targets.Agents, agent) || filters.Agent != nil && *filters.Agent != agent {
			continue
		}
		for _, kind := range Kinds {
			if filters.Kind != nil && *filters.Kind != kind {
				continue
			}
			if e, _ := entry(agent, kind); e.Status != Supported {
				notOffered = append(notOffered, NotOffered{Agent: agent, Kind: kind, Status: e.Status})
			}
		}
		for _, rl := range rules {
			if filters.Kind != nil && *filters.Kind != rl.kind {
				continue
			}
			if rec, ok := recommend(rl, agent, signals, inventory, p); ok {
				recs = append(recs, rec)
			}
		}
	}
	report.Recommendations = mergeRecommendations(recs)
	report.NotOffered = nonNil(notOffered)
	var items []Existing
	for _, item := range inventory {
		if filters.Agent != nil && *filters.Agent != item.Agent || filters.Kind != nil && *filters.Kind != item.Kind {
			continue
		}
		items = append(items, item)
	}
	report.Inventory = nonNil(items)
	return report
}

// recommend applies one rule for one agent. A kind the matrix does not
// support for the agent is never recommended (F016-FR-004).
func recommend(rl rule, agent string, signals []Signal, inventory []Existing, p params) (Recommendation, bool) {
	e, _ := entry(agent, rl.kind)
	if e.Status != Supported {
		return Recommendation{}, false
	}
	evidence, ok := rl.trigger(signals)
	if !ok {
		return Recommendation{}, false
	}
	var items []Existing
	for _, item := range inventory {
		if item.Agent == agent && item.Kind == rl.kind {
			items = append(items, item)
		}
	}
	rec := Recommendation{
		ID: rl.id + "/" + agent, Rule: rl.id, Kind: rl.kind, Action: rl.action, Agent: agent, Priority: rl.priority,
		Evidence: nonNil(slices.Clone(evidence)), Rationale: rl.rationale,
	}
	var parts []Part
	if rl.template != nil {
		parts = rl.template(agent, p)
	}
	if rl.id == "hosting-mcp" {
		hosting := evidence[0].Value
		if hosting != "github" || parts == nil {
			rec.Action, parts = "adopt", nil
			rec.Rationale += " " + hostingAdvice[hosting]
		}
	}
	readable := func(i Existing) bool { return i.Status == StatusReadable }
	switch {
	case rl.present(agent, items, p):
		rec.Status = Present
	case rec.Action == "create" && parts == nil:
		rec.Status, rec.Reason = Unknown, strPtr(reasonNoTemplate)
	default:
		rec.Status = Missing
		// A file-based kind whose existing file cannot be read cannot be
		// judged, nor added to.
		if rl.kind == Hook || rl.kind == MCPServer {
			for _, item := range items {
				if !readable(item) {
					rec.Status, rec.Reason = Unknown, item.Reason
					break
				}
			}
		}
		for _, part := range parts {
			for _, item := range items {
				if item.Path == part.Path && !readable(item) {
					rec.Status, rec.Reason = Unknown, item.Reason
				}
			}
		}
	}
	rec.Selectable = rec.Status == Missing && rec.Action == "create" && parts != nil
	rec.parts = parts
	rec.Warnings = warnings(rl, e)
	return rec, true
}

func warnings(rl rule, e MatrixEntry) []string {
	var out []string
	if rl.kind == MCPServer {
		out = append(out, "third_party_server")
	}
	if rl.kind == Hook || rl.kind == MCPServer {
		out = append(out, "runs_with_your_permissions")
	}
	if e.TrustRequired {
		out = append(out, "agent_trust_required")
	}
	if rl.id == "guard-authority-files" {
		out = append(out, "guard_not_guarantee")
	}
	return nonNil(out)
}

var priorityOrder = map[string]int{"high": 0, "medium": 1, "low": 2}

// mergeRecommendations keeps one recommendation per identifier, with the
// evidence of every rule that produced it (spec Edge Cases), and sorts by
// priority, kind and identifier (F016-FR-014).
func mergeRecommendations(recs []Recommendation) []Recommendation {
	var out []Recommendation
	for _, rec := range recs {
		i := slices.IndexFunc(out, func(o Recommendation) bool { return o.ID == rec.ID })
		if i < 0 {
			out = append(out, rec)
			i = len(out) - 1
		} else {
			out[i].Evidence = append(out[i].Evidence, rec.Evidence...)
		}
		sortSignals(out[i].Evidence)
		out[i].Evidence = slices.Compact(out[i].Evidence)
	}
	slices.SortFunc(out, func(a, b Recommendation) int {
		if c := priorityOrder[a.Priority] - priorityOrder[b.Priority]; c != 0 {
			return c
		}
		if c := kindIndex(a.Kind) - kindIndex(b.Kind); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return nonNil(out)
}

// EncodeReportJSON encodes ai-dev.advise/v1 canonically.
func EncodeReportJSON(r Report) []byte { return canonical(r) }

var sourceText = map[string]string{
	SourceProjectConfiguration: "from the project configuration",
	SourceBuiltinAssignment:    "from the built-in assignment",
	SourceAgentOption:          "from --agent",
}

var warningNotes = map[string]string{
	"third_party_server":         "a third-party server: it runs with your permissions; trust it before you add it",
	"runs_with_your_permissions": "runs with your permissions whenever the agent triggers it",
	"agent_trust_required":       "takes effect after the agent trusts this project",
	"guard_not_guarantee":        "guards the agent's file-editing tools only; not shell commands",
}

// RenderReportText renders the report for a terminal. Every value read from
// the project goes through quote (F016-FR-007, research R-11).
func RenderReportText(r Report, quote func(string) string) []byte {
	var b bytes.Buffer
	if r.Targets.Source == SourceConfigurationInvalid {
		b.WriteString("configuration_invalid: the project configuration (.ai-dev/agents.json) is invalid; use --agent ID to advise one agent\n")
		for _, reason := range r.Targets.Reasons {
			if reason.Value != "" {
				fmt.Fprintf(&b, "  reason: %s %s\n", reason.Code, quote(reason.Value))
			} else {
				fmt.Fprintf(&b, "  reason: %s\n", reason.Code)
			}
		}
	} else {
		fmt.Fprintf(&b, "Recommendations (targets: %s, %s)\n", strings.Join(r.Targets.Agents, " "), sourceText[r.Targets.Source])
	}
	if len(r.Recommendations) == 0 && r.Targets.Source != SourceConfigurationInvalid {
		b.WriteString("No recommendations.\n")
	}
	for _, rec := range r.Recommendations {
		fmt.Fprintf(&b, "[%s] %s  %s  %s  %s\n", rec.Priority, rec.ID, rec.Kind, rec.Action, rec.Status)
		if rec.Reason != nil {
			fmt.Fprintf(&b, "  status: %s (%s)\n", rec.Status, *rec.Reason)
		}
		fmt.Fprintf(&b, "  why: %s\n", rec.Rationale)
		if len(rec.Evidence) == 0 {
			b.WriteString("  evidence: none (applies to every project)\n")
		} else {
			var parts []string
			for _, s := range rec.Evidence {
				parts = append(parts, signalText(s, quote))
			}
			fmt.Fprintf(&b, "  evidence: %s\n", strings.Join(parts, ", "))
		}
		for _, w := range rec.Warnings {
			fmt.Fprintf(&b, "  note: %s\n", warningNotes[w])
		}
	}
	if len(r.NotOffered) > 0 {
		b.WriteString("Not offered:\n")
		for _, n := range r.NotOffered {
			fmt.Fprintf(&b, "  %s: %s (%s)\n", n.Agent, n.Kind, n.Status)
		}
	}
	var findings []string
	for _, item := range r.Inventory {
		for _, f := range item.Findings {
			findings = append(findings, fmt.Sprintf("  %s %s %s: %s", item.Agent, quote(f.Path), quote(f.Member), f.Check))
		}
	}
	if len(findings) > 0 {
		b.WriteString("Findings (reported, never changed):\n" + strings.Join(findings, "\n") + "\n")
	}
	writeInventoryProblems(&b, r.Inventory, quote)
	return b.Bytes()
}

// writeInventoryProblems lists each unreadable file once, with the agents
// that read it, and counts the files whose format could not be inspected
// by reason; the JSON report lists every item.
func writeInventoryProblems(b *bytes.Buffer, inventory []Existing, quote func(string) string) {
	var paths []string
	agents := map[string][]string{}
	reasons := map[string]string{}
	unknown := map[string]map[string]bool{}
	for _, item := range inventory {
		switch item.Status {
		case StatusUnreadable:
			if _, seen := agents[item.Path]; !seen {
				paths = append(paths, item.Path)
				reasons[item.Path] = *item.Reason
			}
			if !slices.Contains(agents[item.Path], item.Agent) {
				agents[item.Path] = append(agents[item.Path], item.Agent)
			}
		case StatusUnknown:
			if unknown[*item.Reason] == nil {
				unknown[*item.Reason] = map[string]bool{}
			}
			unknown[*item.Reason][item.Path] = true
		}
	}
	if len(paths) > 0 {
		b.WriteString("Unreadable (not followed, not changed):\n")
		for _, path := range paths {
			fmt.Fprintf(b, "  %s: %s (%s)\n", quote(path), reasons[path], strings.Join(agents[path], " "))
		}
	}
	var codes []string
	for reason := range unknown {
		codes = append(codes, reason)
	}
	slices.Sort(codes)
	for _, reason := range codes {
		fmt.Fprintf(b, "Not inspected for unsafe settings: %d files (%s); --format json lists them\n", len(unknown[reason]), reason)
	}
}

func signalText(s Signal, quote func(string) string) string {
	switch {
	case s.ID == "git.hosting" && s.Remote != "":
		return fmt.Sprintf("%s %s (remote %s)", s.ID, s.Value, quote(s.Remote))
	case s.ID == "git.hosting":
		return fmt.Sprintf("%s %s", s.ID, s.Value)
	case s.Line > 0:
		return fmt.Sprintf("%s %s:%d", s.ID, quote(s.File), s.Line)
	case s.File != "":
		return fmt.Sprintf("%s %s", s.ID, quote(s.File))
	}
	return s.ID
}
