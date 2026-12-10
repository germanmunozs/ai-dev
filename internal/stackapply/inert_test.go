package stackapply

import (
	"testing"

	"github.com/germanmunozs/ai-dev/internal/stack"
	"github.com/germanmunozs/ai-dev/internal/system"
)

// F020-FR-008, analysis C1: a generator found as a batch file (npm.cmd,
// gradle.bat, mvn.cmd) runs only when every argument is inert to cmd.exe.
// Every step of every combination, with metadata at the edge of what the
// patterns accept and the most dependencies, has only inert arguments, so
// no valid plan is refused for its arguments on Windows.
func TestEveryCatalogArgumentIsInert(t *testing.T) {
	edge := map[string]string{
		"name": "a-9", "group": "a9.b.c", "artifact": "z-0", "package": "p_9.q", "module": "ex-1.com/a_b.c-d",
	}
	combinations := stack.Builtin().Combinations()
	if len(combinations) == 0 {
		t.Fatal("no combinations")
	}
	withMetadata, withDeps := 0, 0
	for _, ch := range combinations {
		for _, deps := range [][]string{nil, {"web", "actuator", "security"}} {
			if ch.Framework != "spring-boot" && deps != nil {
				continue
			}
			metadata := map[string]string{}
			for _, field := range stack.MetadataFields(ch) {
				metadata[field] = edge[field]
				if field == "package" && ch.Language != "java" && ch.Language != "kotlin" {
					metadata[field] = "p_9" // a Python package has no dots
				}
			}
			plan, refusal := stack.BuildPlan(stack.Request{Target: "/work/shop", Choice: ch, Metadata: metadata, Dependencies: deps})
			if refusal != nil {
				t.Fatalf("%+v: %+v", ch, *refusal)
			}
			withMetadata++
			if deps != nil {
				withDeps++
			}
			for _, step := range plan.Steps {
				if !system.InertArgs(append([]string{step.Program}, step.Argv...)) {
					t.Errorf("%+v: %s %q has an argument cmd.exe would read", ch, step.Program, step.Argv)
				}
			}
		}
	}
	if withMetadata == 0 || withDeps == 0 {
		t.Errorf("%d plans with the edge metadata, %d with dependencies", withMetadata, withDeps)
	}
}
