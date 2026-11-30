package stack

import (
	"regexp"
	"strings"
)

// Metadata are the project metadata a generator receives (research R-04).
type Metadata struct {
	Name     string
	Group    string
	Artifact string
	Package  string
	Module   string
}

// The patterns of research R-04. None admits a leading "-", a space, a
// quote, "=", "\", "$", a control character or a non-ASCII letter, so no
// value can be read as an option or interpreted by a shell (F017-FR-005).
var patterns = map[string]*regexp.Regexp{
	"name":           regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`),
	"group":          regexp.MustCompile(`^[a-z][a-z0-9]*(\.[a-z][a-z0-9]*){1,7}$`),
	"artifact":       regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`),
	"package":        regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*){0,7}$`),
	"python_package": regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`),
	"module":         regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*(/[a-z0-9][a-z0-9._-]*){0,7}$`),
}

const maxModuleBytes = 200

func validField(pattern, value string) bool {
	if strings.Contains(value, "..") {
		return false
	}
	if pattern == "module" && len(value) > maxModuleBytes {
		return false
	}
	return patterns[pattern].MatchString(value)
}

// MetadataFields returns the fields a stack uses, in a fixed order.
func MetadataFields(ch Choice) []string {
	switch {
	case ch.Language == "java" || ch.Language == "kotlin":
		return []string{"name", "group", "artifact", "package"}
	case ch.Language == "go":
		return []string{"name", "module"}
	case ch.Framework == "django":
		return []string{"name", "package"}
	}
	return []string{"name"}
}

// ResolveMetadata validates the given fields and fills the defaults of
// research R-04; targetBase is the target directory's base name. A field
// the stack does not use is refused.
func ResolveMetadata(ch Choice, targetBase string, given map[string]string) (Metadata, *Refusal) {
	fields := MetadataFields(ch)
	for field := range given {
		used := false
		for _, f := range fields {
			used = used || f == field
		}
		if !used {
			return Metadata{}, refuse(OutcomeUsage, "unused_metadata", field)
		}
	}
	jvm := ch.Language == "java" || ch.Language == "kotlin"
	packagePattern := "package"
	if !jvm {
		packagePattern = "python_package"
	}
	value := func(field, pattern, fallback string) (string, *Refusal) {
		v, ok := given[field]
		if !ok {
			v = fallback
		}
		if !validField(pattern, v) {
			return "", refuse(OutcomeUsage, "invalid_metadata", field)
		}
		return v, nil
	}

	var m Metadata
	name, ok := given["name"]
	if !ok {
		if !validField("name", targetBase) {
			return Metadata{}, refuse(OutcomeUsage, "name_required", "name")
		}
		name = targetBase
	}
	var refusal *Refusal
	if m.Name, refusal = value("name", "name", name); refusal != nil {
		return Metadata{}, refusal
	}
	for _, field := range fields[1:] {
		switch field {
		case "group":
			m.Group, refusal = value("group", "group", "com.example")
		case "artifact":
			m.Artifact, refusal = value("artifact", "artifact", m.Name)
		case "package":
			fallback := strings.ReplaceAll(m.Name, "-", "_")
			if jvm {
				fallback = m.Group + "." + strings.ReplaceAll(m.Artifact, "-", "")
			}
			m.Package, refusal = value("package", packagePattern, fallback)
		case "module":
			m.Module, refusal = value("module", "module", m.Name)
		}
		if refusal != nil {
			return Metadata{}, refusal
		}
	}
	return m, nil
}
