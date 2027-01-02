package passone

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A selected test that the kept map does not know runs once more, alone, and
// the package then runs through the pass-one helper (#1903). So the mutant of
// an if with an empty body, which only the helper removes (#1294), does not
// survive.
func TestPackageWithATestNewToTheMapRunsThroughTheHelper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\tif a > b {\n\t}\n\treturn a + b\n}\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n}\n\nfunc TestNew(t *testing.T) {\n\tif Add(4, 3) != 7 {\n\t\tt.Fatal(\"new\")\n\t}\n}\n",
	})
	l := golang.Go{}
	heard := &domaineventtest.Memory{}
	c := runner.ConfigFrom([]string{"TODD_PASS_ONE=helper", "GOFLAGS="})
	c.Events = heard
	a := runwire.Maps(runwire.Kept, git.Adapter{}, l, c).Map(testrun.MapQ{Root: root})
	if a.Problem != "" {
		t.Fatal(a.Problem)
	}
	kept, ok := runwire.Kept.Latest(root)
	if !ok {
		t.Fatal("the port kept no map")
	}
	kept.Map.Units = slices.DeleteFunc(kept.Map.Units, func(u lang.Unit) bool { return u.Test == "TestNew" })
	if err := runwire.Kept.Save(root, kept); err != nil {
		t.Fatal(err)
	}

	survived, problem := mutation.SetBy(runwire.Broker, git.Adapter{}, l, mutation.BoundSelection(testruntest.MapOf(a.Map), l, c, root, nil, mutation.SelectionFacts{}), c, l.ParseSurvivors, root, "calc", nil, []string{"Add"})

	if problem != "" || len(survived) != 0 {
		t.Errorf("survived %v, problem %q; want none", survived, problem)
	}
	if runs := eventsOf[domainevent.PassOneRunPlanned](heard); len(runs) != 1 || runs[0].Path != "helper" || runs[0].PreambleWhy != "" {
		t.Errorf("pass 1 runs %+v; want one, through the helper", runs)
	}
	if maps := eventsOf[domainevent.CoverageMapRan](heard); len(maps) != 2 || maps[1].Units != 1 {
		t.Errorf("coverage runs %+v; want the first and one of TestNew alone", maps)
	}
}
