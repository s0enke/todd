package mutation

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// listsAndStands is listedPassOne whose listing is always mutants, and whose
// standing answer is stands.
type listsAndStands struct {
	listedPassOne
	mutants []lang.Mutant
	stands  map[lang.Line]lang.Stand
}

func (l listsAndStands) ParseMutation([]byte) ([]lang.Mutant, error) { return l.mutants, nil }

func (listsAndStands) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (l listsAndStands) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return l.stands, nil
}

// In a run of every function (nil funcs) with a map (#1094), a mutant no
// test of the package covers runs the run's tests, every one, at the run's
// limit: of both tests' 3 s (Q84). One whose line nothing uses is not in the
// run (#852).
func TestSetByOfEveryFunctionRunsLeftAndDropsUnused(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\nsub() {\n\techo 2\n}\nmul() {\n\techo 3\n}\n"})
	mutant := func(id string, line int, diff string) lang.Mutant {
		return lang.Mutant{ID: id, File: "calc.toy", Line: line, Mutator: "statement/remove", Diff: diff}
	}
	covered := mutant("m1", 2, "@@ -2 +2 @@\n-\techo 1\n+:\n")
	left := mutant("m2", 5, "@@ -5 +5 @@\n-\techo 2\n+:\n")
	unused := mutant("m3", 8, "@@ -8 +8 @@\n-\techo 3\n+:\n")
	var got lang.PassOneRun
	l := listsAndStands{newListedPassOne(t, "", &got), []lang.Mutant{covered, left, unused}, map[lang.Line]lang.Stand{{File: "calc.toy", Line: 8}: {}}}
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second},
		{Package: ".", Test: "test_base", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 1}}, Elapsed: 2 * time.Second},
	}, Packages: map[string]string{".": "."}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > " + filepath.Join(t.TempDir(), "report")}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}

	if _, problem := setByAnswering(l, NewSelection(tr, c, root, SelectionFacts{Map: cov}), c, parseStatus("e"), root, ".", nil, nil); problem != "" {
		t.Fatal(problem)
	}

	want := []lang.PassOneMutant{{Mutant: covered, Tests: []string{"test_add"}, Limit: 12 * time.Second}, {Mutant: left}}
	if got.Tests != nil || got.Limit != 16*time.Second || !reflect.DeepEqual(got.Mutants, want) {
		t.Errorf("tests %q, limit %s, mutants %+v; want every test, 16s, %+v", got.Tests, got.Limit, got.Mutants, want)
	}
}
