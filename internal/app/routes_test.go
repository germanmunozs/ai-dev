package app

import (
	"strings"
	"testing"
)

// The catalog (help and completion) and the routes must name the same
// commands: every route is a catalog command, every catalog command is
// routed by its own path or by an ancestor that routes its subcommands,
// and every catalog group without a command of its own has a usage line.
func TestRoutesMatchCatalog(t *testing.T) {
	specs := map[string]commandSpec{}
	for _, spec := range catalog {
		key := strings.Join(spec.path, " ")
		specs[key] = spec
		if len(spec.path) > maxRouteDepth {
			t.Errorf("catalog path %q is deeper than maxRouteDepth %d", key, maxRouteDepth)
		}
	}
	for key := range routes {
		if spec, ok := specs[key]; !ok || spec.usage == "" {
			t.Errorf("route %q is not a catalog command", key)
		}
	}
	for alias, name := range routeAliases {
		if _, ok := routes[name]; !ok {
			t.Errorf("alias %q names %q, which has no route", alias, name)
		}
	}
	for key, spec := range specs {
		if spec.usage == "" {
			if _, ok := groupUsages[key]; !ok {
				t.Errorf("catalog group %q has no group usage", key)
			}
			continue
		}
		if _, _, ok := findRoute(spec.path); !ok {
			t.Errorf("catalog command %q has no route", key)
		}
	}
	for key := range groupUsages {
		if spec, ok := specs[key]; !ok || spec.usage != "" {
			t.Errorf("group usage %q is not a catalog group", key)
		}
	}
}
