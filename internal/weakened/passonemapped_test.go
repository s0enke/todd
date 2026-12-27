package weakened

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// mappedToy is passOneToy whose units each took 100 seconds per line they
// ran, and that records the wall limit of each pass-one run (#2058).
type mappedToy struct {
	passOneToy
	limits *[]time.Duration
}

func (p mappedToy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	cov, err := p.passOneToy.ParseUnits(stdout)
	for i, u := range cov.Units {
		cov.Units[i].Elapsed = time.Duration(100*len(u.Ran)) * time.Second
	}
	return cov, err
}

func (p mappedToy) PassOneFor(run lang.PassOneRun) lang.Language {
	*p.limits = append(*p.limits, run.Limit)
	return p.passOneToy.PassOneFor(run)
}

// The touched tests meet a candidate through pass one at the limit of their
// times in the map of the tree they run on (#2058): the one before the edit,
// then the one after it. Where that map has no time for one of a test's data
// sets, or has it as failed, a timing run gives the limit: 0 in want, as the
// toy's runs take far less than the map says.
func TestOfPassOneLimitFromTheMapOfItsTree(t *testing.T) {
	a := toyUnit("test_add/a", false, toyLines(1, 3))
	five, six := toyUnit("test_add/b", false, toyLines(4, 5)), toyUnit("test_add/b", false, toyLines(4, 6))
	untimed, failed := toyUnit("test_add/b", false), toyUnit("test_add/b", true, toyLines(4, 6))
	const before, after = 1010 * time.Second, 1210 * time.Second // twice 500 s and 600 s, plus 10 s
	for _, tc := range []struct {
		name          string
		before, after lang.Unit // beside a
		want          []time.Duration
	}{
		{"timed in both", five, six, []time.Duration{before, after}},
		{"no time before", untimed, six, []time.Duration{0, after}},
		{"no time after", five, untimed, []time.Duration{before, 0}},
		{"failed after", five, failed, []time.Duration{before, 0}},
	} {
		root, log := toyProject(t)
		k := mappedToy{passOneToy{toyCanned{before: toyCoverage(a, tc.before), after: toyCoverage(a, tc.after), list: toyListed(toyAdd), catch: map[string]string{"test_add": toyAddLine}, catchAfter: map[string]string{"test_add": toyAddLine}, log: log}, &[][]string{}}, &[]time.Duration{}}
		c := config()
		c.PassOne = true

		_, lost, problem := Of(k, c, root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

		var got []time.Duration
		for _, d := range *k.limits {
			if d < 100*time.Second {
				d = 0 // a timing run's
			}
			got = append(got, d)
		}
		if len(lost) != 0 || problem != "" || !slices.Equal(got, tc.want) {
			t.Errorf("%s: lost %v, problem %q, limits %v; want none lost, %v", tc.name, ids(lost), problem, *k.limits, tc.want)
		}
	}
}
