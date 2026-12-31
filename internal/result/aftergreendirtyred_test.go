package result

import (
	"maps"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit on a green tree whose dirty tests go red also runs the
// affected units (#1890): the deny names every test that failed, and a
// removal is judged by every test it broke. The results of both runs count,
// and a test that failed in the dirty run stays failed. The result is red
// only if both runs gave theirs: with some units unknown a red would allow
// a removal that broke one of them.
func TestAfterGreenDirtyRed(t *testing.T) {
	broken := "fail test_add\nfail test_other\n"
	add, dirty, other := lang.UnitID{".", "test_add"}, lang.UnitID{".", "test_dirty"}, lang.UnitID{".", "test_other"}
	for name, c := range map[string]struct {
		cov, units string
		hangs      bool
		result     lang.Result
		cause      string
		problem    bool
		want       map[lang.UnitID]bool
		runs       []string
	}{
		"the affected units fail": {cov: broken, units: broken,
			result: lang.Red, want: map[lang.UnitID]bool{add: false, dirty: true, other: false}, runs: []string{"dirty", "map", "units"}},
		"the affected units pass": {cov: toyCovMap,
			result: lang.Red, want: map[lang.UnitID]bool{add: false, dirty: true}, runs: []string{"dirty", "map"}},
		"a test passes in the dirty run and fails after it": {cov: "fail test_add\nfail test_dirty\npass test_other\n", units: "fail test_add\nfail test_dirty\n",
			result: lang.Red, want: map[lang.UnitID]bool{add: false, dirty: false, other: true}, runs: []string{"dirty", "map", "units"}},
		"the affected units time out": {hangs: true,
			result: lang.Amber, cause: "timeout", want: map[lang.UnitID]bool{add: false, dirty: true}, runs: []string{"dirty"}},
		"the coverage run fails": {cov: toyNoMap, units: toyGreen,
			problem: true, runs: []string{"dirty", "map", "units"}},
	} {
		t.Run(name, func(t *testing.T) {
			root, log := toyProject(t)
			if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %v %q", s.Result, problem)
			}
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}
			canned := toyCanned{dirty: "fail test_add\npass test_dirty\n", all: toyGreen, cov: c.cov, units: c.units, log: log}
			var l lang.Language = canned
			conf := config()
			if c.hangs {
				// Only the map run times out, and always after the dirty run (#817).
				mapping := new(bool)
				l = toyMapTimesOut{canned, mapping}
				conf.After = func(d time.Duration) <-chan time.Time {
					if !*mapping {
						return time.After(d)
					}
					fired := make(chan time.Time)
					close(fired)
					return fired
				}
			}

			s, problem := AfterGreen(runwire.Kept, git.Adapter{}, l, conf, root, map[string]string{"calc.toy": toySub})

			if got := testRuns(t, log); (problem != "") != c.problem || !slices.Equal(got, c.runs) {
				t.Fatalf("problem %q, runs %v; want a problem: %v, runs %v", problem, got, c.problem, c.runs)
			}
			if !c.problem && (s.Result != c.result || s.Cause != c.cause || !maps.Equal(s.Units, c.want)) {
				t.Errorf("got %v %q, units %v; want %v %q, units %v", s.Result, s.Cause, s.Units, c.result, c.cause, c.want)
			}
		})
	}
}
