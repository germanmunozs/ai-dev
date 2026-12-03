package stack

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// F017-FR-015 and research R-09: plans are deterministic, canonical and
// digested over the canonical bytes of "plan".
func TestPlanDeterministicAndCanonical(t *testing.T) {
	for _, ch := range Builtin().Combinations() {
		a, _ := BuildPlan(request(ch))
		b, _ := BuildPlan(request(ch))
		fa, fb := EncodePlanFile(a), EncodePlanFile(b)
		if !bytes.Equal(fa, fb) {
			t.Fatalf("%+v: plans differ", ch)
		}
		if !bytes.HasSuffix(fa, []byte("}\n")) || bytes.Count(fa, []byte("\n")) != 1 {
			t.Fatalf("%+v: not one line", ch)
		}
		var raw struct {
			SchemaVersion string          `json:"schema_version"`
			PlanDigest    string          `json:"plan_digest"`
			Plan          json.RawMessage `json:"plan"`
		}
		if err := json.Unmarshal(fa, &raw); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(raw.Plan)
		if raw.SchemaVersion != "ai-dev.new-plan/v1" || raw.PlanDigest != "sha256:"+hex.EncodeToString(sum[:]) || PlanDigest(a) != raw.PlanDigest {
			t.Fatalf("%+v: schema %s digest %s", ch, raw.SchemaVersion, raw.PlanDigest)
		}
	}
}

// The member order of contracts/new.md.
func TestPlanMemberOrder(t *testing.T) {
	r := request(Choice{"typescript", "24", "react", "9.4.0", "npm"})
	r.Components = []string{"tests-lint-format", "agent-harness"}
	plan, refusal := BuildPlan(r)
	if refusal != nil {
		t.Fatal(*refusal)
	}
	got := string(EncodePlanFile(plan))
	order := []string{
		`{"schema_version":"ai-dev.new-plan/v1","plan_digest":"sha256:`, `","plan":{"catalog_version":"stack-catalog/1",`,
		`"choices":{"target":"/work/shop","language":"typescript","language_version":"24","framework":"react",`,
		`"framework_version":"9.4.0","build":"npm","name":"shop","group":"","artifact":"","package":"","module":"",`,
		`"dependencies":[],"components":["agent-harness","tests-lint-format"],"agents":["claude-code","codex-cli"],"created_on":""},`,
		`"project_dir":"shop","steps":[{"kind":"generate","program":"npm","argv":["exec","--yes",`,
		`"env":["NO_COLOR=1","npm_config_audit=false","npm_config_fund=false","npm_config_update_notifier=false"],"workdir":"staging",`,
		`"network":true,"third_party_code":true,"auto_accept":"npm exec --yes: download create-vite@9.4.0"},{"kind":"edit_manifest",`,
		`"harness":[`,
		`"warnings":["auto_accept","network","runs_with_your_permissions","third_party_code"]}}` + "\n",
	}
	at := 0
	for _, part := range order {
		i := strings.Index(got[at:], part)
		if i < 0 {
			t.Fatalf("missing, or out of order, %q in\n%s", part, got)
		}
		at += i + len(part)
	}
}

// The closed, sorted warnings; generator_unpinned follows the catalog's
// generator_pinned (second analysis, A2).
func TestPlanWarnings(t *testing.T) {
	allowed := []string{"auto_accept", "generator_unpinned", "network", "runs_with_your_permissions", "third_party_code"}
	for _, ch := range Builtin().Combinations() {
		plan, _ := BuildPlan(request(ch))
		w := plan.Warnings
		if !slices.IsSorted(w) || !slices.Contains(w, "runs_with_your_permissions") {
			t.Errorf("%+v warnings %v", ch, w)
		}
		for _, code := range w {
			if !slices.Contains(allowed, code) {
				t.Errorf("%+v warning %s", ch, code)
			}
		}
		vite := ch.Build == "npm"
		maven := ch.Build == "maven" && ch.Framework == "none"
		if slices.Contains(w, "auto_accept") != vite {
			t.Errorf("%+v auto_accept %v", ch, w)
		}
		if slices.Contains(w, "generator_unpinned") == (vite || maven) {
			t.Errorf("%+v generator_unpinned %v", ch, w)
		}
		network := ch.Language != "go" && !(ch.Language == "python" && ch.Framework == "none")
		if slices.Contains(w, "network") != network {
			t.Errorf("%+v network %v", ch, w)
		}
	}
}

// T052 (F1): `uv add` needs the language version, since every uv step runs
// with UV_PYTHON_DOWNLOADS=never; `uv init` does not. Decided from the
// plan's steps alone, so nothing is stored in the plan.
func TestNeedsLanguageVersionAtApply(t *testing.T) {
	cases := []struct {
		ch         Choice
		components []string
		want       bool
	}{
		{pythonNone, nil, false},
		{pythonNone, []string{"ci-commands", "agent-harness"}, false},
		{pythonNone, []string{"tests-lint-format"}, true},
		{djangoUV, nil, true},
		{djangoUV, Components, true},
		{goNone, Components, false},
		{tsVanilla, Components, false},
		{javaGradle, Components, false},
		{javaMaven, Components, false},
	}
	for _, c := range cases {
		r := request(c.ch)
		r.Components = c.components
		if slices.Contains(c.components, "speckit-constitution") {
			r.CreatedOn = createdOn
		}
		plan, refusal := BuildPlan(r)
		if refusal != nil {
			t.Fatal(*refusal)
		}
		if got := NeedsLanguageVersionAtApply(plan); got != c.want {
			t.Errorf("%+v %v: %v", c.ch, c.components, got)
		}
	}
}

// Components and agents: "sorted, unique" and "catalog order, unique",
// defaults, and refusals.
func TestPlanComponentsAndAgents(t *testing.T) {
	base := request(Choice{"go", "1.27", "none", "", "go"})
	cases := []struct {
		components, agents []string
		wantComponents     []string
		wantAgents         []string
		refuse             string
	}{
		{nil, nil, []string{}, []string{}, ""},
		{[]string{"tests-lint-format", "ci-commands", "tests-lint-format"}, nil, []string{"ci-commands", "tests-lint-format"}, []string{}, ""},
		{[]string{"agent-harness"}, nil, []string{"agent-harness"}, []string{"claude-code", "codex-cli"}, ""},
		{[]string{"speckit-constitution"}, []string{"qwen-code", "claude-code", "qwen-code"}, []string{"speckit-constitution"}, []string{"claude-code", "qwen-code"}, ""},
		{[]string{"docs"}, nil, nil, nil, "usage:unknown_component"},
		{[]string{"agent-harness"}, []string{"cursor"}, nil, nil, "usage:unknown_agent"},
		{[]string{"ci-commands"}, []string{"claude-code"}, nil, nil, "usage:unused_agent"},
	}
	for _, c := range cases {
		r := base
		r.Components, r.Agents = c.components, c.agents
		if slices.Contains(c.components, "speckit-constitution") {
			r.CreatedOn = createdOn
		}
		plan, refusal := BuildPlan(r)
		if refusalOf(refusal) != c.refuse {
			t.Errorf("%v %v: %q", c.components, c.agents, refusalOf(refusal))
			continue
		}
		if refusal == nil && (!slices.Equal(plan.Choices.Components, c.wantComponents) || !slices.Equal(plan.Choices.Agents, c.wantAgents)) {
			t.Errorf("%v %v: %v %v", c.components, c.agents, plan.Choices.Components, plan.Choices.Agents)
		}
	}
	for _, bad := range []string{"", "relative/shop", "/work/../shop", "/work/shop/", "/work/sh\nop"} {
		r := base
		r.Target = bad
		if _, refusal := BuildPlan(r); refusalOf(refusal) != "usage:invalid_target" {
			t.Errorf("target %q: %q", bad, refusalOf(refusal))
		}
	}
}

func TestPlanRefusesIncompatible(t *testing.T) {
	_, refusal := BuildPlan(request(Choice{"kotlin", "25", "none", "", "maven"}))
	if refusalOf(refusal) != "incompatible:kotlin-gradle-only" {
		t.Errorf("%q", refusalOf(refusal))
	}
}

// ParsePlan: any byte changed is plan_modified; another schema, catalog or
// an unsafe target is plan_invalid.
func TestParsePlan(t *testing.T) {
	plan, _ := BuildPlan(request(Choice{"java", "25", "spring-boot", "4.2.0", "maven"}))
	file := EncodePlanFile(plan)
	got, refusal := ParsePlan(file)
	if refusal != nil || !bytes.Equal(EncodePlanFile(got), file) {
		t.Fatalf("round trip: %+v", refusal)
	}
	modified := map[string][]byte{
		"trailing space":    append(bytes.TrimSuffix(slices.Clone(file), []byte("\n")), []byte(" \n")...),
		"no final newline":  bytes.TrimSuffix(slices.Clone(file), []byte("\n")),
		"indented":          bytes.Replace(file, []byte(`{"catalog_version"`), []byte(`{ "catalog_version"`), 1),
		"changed argument":  bytes.Replace(file, []byte(`--group-id=com.example`), []byte(`--group-id=com.evil`), 1),
		"duplicate member":  bytes.Replace(file, []byte(`"name":"shop"`), []byte(`"name":"shop","name":"shop"`), 1),
		"escaped character": bytes.Replace(file, []byte(`"name":"shop"`), []byte(`"name":"sh\u006fp"`), 1),
		"lone surrogate":    bytes.Replace(file, []byte(`"name":"shop"`), []byte(`"name":"\ud800"`), 1),
	}
	for name, data := range modified {
		if _, refusal := ParsePlan(data); refusal == nil || refusal.Outcome != "plan_modified" {
			t.Errorf("%s: %+v", name, refusal)
		}
	}
	reencode := func(edit func(*planFile)) []byte {
		var f planFile
		if err := json.Unmarshal(file, &f); err != nil {
			t.Fatal(err)
		}
		edit(&f)
		f.PlanDigest = PlanDigest(f.Plan)
		return canonical(f)
	}
	invalid := map[string][]byte{
		"schema":          reencode(func(f *planFile) { f.SchemaVersion = "ai-dev.new-plan/v2" }),
		"catalog":         reencode(func(f *planFile) { f.Plan.CatalogVersion = "stack-catalog/0" }),
		"relative target": reencode(func(f *planFile) { f.Plan.Choices.Target = "shop" }),
		"unclean target":  reencode(func(f *planFile) { f.Plan.Choices.Target = "/work/../shop" }),
		"unknown member":  bytes.Replace(file, []byte(`"plan":{`), []byte(`"extra":1,"plan":{`), 1),
		"not json":        []byte("plan\n"),
	}
	for name, data := range invalid {
		if _, refusal := ParsePlan(data); refusal == nil || refusal.Outcome != "plan_invalid" {
			t.Errorf("%s: %+v", name, refusal)
		}
	}
	badDigest := reencode(func(*planFile) {})
	badDigest = bytes.Replace(badDigest, []byte(`"plan_digest":"sha256:`), []byte(`"plan_digest":"sha256:X`), 1)
	if _, refusal := ParsePlan(badDigest); refusal == nil {
		t.Error("bad digest accepted")
	}
}

// Owner decision 9: a plan reproduces only when the catalog would plan
// exactly it again, even with a recomputed digest.
func TestReproduces(t *testing.T) {
	for _, ch := range Builtin().Combinations() {
		plan, _ := BuildPlan(request(ch))
		if !Reproduces(plan) {
			t.Fatalf("%+v does not reproduce", ch)
		}
	}
	plan, _ := BuildPlan(request(Choice{"go", "1.27", "none", "", "go"}))
	edits := map[string]func(*Plan){
		"argument":    func(p *Plan) { p.Steps[0].Argv[2] = "evil.com/x" },
		"program":     func(p *Plan) { p.Steps[1].Program = "sh" },
		"env":         func(p *Plan) { p.Steps[0].Env = append(p.Steps[0].Env, "GOFLAGS=-x") },
		"extra step":  func(p *Plan) { p.Steps = append(p.Steps, p.Steps[0]) },
		"warning":     func(p *Plan) { p.Warnings = []string{"runs_with_your_permissions"} },
		"workdir":     func(p *Plan) { p.Steps[0].Workdir = "staging" },
		"project dir": func(p *Plan) { p.ProjectDir = "../escape" },
		"harness": func(p *Plan) {
			p.Harness = append(p.Harness, HarnessFile{Path: "x", Component: "ci-commands", Content: "x", ContentDigest: digest("x")})
		},
		"bad choice": func(p *Plan) { p.Choices.Language = "rust" },
	}
	for name, edit := range edits {
		p, _ := ParsePlan(EncodePlanFile(plan))
		edit(&p)
		if _, refusal := ParsePlan(EncodePlanFile(p)); refusal != nil {
			t.Fatalf("%s: re-encoded plan refused: %+v", name, refusal)
		}
		if Reproduces(p) {
			t.Errorf("%s: reproduces", name)
		}
	}
}
