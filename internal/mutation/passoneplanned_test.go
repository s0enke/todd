package mutation

import (
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// caseStands is standsFor whose statements are stmts, whatever the source:
// a case line maps to its switch's line, as Go's does (#1088).
type caseStands struct {
	standsFor
	stmts map[int]int
}

func (k caseStands) StatementLines([]byte) (map[int]int, error) { return k.stmts, nil }

// Pass one plans each mutant against the covering tests of its statement's
// line (#1094), through the lines standing for it (Q102), at the limit of
// their times (Q84). The helper runs only the package's own tests: another
// package's covering test is left to pass two, and a mutant only another
// package's tests cover survives pass one without a run. A test the map has
// not timed plans the mutant at the run's limit (zero). A mutant whose line
// nothing uses is dropped: neither run nor left (#852).
func TestPassOnePlanned(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	k := caseStands{standsFor{log: filepath.Join(t.TempDir(), "asked.log"), answer: map[lang.Line]lang.Stand{
		{File: "calc.toy", Line: 5}: {Lines: []lang.Line{{File: "calc.toy", Line: 9}}},
		{File: "calc.toy", Line: 7}: {},
	}}, map[int]int{4: 3}}
	unit := func(pkg, test string, line int, took time.Duration) lang.Unit {
		return lang.Unit{Package: pkg, Test: test, Ran: []lang.Block{{File: "calc.toy", From: line, To: line}}, Elapsed: took}
	}
	cov := lang.CoverageMap{Units: []lang.Unit{
		unit("other", "test_other", 2, time.Second),
		unit(".", "test_add", 2, time.Second),
		unit(".", "test_sub", 9, 2*time.Second),
		unit(".", "test_kind", 3, 0),
		unit("other", "test_far", 8, time.Second),
	}, Packages: map[string]string{".": ".", "other": "other"}}
	m := func(id string, line int) lang.Mutant {
		return lang.Mutant{ID: id, File: "calc.toy", Line: line, Mutator: "statement/remove"}
	}
	add, sub, unused, kase, far := m("m1", 2), m("m2", 5), m("m3", 7), m("m4", 4), m("m5", 8)

	c := runner.LoadConfig()
	c.UnitTimeout = time.Minute // the package's limit: an untimed test plans at the run's

	run, left, problem := passOnePlan(toddignore.VCS, k, c, root, map[string]string{}, ".", []lang.Mutant{add, sub, unused, far, kase}, cov)

	want := []lang.PassOneMutant{
		{Mutant: add, Tests: []string{"test_add"}, Limit: 12 * time.Second},
		{Mutant: sub, Tests: []string{"test_sub"}, Limit: 14 * time.Second},
		{Mutant: kase, Tests: []string{"test_kind"}},
	}
	if problem != "" || !reflect.DeepEqual(run, want) || !slices.Equal(left, []lang.Mutant{far}) {
		t.Errorf("run %+v, left %v, problem %q; want run %+v, left %v", run, left, problem, want, []lang.Mutant{far})
	}
}

// The helper runs each planned mutant against its own covering tests, and
// one passOnePlan leaves against the run's tests at the run's limit, as
// without a map (#1094): the stored report holds its verdict too.
func TestPassOneMutants(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"})
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}, Elapsed: time.Second},
		{Package: "other", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}, Elapsed: time.Second},
	}, Packages: map[string]string{".": ".", "other": "other"}}
	add := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	sub := lang.Mutant{ID: "m2", File: "calc.toy", Line: 5, Mutator: "statement/remove"}

	got, problem := passOneMutants(toddignore.VCS, toy.Toy{}, runner.LoadConfig(), root, map[string]string{}, ".", []lang.Mutant{add, sub}, cov, []string{"test_sel"})

	want := []lang.PassOneMutant{{Mutant: add, Tests: []string{"test_add"}, Limit: 12 * time.Second}, {Mutant: sub, Tests: []string{"test_sel"}}}
	if problem != "" || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, problem %q; want %+v", got, problem, want)
	}
}

// unanswered is standsFor whose answer does not parse.
type unanswered struct{ standsFor }

func (unanswered) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return nil, errors.New("no answer")
}

// A plan whose standing lines todd cannot tell is the problem, with no
// mutant planned.
func TestPassOnePlannedProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	k := unanswered{standsFor{log: filepath.Join(t.TempDir(), "asked.log")}}
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}

	run, left, problem := passOnePlan(toddignore.VCS, k, runner.LoadConfig(), root, map[string]string{}, ".", []lang.Mutant{m}, lang.CoverageMap{Packages: map[string]string{".": "."}})

	if problem == "" || run != nil || left != nil {
		t.Errorf("run %+v, left %v, problem %q; want only a problem", run, left, problem)
	}
}
