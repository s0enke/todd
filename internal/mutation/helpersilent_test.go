package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// silentHelper is a mutation run that reports on stdout, exits 0 and prints
// nothing. It is no streamMutation.
type silentHelper struct{ lang.Language }

func (silentHelper) Mutation(string, []string) ([]string, string) { return []string{"true"}, "" }

// A helper that ran and sent no report is a problem, and not a package without
// mutants: only a run that the answers spare has none (#2135).
func TestSetByAHelperThatSendsNoReportIsAProblem(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
	l := preparingPassOne{base, silentHelper{}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	set, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if want := "todd could not read the mutation report (every mutant errored)"; problem != want {
		t.Errorf("set %v, problem %q; want problem %q", set, problem, want)
	}
}
