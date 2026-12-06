package contract

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// The embedded pass-one helper is a drop-in for the mutation tool's own run
// (#1090): over a package with a killed mutant (Add, which TestAdd pins), a
// surviving one (Sign, which no test runs) and ones that do not compile (a
// removed return), TODD_PASS_ONE=helper leaves the same killed set and the same
// survivor set as the wrapper. A non-compiling mutant is skipped by both, in
// neither set, so the listing holds more mutants than the two sets together.
func TestPassOneMatchesTheWrapper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sign(n int) int {\n\tif n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"add\")\n\t}\n}\n",
	})
	l := golang.Go{}
	set := func(env []string, parse func([]byte) ([]lang.Mutant, error)) map[lang.Mutant]bool {
		t.Helper()
		out, problem := mutation.Set(l, l, runner.ConfigFrom(env), parse, root, "calc", nil, nil)
		if problem != "" {
			t.Fatal(problem)
		}
		return out
	}
	off, on := []string{"GOFLAGS="}, []string{"TODD_PASS_ONE=helper", "GOFLAGS="}

	killedOff, killedOn := set(off, l.ParseMutation), set(on, l.ParseMutation)
	survOff, survOn := set(off, l.ParseSurvivors), set(on, l.ParseSurvivors)

	if !maps.Equal(killedOff, killedOn) {
		t.Errorf("killed: helper %v, wrapper %v", mutantIDs(killedOn), mutantIDs(killedOff))
	}
	if !maps.Equal(survOff, survOn) {
		t.Errorf("survivors: helper %v, wrapper %v", mutantIDs(survOn), mutantIDs(survOff))
	}
	if len(killedOn) == 0 || len(survOn) == 0 {
		t.Fatalf("want both a killed and a surviving mutant; killed %d, survived %d", len(killedOn), len(survOn))
	}
	listing, problem := mutation.List(l, runner.ConfigFrom(off), root, nil, "calc", nil)
	if problem != "" {
		t.Fatal(problem)
	}
	if len(listing) <= len(killedOn)+len(survOn) {
		t.Errorf("listing %d <= killed %d + survived %d; want a non-compiling mutant skipped by both", len(listing), len(killedOn), len(survOn))
	}
}

func mutantIDs(set map[lang.Mutant]bool) []string {
	ids := make([]string, 0, len(set))
	for m := range set {
		ids = append(ids, m.ID)
	}
	slices.Sort(ids)
	return ids
}
