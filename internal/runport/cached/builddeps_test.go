package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// For a package the map cannot answer for, an importer's tests run whole
// when its test build links it, but the units that ran the importer's code
// (#194) run only when its own build links it: a package that links it only
// through its tests does not (#716).
func TestAffectedByBuildDeps(t *testing.T) {
	// calc/app's and calc/web's tests link calc; calc's TestRunsApp ran
	// app's code, its TestRunsWeb web's.
	old := keptOfCalc()
	old.Map.Packages["calc/app"] = "app"
	old.Map.Packages["calc/web"] = "web"
	old.Map.Units = append(old.Map.Units,
		lang.Unit{Package: "calc", Test: "TestRunsApp", Ran: []lang.Block{{File: "app/main.go", From: 5, To: 5}}},
		lang.Unit{Package: "calc", Test: "TestRunsWeb", Ran: []lang.Block{{File: "web/main.go", From: 5, To: 5}}})
	old.Deps = map[string][]string{"calc": nil, "calc/app": {"calc", "calc/sub"}, "calc/sub": nil, "calc/web": {"calc"}}
	now := keptOfCalc().Tree
	now.Files["calc.go"] = "h2"
	now.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Funcs: now.Shapes["calc.go"].Funcs} // calc is fallback
	for _, c := range []struct {
		name  string
		build map[string][]string
		want  []string
	}{
		{"only app's tests link calc", map[string][]string{"calc": nil, "calc/app": {"calc/sub"}, "calc/sub": nil, "calc/web": {"calc"}},
			[]string{"calc:TestAdd", "calc:TestSub", "calc/app:", "calc/web:", "calc:TestRunsWeb"}},
		{"app's build links calc", old.Deps,
			[]string{"calc:TestAdd", "calc:TestSub", "calc/app:", "calc:TestRunsApp", "calc/web:", "calc:TestRunsWeb"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			units := staleness.AffectedThrough(old, now, "", nil, func() (map[string][]string, map[string][]string) {
				return old.Deps, c.build
			})

			got := []string{}
			for _, u := range units {
				got = append(got, u.Package+":"+u.Test)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
