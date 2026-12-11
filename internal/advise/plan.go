package advise

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The plan and apply schemas (contracts/advise.md).
const (
	PlanSchema  = "ai-dev.advise-plan/v1"
	ApplySchema = "ai-dev.advise-apply/v1"
)

// Plan is the value of the plan file's plan member: exactly what apply
// writes (data-model Extension Plan). Project is the physical directory the
// plan was made in; apply refuses to run anywhere else.
type Plan struct {
	RulesVersion string   `json:"rules_version"`
	Project      string   `json:"project"`
	Selected     []string `json:"selected"`
	Targets      []Target `json:"targets"`
}

// Target is one file of a plan, with its whole content after the change.
type Target struct {
	Path          string   `json:"path"`
	IDs           []string `json:"ids"`
	Operation     string   `json:"operation"`
	Observed      string   `json:"observed"`
	Content       string   `json:"content"`
	ContentDigest string   `json:"content_digest"`
	Executes      []string `json:"executes"`
	EnvRefs       []string `json:"env_refs"`
	Warnings      []string `json:"warnings"`
}

// The target operations, and the observed value of a file that is absent.
const (
	OperationCreate = "create"
	OperationAdd    = "add"
	ObservedAbsent  = "absent"
)

type planFile struct {
	SchemaVersion string `json:"schema_version"`
	PlanDigest    string `json:"plan_digest"`
	Plan          Plan   `json:"plan"`
}

// Refusal is why a plan cannot be built or a plan file cannot be used.
// Outcome is the contract's outcome; Reason the detail code; Subject the
// recommendation id or the target path it concerns, untrusted when it comes
// from a plan file.
type Refusal struct {
	Outcome string
	Reason  string
	Subject string
}

func refuseSelection(reason, subject string) *Refusal {
	return &Refusal{Outcome: "selection_refused", Reason: reason, Subject: subject}
}

// Digest is the "sha256:<hex>" form of data's SHA-256.
func Digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// PlanDigest is the SHA-256 of the canonical bytes of plan (research R-08).
func PlanDigest(plan Plan) string { return Digest([]byte(jsonText(plan))) }

// EncodePlanFile encodes the plan file: one canonical line and a newline.
func EncodePlanFile(plan Plan) []byte {
	return canonical(planFile{SchemaVersion: PlanSchema, PlanDigest: PlanDigest(plan), Plan: plan})
}

// building is one target while the plan is built.
type building struct {
	target Target
	exists bool
	data   []byte
	form   string // "whole", "json" or "toml"
	whole  *string
	adds   []idAdd
	toml   []string
}

type idAdd struct {
	id  string
	add JSONAdd
}

// BuildPlan plans the selected recommendations of report: every file they
// create, or the additions to an existing JSON file, computed now so the
// digest covers exactly what apply writes (F016-FR-018, F016-FR-023,
// research R-09). root is the project, read as in Evaluate.
func BuildPlan(report Report, selected []string, root fs.FS) (Plan, *Refusal) {
	ids, recs, refusal := selectedRecommendations(report, selected, "")
	if refusal != nil {
		return Plan{}, refusal
	}
	targets, refusal := buildTargets(recs, root, "")
	if refusal != nil {
		return Plan{}, refusal
	}
	return Plan{RulesVersion: report.RulesVersion, Selected: ids, Targets: targets}, nil
}

// Reproduces reports whether planning selected over root, as BuildPlan
// does, gives exactly the target t. apply calls it for every target it is
// about to write, so a plan file can only write what the rules plan for
// this project now (review H1). Only the recommendations with a part at
// t's path must be selectable, so targets already written by an
// interrupted apply do not stop the others.
func Reproduces(report Report, selected []string, root fs.FS, t Target) bool {
	_, recs, refusal := selectedRecommendations(report, selected, t.Path)
	if refusal != nil {
		return false
	}
	targets, refusal := buildTargets(recs, root, t.Path)
	return refusal == nil && len(targets) == 1 && jsonText(targets[0]) == jsonText(t)
}

// selectedRecommendations checks the selection and returns it sorted with
// its recommendations. A recommendation must be selectable, or, when only
// is set, only if it has a part at that path.
func selectedRecommendations(report Report, selected []string, only string) ([]string, []Recommendation, *Refusal) {
	ids := slices.Clone(selected)
	slices.Sort(ids)
	if len(ids) == 0 {
		return nil, nil, refuseSelection("no_selection", "")
	}
	for i := 1; i < len(ids); i++ {
		if ids[i] == ids[i-1] {
			return nil, nil, refuseSelection("duplicate_id", ids[i])
		}
	}
	var recs []Recommendation
	for _, id := range ids {
		i := slices.IndexFunc(report.Recommendations, func(r Recommendation) bool { return r.ID == id })
		if i < 0 {
			return nil, nil, refuseSelection("unknown_id", id)
		}
		rec := report.Recommendations[i]
		relevant := only == "" || slices.ContainsFunc(rec.parts, func(p Part) bool { return p.Path == only })
		if relevant && !rec.Selectable {
			return nil, nil, refuseSelection("not_selectable", id)
		}
		recs = append(recs, rec)
	}
	return ids, recs, nil
}

// buildTargets computes the targets of recs, sorted by path; with only
// set, the target at that path alone. Each target depends only on its own
// file and parts, so it is the same either way.
func buildTargets(recs []Recommendation, root fs.FS, only string) ([]Target, *Refusal) {
	r := newReader(root)
	targets := map[string]*building{}
	for _, rec := range recs {
		for _, part := range rec.parts {
			if only != "" && part.Path != only {
				continue
			}
			b, ok := targets[part.Path]
			if !ok {
				b = &building{target: Target{Path: part.Path}}
				if refusal := b.observe(r, rec.ID); refusal != nil {
					return nil, refusal
				}
				targets[part.Path] = b
			}
			if part.IfAbsent && b.exists {
				continue
			}
			if refusal := b.addPart(rec.ID, part); refusal != nil {
				return nil, refusal
			}
			b.target.IDs = appendNew(b.target.IDs, rec.ID)
			b.target.Executes = appendNew(b.target.Executes, part.Executes...)
			b.target.EnvRefs = appendNew(b.target.EnvRefs, part.EnvRefs...)
			b.target.Warnings = appendNew(b.target.Warnings, rec.Warnings...)
		}
	}
	out := []Target{}
	for _, b := range targets {
		if len(b.target.IDs) == 0 {
			continue // only parts planned when the file is absent
		}
		if refusal := b.finish(); refusal != nil {
			return nil, refusal
		}
		out = append(out, b.target)
	}
	slices.SortFunc(out, func(a, b Target) int { return strings.Compare(a.Path, b.Path) })
	return out, nil
}

// observe records whether the target exists, and its bytes when it does.
func (b *building) observe(r *reader, id string) *Refusal {
	_, reason, err := r.lstat(b.target.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if reason != "" {
		return refuseSelection(reason, id)
	}
	data, reason := r.read(b.target.Path, MaxJSONFile, false)
	if reason != "" {
		return refuseSelection(reason, id)
	}
	b.exists, b.data = true, data
	return nil
}

func (b *building) addPart(id string, part Part) *Refusal {
	form := "whole"
	switch {
	case part.Adds != nil:
		form = "json"
	case part.TOMLAppend != "":
		form = "toml"
	}
	if b.form != "" && b.form != form {
		return refuseSelection("target_conflict", id)
	}
	b.form = form
	switch form {
	case "whole":
		if b.exists {
			if structuredUnreadable(part.Path) {
				return refuseSelection(reasonFormat, id)
			}
			return refuseSelection("entry_exists", id)
		}
		if b.whole != nil && *b.whole != part.Create {
			return refuseSelection("target_conflict", id)
		}
		b.whole = &part.Create
	case "json":
		if b.exists && !strictJSONPath(part.Path) {
			return refuseSelection(reasonFormat, id)
		}
		for _, add := range part.Adds {
			b.adds = append(b.adds, idAdd{id, add})
		}
	case "toml":
		if b.exists {
			return refuseSelection(reasonFormat, id)
		}
		b.toml = append(b.toml, part.TOMLAppend)
	}
	return nil
}

// finish computes the target's content, operation and digests.
func (b *building) finish() *Refusal {
	t := &b.target
	t.Operation, t.Observed = OperationCreate, ObservedAbsent
	if b.exists {
		t.Operation, t.Observed = OperationAdd, Digest(b.data)
	}
	switch b.form {
	case "whole":
		t.Content = *b.whole
	case "toml":
		t.Content = strings.Join(b.toml, "\n")
	case "json":
		doc := &node{kind: 'o'}
		if b.exists {
			parsed, err := decodeStrict(b.data)
			if err != nil || !utf8.Valid(b.data) || parsed.kind != 'o' {
				return refuseSelection(reasonFormat, b.adds[0].id)
			}
			doc = parsed
		}
		for _, a := range b.adds {
			if reason := addJSON(doc, a.add); reason != "" {
				return refuseSelection(reason, a.id)
			}
		}
		t.Content = encodeIndented(doc)
	}
	t.ContentDigest = Digest([]byte(t.Content))
	t.IDs, t.Executes, t.EnvRefs = nonNil(t.IDs), nonNil(t.Executes), nonNil(t.EnvRefs)
	slices.Sort(t.Warnings)
	t.Warnings = nonNil(t.Warnings)
	return nil
}

func appendNew(list []string, values ...string) []string {
	for _, v := range values {
		if !slices.Contains(list, v) {
			list = append(list, v)
		}
	}
	return list
}

// strictJSONPath reports a file whose format is plain JSON in the matrix;
// a JSONC location, such as opencode.json, is never added to (R-02).
func strictJSONPath(p string) bool {
	if path.Ext(p) != ".json" {
		return false
	}
	for _, e := range matrix {
		for _, location := range e.Locations {
			if location == p && e.Format != "json" {
				return false
			}
		}
	}
	return true
}

func structuredUnreadable(p string) bool {
	switch path.Ext(p) {
	case ".toml", ".jsonc", ".json":
		return true
	}
	return false
}

// addJSON adds one member, or one array element, to doc, creating the
// missing containers at the end of their objects (research R-09 point 4).
func addJSON(doc *node, add JSONAdd) string {
	value, err := decodeStrict([]byte(add.Value))
	if err != nil {
		return reasonFormat
	}
	container := doc
	for i, key := range add.Container {
		last := i == len(add.Container)-1
		next := container.member(key)
		if next == nil {
			for _, k := range container.keys {
				if strings.EqualFold(k, key) {
					return reasonFormat
				}
			}
			next = &node{kind: 'o'}
			if last && add.Member == "" {
				next = &node{kind: 'a'}
			}
			container.keys = append(container.keys, key)
			container.vals = append(container.vals, next)
		}
		container = next
	}
	if add.Member == "" {
		if container.kind != 'a' {
			return reasonFormat
		}
		container.items = append(container.items, value)
		return ""
	}
	if container.kind != 'o' {
		return reasonFormat
	}
	for _, k := range container.keys {
		if strings.EqualFold(k, add.Member) {
			return "entry_exists"
		}
	}
	container.keys = append(container.keys, add.Member)
	container.vals = append(container.vals, value)
	return ""
}

// encodeIndented encodes doc with two-space indentation and a final
// newline. Strings are re-encoded without HTML escaping and numbers keep
// their literal form, so existing members change in white space only.
func encodeIndented(doc *node) string {
	var compact, out bytes.Buffer
	encodeNode(&compact, doc)
	if err := json.Indent(&out, compact.Bytes(), "", "  "); err != nil {
		panic("advise: indenting a valid document failed: " + err.Error())
	}
	out.WriteByte('\n')
	return out.String()
}

func encodeNode(b *bytes.Buffer, n *node) {
	switch n.kind {
	case 'o':
		b.WriteByte('{')
		for i, key := range n.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(jsonText(key))
			b.WriteByte(':')
			encodeNode(b, n.vals[i])
		}
		b.WriteByte('}')
	case 'a':
		b.WriteByte('[')
		for i, item := range n.items {
			if i > 0 {
				b.WriteByte(',')
			}
			encodeNode(b, item)
		}
		b.WriteByte(']')
	case 's':
		b.WriteString(jsonText(n.str))
	case 'n':
		b.WriteString(n.num.String())
	case 'b':
		b.WriteString(fmt.Sprint(n.b))
	default:
		b.WriteString("null")
	}
}

// ValidTargetPath reports a project-relative, clean path that names a file
// outside every .git directory (F016-FR-021).
func ValidTargetPath(p string) bool {
	if !fs.ValidPath(p) || p == "." || strings.ContainsAny(p, "\\\x00") {
		return false
	}
	for _, component := range strings.Split(p, "/") {
		if strings.EqualFold(component, ".git") {
			return false
		}
	}
	return true
}

// ValidDigest reports the form sha256: followed by 64 lower-case
// hexadecimal digits.
func ValidDigest(s string) bool {
	hexPart, ok := strings.CutPrefix(s, "sha256:")
	if !ok || len(hexPart) != 64 {
		return false
	}
	for _, c := range hexPart {
		if !('0' <= c && c <= '9' || 'a' <= c && c <= 'f') {
			return false
		}
	}
	return true
}

// ParsePlan reads a plan file strictly: its bytes must be the canonical
// encoding of what they decode to, or the file is plan_modified; anything
// else malformed is plan_invalid, and an unsafe path is unsafe_target
// (research R-08, data-model validation at apply).
func ParsePlan(data []byte) (Plan, *Refusal) {
	invalid := func(reason string) (Plan, *Refusal) {
		return Plan{}, &Refusal{Outcome: "plan_invalid", Reason: reason}
	}
	if _, err := decodeStrict(data); err != nil {
		return invalid(err.Error())
	}
	var file planFile
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&file); err != nil {
		return invalid("invalid_plan")
	}
	if file.SchemaVersion != PlanSchema {
		return invalid("schema_version")
	}
	if !bytes.Equal(canonical(file), data) {
		return Plan{}, &Refusal{Outcome: "plan_modified", Reason: "not_canonical"}
	}
	plan := file.Plan
	if PlanDigest(plan) != file.PlanDigest {
		return Plan{}, &Refusal{Outcome: "plan_modified", Reason: "plan_digest"}
	}
	if plan.RulesVersion != RulesVersion {
		return invalid("rules_version")
	}
	// The project is a physical path: /work/x, or D:\work\x on Windows
	// (Feature 020); elsewhere filepath is path.
	slash := path.IsAbs(plan.Project) && path.Clean(plan.Project) == plan.Project
	native := filepath.IsAbs(plan.Project) && filepath.Clean(plan.Project) == plan.Project
	if !(slash || native) || !printable(plan.Project) {
		return invalid("project")
	}
	if len(plan.Selected) == 0 || !slices.IsSorted(plan.Selected) || len(slices.Compact(slices.Clone(plan.Selected))) != len(plan.Selected) || len(plan.Targets) == 0 {
		return invalid("selected")
	}
	served := map[string]bool{}
	for i, t := range plan.Targets {
		if !ValidTargetPath(t.Path) {
			return Plan{}, &Refusal{Outcome: "unsafe_target", Reason: "path", Subject: t.Path}
		}
		if i > 0 && plan.Targets[i-1].Path >= t.Path {
			return invalid("targets_order")
		}
		if t.IDs == nil || t.Executes == nil || t.EnvRefs == nil || t.Warnings == nil || len(t.IDs) == 0 || !slices.IsSorted(t.IDs) {
			return invalid("target")
		}
		for _, id := range t.IDs {
			if _, found := slices.BinarySearch(plan.Selected, id); !found {
				return invalid("target_ids")
			}
			served[id] = true
		}
		switch {
		case t.Operation == OperationCreate && t.Observed == ObservedAbsent:
		case t.Operation == OperationAdd && ValidDigest(t.Observed):
		default:
			return invalid("operation")
		}
		if t.ContentDigest != Digest([]byte(t.Content)) {
			return invalid("content_digest")
		}
	}
	if len(served) != len(plan.Selected) {
		return invalid("selected")
	}
	return plan, nil
}

// printable reports a line a terminal shows as it is: valid UTF-8 with no
// control, format or line-separator character other than a tab.
func printable(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, c := range s {
		if c != '\t' && (unicode.IsControl(c) || unicode.Is(unicode.Cf, c) || c == ' ' || c == ' ') {
			return false
		}
	}
	return true
}

func safeLine(s string, quote func(string) string) string {
	if printable(s) {
		return s
	}
	return quote(s)
}

var operationText = map[string]string{OperationCreate: "create", OperationAdd: "add"}

// RenderPlanText shows every target: its path, operation and full content,
// what runs and the variables to set, then the digest (F016-FR-020). Lines
// a terminal would not show as they are go through quote.
func RenderPlanText(plan Plan, quote func(string) string) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "Plan (%s): %s\n", plan.RulesVersion, strings.Join(plan.Selected, " "))
	fmt.Fprintf(&b, "Project: %s\n", safeLine(plan.Project, quote))
	for _, t := range plan.Targets {
		fmt.Fprintf(&b, "%s %s  (%s)\n", operationText[t.Operation], safeLine(t.Path, quote), strings.Join(t.IDs, " "))
		for _, line := range strings.Split(strings.TrimSuffix(t.Content, "\n"), "\n") {
			fmt.Fprintf(&b, "    | %s\n", safeLine(line, quote))
		}
		for _, e := range t.Executes {
			fmt.Fprintf(&b, "  runs: %s (runs with your permissions whenever the agent triggers it)\n", safeLine(e, quote))
		}
		for _, v := range t.EnvRefs {
			fmt.Fprintf(&b, "  variable: %s (set this variable yourself)\n", v)
		}
		for _, w := range t.Warnings {
			if w != "runs_with_your_permissions" {
				fmt.Fprintf(&b, "  note: %s\n", warningNotes[w])
			}
		}
	}
	fmt.Fprintf(&b, "Digest: %s\n", PlanDigest(plan))
	return b.Bytes()
}

// ApplyResult is the ai-dev.advise-apply/v1 document, for both plan and
// apply (contracts/advise.md). Lists are paths relative to the project.
type ApplyResult struct {
	SchemaVersion      string   `json:"schema_version"`
	Outcome            string   `json:"outcome"`
	PlanDigest         *string  `json:"plan_digest"`
	Output             *string  `json:"output"`
	Written            []string `json:"written"`
	Already            []string `json:"already"`
	DirectoriesCreated []string `json:"directories_created"`
	Interrupted        bool     `json:"interrupted"`
	Reason             *string  `json:"reason"`
	Subject            *string  `json:"subject"`
	Git                string   `json:"git"`
}

// The git member's values.
const (
	GitRepository    = "repository"
	GitNotRepository = "not_a_repository"
)

// NewApplyResult is a result with the given outcome and empty lists.
func NewApplyResult(outcome string) ApplyResult {
	return ApplyResult{SchemaVersion: ApplySchema, Outcome: outcome, Written: []string{}, Already: []string{}, DirectoriesCreated: []string{}, Git: GitNotRepository}
}

// Refused is the result of a refusal.
func Refused(r Refusal) ApplyResult {
	res := NewApplyResult(r.Outcome)
	if r.Reason != "" {
		res.Reason = strPtr(r.Reason)
	}
	if r.Subject != "" {
		res.Subject = strPtr(r.Subject)
	}
	return res
}

// EncodeApplyJSON encodes ai-dev.advise-apply/v1 canonically.
func EncodeApplyJSON(r ApplyResult) []byte {
	r.Written, r.Already, r.DirectoriesCreated = nonNil(r.Written), nonNil(r.Already), nonNil(r.DirectoriesCreated)
	return canonical(r)
}

func quoteAll(paths []string, quote func(string) string) string {
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = quote(p)
	}
	return strings.Join(out, " ")
}

// RenderApplyText renders a plan or apply result. Every path and subject
// goes through quote.
func RenderApplyText(r ApplyResult, quote func(string) string) []byte {
	var b bytes.Buffer
	list := func(label string, paths []string) {
		if len(paths) > 0 {
			fmt.Fprintf(&b, "  %s: %s\n", label, quoteAll(paths, quote))
		}
	}
	switch r.Outcome {
	case "plan_written":
		fmt.Fprintf(&b, "plan_written: %s\n", quote(*r.Output))
		fmt.Fprintf(&b, "Review it, then apply it with: ai-dev advise apply --plan %s --confirm-plan %s\n", quote(*r.Output), *r.PlanDigest)
	case "applied", "already_applied", "partially_applied":
		switch {
		case r.Interrupted:
			fmt.Fprintf(&b, "partially_applied: interrupted (%s); run the same apply again to complete it\n", *r.Reason)
		case r.Outcome == "already_applied":
			b.WriteString("already_applied: every file is already as planned; nothing was written\n")
		default:
			fmt.Fprintf(&b, "%s\n", r.Outcome)
		}
		list("written", r.Written)
		list("already as planned", r.Already)
		list("directories created", r.DirectoriesCreated)
		b.WriteString("  nothing was staged or committed\n")
	default:
		b.WriteString(r.Outcome)
		if r.Reason != nil {
			fmt.Fprintf(&b, ": %s", *r.Reason)
		}
		if r.Subject != nil {
			fmt.Fprintf(&b, " %s", quote(*r.Subject))
		}
		b.WriteString("\n")
		list("written before the refusal", r.Written)
	}
	if r.Git == GitNotRepository && (r.Outcome == "plan_written" || len(r.Written) > 0) {
		b.WriteString("note: this project is not a Git repository; these changes cannot be reviewed through Git\n")
	}
	return b.Bytes()
}
