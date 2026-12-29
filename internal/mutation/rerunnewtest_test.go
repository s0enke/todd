package mutation

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// limitedPassOne is an answeredPassOne whose run of some tests has its limit
// in its argv, as Go's has. It records the argv of each of the mutator's
// reruns alone.
type limitedPassOne struct {
	answeredPassOne
	argvs *[][]string
}

func (limitedPassOne) TestsMutation(_ string, _, _ []string, limit time.Duration) ([]string, string) {
	return []string{"true", limit.String()}, "report"
}

func (p limitedPassOne) Planned(argv []string, run lang.MutationRun) []string {
	if run.Mutant != "" {
		*p.argvs = append(*p.argvs, argv)
	}
	return p.answeredPassOne.Planned(argv, run)
}

// After a helper run of selected tests, the mutator's rerun alone of a mutant
// that the helper left unconfirmed has the helper run's limit in its argv
// (#1903, roborev 4201): the longer of the selection's, which does not know a
// new test's time, and the answer's.
func TestSetByAskingRerunLimitOfATestNewToTheMap(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	unit := func(test string, took time.Duration) lang.Unit {
		return lang.Unit{Package: ".", Test: test, Elapsed: took, CPU: took}
	}
	of := func(units ...lang.Unit) lang.CoverageMap {
		return lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}
	}
	add, slow := unit("test_add", time.Second), unit("test_new", 16*time.Second)
	for _, tc := range []struct {
		name    string
		known   lang.CoverageMap
		passing []lang.UnitID
		port    answeringAgain
		want    string
	}{
		{"a slow test new to the map", of(add), []lang.UnitID{{".", "test_add"}, {".", "test_new"}}, answeringAgain{testrun.MapA{Map: of(add)}, testrun.MapA{Map: of(add, slow), Ran: []lang.Unit{slow}}}, "44s"},
		{"a test faster than in the map", of(unit("test_add", 20*time.Second)), []lang.UnitID{{".", "test_add"}}, answeringAgain{first: testrun.MapA{Map: of(add)}}, "50s"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
			var runs []lang.PassOneRun
			var reruns []lang.MutationRun
			var argvs [][]string
			l := limitedPassOne{answeredPassOne{recordingPassOne{deferringPassOne{preparingPassOne{base, nil}, &runs}, &reruns}}, &argvs}
			c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}
			s := BoundSelection(testruntest.MapOf(tc.known), l, c, root, nil, SelectionFacts{Passing: tc.passing})

			set, problem := setByAsking(nil, tc.port, git.Adapter{}, l, s, c, parseStatus("e"), root, ".", nil, nil)

			wantE1AndT1(t, problem, set)
			if want := [][]string{{"true", tc.want}}; !reflect.DeepEqual(argvs, want) {
				t.Errorf("argvs of the reruns alone %q; want %q, u1's", argvs, want)
			}
		})
	}
}
