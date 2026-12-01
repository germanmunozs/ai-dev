package stack

import (
	"slices"
	"strconv"
	"strings"
)

// Choice is a stack choice: one value per catalog step (F017-FR-017).
type Choice struct {
	Language         string
	LanguageVersion  string
	Framework        string
	FrameworkVersion string
	Build            string
}

// Requirement is what a rule asks of a choice it applies to.
type Requirement struct {
	LanguageVersionMin string
	BuildTools         []string
	// FrameworkBuildTools asks for one of the framework's build tools.
	FrameworkBuildTools bool
}

// Rule is a compatibility rule; a choice that breaks it is refused with its
// identifier (F017-FR-003, research R-02).
type Rule struct {
	ID       string
	When     Choice
	Requires Requirement
}

func rules() []Rule {
	return []Rule{
		{ID: "spring-boot-java", When: Choice{Framework: "spring-boot"}, Requires: Requirement{LanguageVersionMin: "17"}},
		{ID: "kotlin-gradle-only", When: Choice{Language: "kotlin"}, Requires: Requirement{BuildTools: []string{"gradle"}}},
		{ID: "django-python", When: Choice{Framework: "django"}, Requires: Requirement{LanguageVersionMin: "3.12"}},
		// framework-build comes before vite-node: it already refuses npm for
		// any language but TypeScript and JavaScript.
		{ID: "framework-build", Requires: Requirement{FrameworkBuildTools: true}},
		{ID: "vite-node", When: Choice{Build: "npm"}, Requires: Requirement{LanguageVersionMin: "22"}},
	}
}

// BuildTools are every build tool of the catalog, in catalog order.
var BuildTools = []string{"gradle", "maven", "go", "uv", "npm"}

// Rule returns the rule with that identifier.
func (c Catalog) Rule(id string) (Rule, bool) {
	for _, r := range c.Rules {
		if r.ID == id {
			return r, true
		}
	}
	return Rule{}, false
}

func (r Rule) applies(ch Choice) bool {
	w := r.When
	return (w.Language == "" || w.Language == ch.Language) &&
		(w.LanguageVersion == "" || w.LanguageVersion == ch.LanguageVersion) &&
		(w.Framework == "" || w.Framework == ch.Framework) &&
		(w.FrameworkVersion == "" || w.FrameworkVersion == ch.FrameworkVersion) &&
		(w.Build == "" || w.Build == ch.Build)
}

// Allows reports whether ch satisfies the rule, or the rule does not apply.
func (r Rule) Allows(c Catalog, ch Choice) bool {
	if !r.applies(ch) {
		return true
	}
	req := r.Requires
	if req.LanguageVersionMin != "" && compareVersions(ch.LanguageVersion, req.LanguageVersionMin) < 0 {
		return false
	}
	if req.BuildTools != nil && !slices.Contains(req.BuildTools, ch.Build) {
		return false
	}
	if req.FrameworkBuildTools {
		lang, _ := c.Language(ch.Language)
		fw, _ := lang.Framework(ch.Framework)
		if !slices.Contains(fw.BuildTools, ch.Build) {
			return false
		}
	}
	return true
}

// Check refuses an unknown value as a usage error, then a combination that
// breaks a rule as incompatible, with the rule's identifier.
func (c Catalog) Check(ch Choice) *Refusal {
	lang, ok := c.Language(ch.Language)
	if !ok {
		return refuse(OutcomeUsage, "unknown_language", ch.Language)
	}
	if !slices.Contains(lang.Versions, ch.LanguageVersion) {
		return refuse(OutcomeUsage, "unknown_language_version", ch.LanguageVersion)
	}
	fw, ok := lang.Framework(ch.Framework)
	if !ok {
		return refuse(OutcomeUsage, "unknown_framework", ch.Framework)
	}
	switch {
	case len(fw.Versions) > 0 && ch.FrameworkVersion == "":
		return refuse(OutcomeUsage, "framework_version_required", ch.Framework)
	case ch.FrameworkVersion != "" && !slices.Contains(fw.Versions, ch.FrameworkVersion):
		return refuse(OutcomeUsage, "unknown_framework_version", ch.FrameworkVersion)
	}
	if !slices.Contains(BuildTools, ch.Build) {
		return refuse(OutcomeUsage, "unknown_build_tool", ch.Build)
	}
	for _, r := range c.Rules {
		if !r.Allows(c, ch) {
			return refuse(OutcomeIncompatible, r.ID, r.ID)
		}
	}
	return nil
}

// Field is one step of the choice, in the order the assistant asks.
type Field int

const (
	FieldLanguage Field = iota
	FieldLanguageVersion
	FieldFramework
	FieldFrameworkVersion
	FieldBuild
)

func (f Field) String() string {
	return [...]string{"language", "language_version", "framework", "framework_version", "build"}[f]
}

func (ch Choice) value(f Field) string {
	return [...]string{ch.Language, ch.LanguageVersion, ch.Framework, ch.FrameworkVersion, ch.Build}[f]
}

// Combinations returns every complete choice the catalog accepts, in
// catalog order.
func (c Catalog) Combinations() []Choice {
	var all []Choice
	for _, lang := range c.Languages {
		for _, version := range lang.Versions {
			for _, fw := range lang.Frameworks {
				fwVersions := fw.Versions
				if len(fwVersions) == 0 {
					fwVersions = []string{""}
				}
				for _, fwVersion := range fwVersions {
					for _, build := range BuildTools {
						ch := Choice{lang.ID, version, fw.ID, fwVersion, build}
						if c.Check(ch) == nil {
							all = append(all, ch)
						}
					}
				}
			}
		}
	}
	return all
}

// Compatible returns the values of field offered after partial's earlier
// fields: those of some complete, accepted choice that agrees with them
// (F017-FR-003, US1 scenario 1). An empty result for the framework version
// means the framework has none.
func (c Catalog) Compatible(partial Choice, field Field) []string {
	var values []string
	for _, ch := range c.Combinations() {
		agrees := true
		for f := FieldLanguage; f < field; f++ {
			if ch.value(f) != partial.value(f) {
				agrees = false
				break
			}
		}
		if v := ch.value(field); agrees && v != "" && !slices.Contains(values, v) {
			values = append(values, v)
		}
	}
	return values
}

// compareVersions compares dotted numeric versions; a missing component
// counts as zero.
func compareVersions(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(as), len(bs)); i++ {
		var x, y int
		if i < len(as) {
			x, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			y, _ = strconv.Atoi(bs[i])
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}
