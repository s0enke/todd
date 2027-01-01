package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// logPassOneStats emits one MutantBuiltAlone event per mutant the helper sent
// to a build of its own (#1165), naming it by file, line, mutator and id with
// its fallback kind, so the metrics say which kinds the own builds cost.
func TestLogPassOneStatsOwnBuilds(t *testing.T) {
	po := statsReporting{stats: lang.PassOneStats{OwnBuilds: 2, OwnBuildMutants: []lang.PassOneOwnBuild{
		{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", ID: "a", Kind: "constant context"},
		{File: "calc/sign.go", Line: 7, Mutator: "conditionals/negation", ID: "b", Kind: "no overlay replace"},
	}}}
	var heard domaineventtest.Memory
	var c runner.Config
	c.Events = &heard

	logPassOneStats(po, nil, c, "calc", 1)

	got := eventsOf[domainevent.MutantBuiltAlone](&heard)
	want := []domainevent.MutantBuiltAlone{
		{Package: "calc", File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", ID: "a", Kind: "constant context"},
		{Package: "calc", File: "calc/sign.go", Line: 7, Mutator: "conditionals/negation", ID: "b", Kind: "no overlay replace"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("MutantBuiltAlone events = %+v; want one per own-build mutant: %+v", got, want)
	}
}
