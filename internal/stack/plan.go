package stack

import (
	"bytes"
	"encoding/json"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/germanmunozs/ai-dev/internal/advise"
)

// PlanSchema is the schema of the plan file (contracts/new.md).
const PlanSchema = "ai-dev.new-plan/v1"

// Choices are a plan's resolved choices: what the developer chose, with
// the metadata defaults filled (data-model "Choices").
type Choices struct {
	Target           string   `json:"target"`
	Language         string   `json:"language"`
	LanguageVersion  string   `json:"language_version"`
	Framework        string   `json:"framework"`
	FrameworkVersion string   `json:"framework_version"`
	Build            string   `json:"build"`
	Name             string   `json:"name"`
	Group            string   `json:"group"`
	Artifact         string   `json:"artifact"`
	Package          string   `json:"package"`
	Module           string   `json:"module"`
	Dependencies     []string `json:"dependencies"`
	Components       []string `json:"components"`
	Agents           []string `json:"agents"`
	// CreatedOn dates the base constitution; set only with
	// speckit-constitution, so plans do not change by the day otherwise.
	CreatedOn string `json:"created_on"`
}

// Choice returns the stack part of the choices.
func (c Choices) Choice() Choice {
	return Choice{c.Language, c.LanguageVersion, c.Framework, c.FrameworkVersion, c.Build}
}

// Step is one filled step of a plan, run in plan order.
type Step struct {
	Kind           string   `json:"kind"`
	Program        string   `json:"program"`
	Argv           []string `json:"argv"`
	Env            []string `json:"env"`
	Workdir        string   `json:"workdir"`
	Network        bool     `json:"network"`
	ThirdPartyCode bool     `json:"third_party_code"`
	AutoAccept     string   `json:"auto_accept"`
}

// HarnessFile is one file ai-dev writes from its built-in templates.
type HarnessFile struct {
	Path             string `json:"path"`
	Component        string `json:"component"`
	Content          string `json:"content"`
	ContentDigest    string `json:"content_digest"`
	BeforeGenerators bool   `json:"before_generators"`
}

// Plan is a project plan (data-model "Project Plan").
type Plan struct {
	CatalogVersion string        `json:"catalog_version"`
	Choices        Choices       `json:"choices"`
	ProjectDir     string        `json:"project_dir"`
	Steps          []Step        `json:"steps"`
	Harness        []HarnessFile `json:"harness"`
	Warnings       []string      `json:"warnings"`
}

type planFile struct {
	SchemaVersion string `json:"schema_version"`
	PlanDigest    string `json:"plan_digest"`
	Plan          Plan   `json:"plan"`
}

// Request is what a plan is built from: the target, an absolute physical
// path, the stack, and the values given by the developer.
type Request struct {
	Target       string
	Choice       Choice
	Metadata     map[string]string
	Dependencies []string
	Components   []string
	Agents       []string
	CreatedOn    string
}

// DefaultAgents are the agents of the 003 built-in assignment, used when
// a component needs agents and none is given.
var DefaultAgents = []string{"claude-code", "codex-cli"}

// BuildPlan builds the plan of r with the built-in catalog.
func BuildPlan(r Request) (Plan, *Refusal) { return Builtin().BuildPlan(r) }

// BuildPlan builds the plan of r: the resolved choices, the filled steps
// and the warnings. It is deterministic (F017-FR-015).
func (c Catalog) BuildPlan(r Request) (Plan, *Refusal) {
	if !validTarget(r.Target) {
		return Plan{}, refuse(OutcomeUsage, "invalid_target", r.Target)
	}
	if refusal := c.Check(r.Choice); refusal != nil {
		return Plan{}, refusal
	}
	lang, _ := c.Language(r.Choice.Language)
	fw, _ := lang.Framework(r.Choice.Framework)
	metadata, refusal := ResolveMetadata(r.Choice, filepath.Base(r.Target), r.Metadata)
	if refusal != nil {
		return Plan{}, refusal
	}
	deps, refusal := resolveDependencies(fw, r.Dependencies)
	if refusal != nil {
		return Plan{}, refusal
	}
	components, refusal := resolveComponents(r.Components)
	if refusal != nil {
		return Plan{}, refusal
	}
	agents, refusal := resolveAgents(components, r.Agents)
	if refusal != nil {
		return Plan{}, refusal
	}
	if refusal := checkCreatedOn(components, r.CreatedOn); refusal != nil {
		return Plan{}, refusal
	}
	ch := r.Choice
	choices := Choices{
		Target: r.Target, Language: ch.Language, LanguageVersion: ch.LanguageVersion, Framework: ch.Framework,
		FrameworkVersion: ch.FrameworkVersion, Build: ch.Build, Name: metadata.Name, Group: metadata.Group,
		Artifact: metadata.Artifact, Package: metadata.Package, Module: metadata.Module,
		Dependencies: deps, Components: components, Agents: agents, CreatedOn: r.CreatedOn,
	}
	generator := fw.Generators[ch.Build]
	fill := filler(choices)
	plan := Plan{
		CatalogVersion: c.Version,
		Choices:        choices,
		ProjectDir:     fill(generator.ProjectDir),
		Steps:          []Step{},
		Harness:        []HarnessFile{},
	}
	unpinned := false
	for _, tmpl := range generator.Steps {
		plan.Steps = append(plan.Steps, fillStep(tmpl, choices))
		unpinned = unpinned || !tmpl.GeneratorPinned
	}
	files, edits, specKit := c.harness(choices)
	plan.Steps = append(append(plan.Steps, edits...), specKit...)
	unpinned = unpinned || len(specKit) > 0
	if slices.Contains(components, "agent-harness") {
		agentFiles, refusal := agentHarness(choices, files)
		if refusal != nil {
			return Plan{}, refusal
		}
		for _, f := range agentFiles {
			if slices.ContainsFunc(files, func(g HarnessFile) bool { return g.Path == f.Path }) {
				return Plan{}, refuse(OutcomeIncompatible, "harness_path_conflict", f.Path)
			}
		}
		files = append(files, agentFiles...)
	}
	slices.SortFunc(files, func(a, b HarnessFile) int { return strings.Compare(a.Path, b.Path) })
	plan.Harness = append(plan.Harness, files...)
	plan.Warnings = warnings(plan.Steps, unpinned)
	return plan, nil
}

// warnings are the plan's closed, sorted warning codes.
func warnings(steps []Step, unpinned bool) []string {
	w := []string{"runs_with_your_permissions"}
	for _, s := range steps {
		if s.Network {
			w = append(w, "network")
		}
		if s.ThirdPartyCode {
			w = append(w, "third_party_code")
		}
		if s.AutoAccept != "" {
			w = append(w, "auto_accept")
		}
	}
	if unpinned {
		w = append(w, "generator_unpinned")
	}
	slices.Sort(w)
	return slices.Compact(w)
}

// checkCreatedOn requires a real YYYY-MM-DD date with the base
// constitution, and none without it.
func checkCreatedOn(components []string, createdOn string) *Refusal {
	if !slices.Contains(components, "speckit-constitution") {
		if createdOn != "" {
			return refuse(OutcomeUsage, "unused_created_on", createdOn)
		}
		return nil
	}
	if d, err := time.Parse(time.DateOnly, createdOn); err != nil || d.Format(time.DateOnly) != createdOn {
		return refuse(OutcomeUsage, "invalid_created_on", createdOn)
	}
	return nil
}

func resolveDependencies(fw Framework, given []string) ([]string, *Refusal) {
	deps := []string{}
	for _, d := range given {
		if len(fw.Dependencies) == 0 {
			return nil, refuse(OutcomeUsage, "unused_dependency", d)
		}
		if !slices.Contains(fw.Dependencies, d) {
			return nil, refuse(OutcomeUsage, "unknown_dependency", d)
		}
		deps = append(deps, d)
	}
	slices.Sort(deps)
	return slices.Compact(deps), nil
}

func resolveComponents(given []string) ([]string, *Refusal) {
	components := []string{}
	for _, c := range given {
		if !slices.Contains(Components, c) {
			return nil, refuse(OutcomeUsage, "unknown_component", c)
		}
		components = append(components, c)
	}
	slices.Sort(components)
	return slices.Compact(components), nil
}

// resolveAgents returns the agents in catalog order; they are used only by
// the agent harness and Spec Kit.
func resolveAgents(components, given []string) ([]string, *Refusal) {
	needed := slices.Contains(components, "agent-harness") || slices.Contains(components, "speckit-constitution")
	if !needed {
		if len(given) > 0 {
			return nil, refuse(OutcomeUsage, "unused_agent", given[0])
		}
		return []string{}, nil
	}
	if len(given) == 0 {
		given = DefaultAgents
	}
	catalog := advise.MatrixAgents()
	for _, a := range given {
		if !slices.Contains(catalog, a) {
			return nil, refuse(OutcomeUsage, "unknown_agent", a)
		}
	}
	agents := []string{}
	for _, a := range catalog {
		if slices.Contains(given, a) {
			agents = append(agents, a)
		}
	}
	return agents, nil
}

func validTarget(target string) bool {
	slash := path.IsAbs(target) && path.Clean(target) == target && target != "/"
	// On Windows the target is a physical path such as D:\work\shop
	// (Feature 020); elsewhere filepath is path.
	native := filepath.IsAbs(target) && filepath.Clean(target) == target && filepath.Dir(target) != target
	return (slash || native) && printable(target)
}

// printable reports a string a terminal shows as it is.
func printable(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, c := range s {
		if unicode.IsControl(c) || unicode.Is(unicode.Cf, c) || c == ' ' || c == ' ' {
			return false
		}
	}
	return true
}

// canonical encodes v as one compact JSON line with a final newline, with
// the struct field order and HTML characters kept literal.
func canonical(v any) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		// Plans are plain structs, strings and slices.
		panic("stack: canonical encoding failed: " + err.Error())
	}
	return buf.Bytes()
}

func digest(s string) string { return advise.Digest([]byte(s)) }

// NeedsLanguageVersionAtApply reports whether applying plan needs the
// chosen language version installed: `uv add` needs an interpreter, and
// every uv step runs with UV_PYTHON_DOWNLOADS=never (research R-05);
// `uv init` does not. It is computed from the steps, never stored, so the
// plan and its digest do not depend on it (T052, F1).
func NeedsLanguageVersionAtApply(plan Plan) bool {
	return slices.ContainsFunc(plan.Steps, func(s Step) bool {
		return s.Program == "uv" && len(s.Argv) > 0 && s.Argv[0] == "add"
	})
}

// PlanDigest is the SHA-256 of the canonical bytes of plan.
func PlanDigest(plan Plan) string {
	return advise.Digest(bytes.TrimSuffix(canonical(plan), []byte("\n")))
}

// EncodePlanFile encodes the plan file: one canonical line and a newline.
func EncodePlanFile(plan Plan) []byte {
	return canonical(planFile{SchemaVersion: PlanSchema, PlanDigest: PlanDigest(plan), Plan: plan})
}

func refusePlan(outcome, reason string) (Plan, *Refusal) {
	return Plan{}, refuse(outcome, reason, "")
}

// ParsePlan reads a plan file strictly: bytes that are not the canonical
// encoding of what they decode to are plan_modified; anything else wrong is
// plan_invalid (data-model, validation at apply). The content is checked
// against the catalog by Reproduces.
func ParsePlan(data []byte) (Plan, *Refusal) {
	var file planFile
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&file); err != nil {
		return refusePlan("plan_invalid", "invalid_plan")
	}
	if file.SchemaVersion != PlanSchema {
		return refusePlan("plan_invalid", "schema_version")
	}
	if !bytes.Equal(canonical(file), data) {
		return refusePlan("plan_modified", "not_canonical")
	}
	if !advise.ValidDigest(file.PlanDigest) {
		return refusePlan("plan_invalid", "plan_digest")
	}
	if PlanDigest(file.Plan) != file.PlanDigest {
		return refusePlan("plan_modified", "plan_digest")
	}
	if file.Plan.CatalogVersion != CatalogVersion {
		return refusePlan("plan_invalid", "catalog_version")
	}
	if !validTarget(file.Plan.Choices.Target) {
		return refusePlan("plan_invalid", "target")
	}
	return file.Plan, nil
}

// Reproduces reports whether the built-in catalog plans exactly plan again
// from its choices, so a plan file can only run what the catalog would
// plan (owner decision 9, research R-09).
func Reproduces(plan Plan) bool {
	c := plan.Choices
	given := map[string]string{}
	metadata := map[string]string{"name": c.Name, "group": c.Group, "artifact": c.Artifact, "package": c.Package, "module": c.Module}
	for _, field := range MetadataFields(c.Choice()) {
		given[field] = metadata[field]
	}
	for field, value := range metadata {
		if _, used := given[field]; !used && value != "" {
			return false
		}
	}
	again, refusal := BuildPlan(Request{
		Target: c.Target, Choice: c.Choice(), Metadata: given,
		Dependencies: c.Dependencies, Components: c.Components, Agents: c.Agents, CreatedOn: c.CreatedOn,
	})
	return refusal == nil && bytes.Equal(canonical(again), canonical(plan))
}

// filler replaces the catalog's placeholders with the resolved choices.
func filler(c Choices) func(string) string {
	r := strings.NewReplacer(
		"{name}", c.Name, "{group}", c.Group, "{artifact}", c.Artifact, "{package}", c.Package,
		"{module}", c.Module, "{version}", c.LanguageVersion, "{framework_version}", c.FrameworkVersion,
		"{deps}", strings.Join(c.Dependencies, ","),
	)
	return r.Replace
}
