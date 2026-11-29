package app

import (
	"context"
	"reflect"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/germanmunozs/ai-dev/internal/advise"
	"github.com/germanmunozs/ai-dev/internal/cockpit"
)

// 016 A1, R-13: the Advisor area is the text of ai-dev advise, from the
// same evaluation, and loading it starts only the remote read.
func TestCockpitAdvisorEqualsTheCommand(t *testing.T) {
	root := fstest.MapFS{
		"go.mod":                          &fstest.MapFile{Data: []byte("module x\n")},
		".specify/memory/constitution.md": &fstest.MapFile{Data: []byte("cross-agent review\n\x1b[31m")},
	}
	executor := &adviseExecutor{output: "remote.origin.url https://github.com/x/y.git\n"}
	view, err := cockpitSource{executor: executor, root: root}.LoadAdvisor(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if want := [][]string{{"git", "config", "--get-regexp", `^remote\..*\.url$`}}; !slices.EqualFunc(executor.runs, want, slices.Equal[[]string]) {
		t.Fatalf("loading started %v", executor.runs)
	}
	_, stdout, _ := runAdvise(t, root, &adviseExecutor{output: executor.output})
	if !reflect.DeepEqual(texts(view.Lines), texts(cockpit.SanitizeLines(stdout))) {
		t.Fatalf("lines %q, want %q", texts(view.Lines), stdout)
	}
	r := advise.Evaluate(root, adviseTargets(root, nil), advise.ParseRemotes(executor.output), advise.Filters{})
	counts := map[string]int{}
	for _, rec := range r.Recommendations {
		if rec.Status == advise.Missing {
			counts[rec.Priority]++
		}
	}
	if view.High != counts["high"] || view.Medium != counts["medium"] || view.Low != counts["low"] || view.High == 0 {
		t.Fatalf("counts %+v, want %v", view, counts)
	}
	var catalog []string
	for _, id := range advise.MatrixAgents() {
		catalog = append(catalog, id)
	}
	if !slices.Equal(view.Agents, catalog) {
		t.Fatalf("agents %v", view.Agents)
	}
}
