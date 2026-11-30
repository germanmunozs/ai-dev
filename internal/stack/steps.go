package stack

import "strings"

// fillStep fills a step template from validated choices only (F017-FR-005).
// An argument naming {deps} is left out when there are no dependencies, and
// {dir} is the project directory the step creates in staging.
func fillStep(tmpl StepTemplate, c Choices) Step {
	fill := filler(c)
	argv := []string{}
	for _, arg := range tmpl.Argv {
		if strings.Contains(arg, "{deps}") && len(c.Dependencies) == 0 {
			continue
		}
		if arg == "{dir}" {
			arg = "project"
		}
		argv = append(argv, fill(arg))
	}
	return Step{
		Kind:           tmpl.Kind,
		Program:        tmpl.Program,
		Argv:           argv,
		Env:            append([]string{}, tmpl.Env...),
		Workdir:        tmpl.Workdir,
		Network:        tmpl.Network,
		ThirdPartyCode: tmpl.ThirdPartyCode,
		AutoAccept:     tmpl.AutoAccept,
	}
}
