package stack

import (
	"testing/fstest"

	"github.com/germanmunozs/ai-dev/internal/advise"
)

// manifest is the file the stack's generator creates that 016 reads as the
// language signal (research R-07).
func manifest(ch Choices) string {
	switch ch.Build {
	case "go":
		return "go.mod"
	case "uv":
		return "pyproject.toml"
	case "npm":
		return "package.json"
	case "maven":
		return "pom.xml"
	}
	return "build.gradle.kts"
}

// syntheticTree is the project as 016 would see it at planning time: the
// stack's manifest, empty, and the files of the other chosen components.
// Nothing else is assumed (F017-FR-012).
func syntheticTree(ch Choices, files []HarnessFile) fstest.MapFS {
	tree := fstest.MapFS{manifest(ch): {Data: []byte{}}}
	for _, f := range files {
		tree[f.Path] = &fstest.MapFile{Data: []byte(f.Content)}
	}
	return tree
}

// agentHarness evaluates 016's rules on the synthetic tree for the chosen
// agents and plans every selectable missing recommendation with 016's
// templates (F017-FR-012, owner decision 6). The project does not exist
// yet, so every target is a create.
func agentHarness(ch Choices, files []HarnessFile) ([]HarnessFile, *Refusal) {
	tree := syntheticTree(ch, files)
	targets := advise.Targets{Source: advise.SourceAgentOption, Agents: ch.Agents, Reasons: []advise.TargetReason{}}
	report := advise.Evaluate(tree, targets, nil, advise.Filters{})
	var selected []string
	for _, rec := range report.Recommendations {
		if rec.Selectable && rec.Status == advise.Missing {
			selected = append(selected, rec.ID)
		}
	}
	if len(selected) == 0 {
		return nil, nil
	}
	plan, refusal := advise.BuildPlan(report, selected, tree)
	if refusal != nil {
		return nil, refuse(OutcomeIncompatible, "agent_harness", refusal.Reason)
	}
	var out []HarnessFile
	for _, t := range plan.Targets {
		if t.Operation != advise.OperationCreate {
			return nil, refuse(OutcomeIncompatible, "harness_path_conflict", t.Path)
		}
		out = append(out, newHarnessFile(t.Path, "agent-harness", t.Content))
	}
	return out, nil
}
