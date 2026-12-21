package mutation

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// aloneRun keeps a planned mutant's own tests and limits (#1427), and
// plans a listed one against the run's tests: only the mutants given.
func TestAloneRunKeepsEachMutantsPlan(t *testing.T) {
	planned := lang.PassOneMutant{Mutant: lang.Mutant{ID: "p"}, Tests: []string{"TestP"}, Limit: 3 * time.Second, CPULimit: time.Second}
	por := lang.PassOneRun{Tests: []string{"TestAll"}, Mutants: []lang.PassOneMutant{{Mutant: lang.Mutant{ID: "q"}}, planned}}

	got := aloneRun(por, []lang.Mutant{{ID: "p"}, {ID: "x"}})

	if got.Reruns != "alone" || got.Listing != nil || len(got.Mutants) != 2 {
		t.Fatalf("aloneRun = %+v; want an alone run of p and x", got)
	}
	if p := got.Mutants[0]; p.Mutant.ID != "p" || p.Limit != planned.Limit || p.CPULimit != planned.CPULimit || len(p.Tests) != 1 || p.Tests[0] != "TestP" {
		t.Errorf("p = %+v; want its own plan %+v", p, planned)
	}
	if x := got.Mutants[1]; x.Mutant.ID != "x" || len(x.Tests) != 1 || x.Tests[0] != "TestAll" {
		t.Errorf("x = %+v; want the run's tests", x)
	}
}

// failingAlone is a pass-one helper whose alone run fails.
type failingAlone struct{ deferringPassOne }

func (f failingAlone) PassOneFor(run lang.PassOneRun) lang.Language {
	if run.Reruns == "alone" {
		return resolveRun{script: "echo broken >&2; exit 3"}
	}
	return f.deferringPassOne.PassOneFor(run)
}

// A failing rerun alone of the timed-out mutants is the set's problem
// (#1427): nothing is judged without its verdict.
func TestTimedOutAloneFails(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	var runs []lang.PassOneRun
	l := failingAlone{deferringPassOne{runs: &runs}}
	c := runner.Config{MutationTimeout: time.Minute}

	_, problem := timedOutAlone(toddignore.VCS, l, l, c, root, ".", nil, nil, lang.PassOneRun{}, []lang.Mutant{{ID: "t1"}})

	if !strings.Contains(problem, "broken") {
		t.Errorf("problem = %q; want the alone run's failure", problem)
	}
}
