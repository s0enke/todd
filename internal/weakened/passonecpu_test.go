package weakened

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// cpuToy is passOneToy whose units each took one second of CPU time per line
// they ran, and that records the CPU limit of each pass-one run (#1791).
type cpuToy struct {
	passOneToy
	limits *[]time.Duration
}

func (p cpuToy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	cov, err := p.toyCanned.ParseUnits(stdout)
	for i, u := range cov.Units {
		cov.Units[i].CPU = time.Duration(len(u.Ran)) * time.Second
	}
	return cov, err
}

func (p cpuToy) PassOneFor(run lang.PassOneRun) lang.Language {
	*p.limits = append(*p.limits, run.CPULimit)
	return p.passOneToy.PassOneFor(run)
}

// The touched tests meet a candidate through pass one at the CPU limit of
// their CPU times in the map of the tree they run on (#1791): the one before
// the edit, then the one after it. A test the map holds as its data sets took
// the sum of theirs; with one not measured, no pass-one run.
func TestOfPassOneCPULimit(t *testing.T) {
	elsewhere := toyUnit("test_add", false, toyLines(1, 3))
	elsewhere.Package = "other"
	sub := toyUnit("test_sub", false, toyLines(1, 6))
	a := toyUnit("test_add/a", false, toyLines(1, 3))
	for _, tc := range []struct {
		name string
		b    lang.Unit // before the edit, beside a
		want []time.Duration
	}{
		{"both measured", toyUnit("test_add/b", false, toyLines(4, 5)), []time.Duration{20 * time.Second, 22 * time.Second}},
		{"one not measured", toyUnit("test_add/b", false), []time.Duration{22 * time.Second}},
	} {
		root, log := toyProject(t)
		before := toyCoverage(elsewhere, sub, a, tc.b)
		after := toyCoverage(elsewhere, sub, a, toyUnit("test_add/b", false, toyLines(4, 6)))
		k := cpuToy{passOneToy{toyCanned{before: before, after: after, list: toyListed(toyAdd), catch: map[string]string{"test_add": toyAddLine}, catchAfter: map[string]string{"test_add": toyAddLine}, log: log}, &[][]string{}}, &[]time.Duration{}}
		c := config()
		c.PassOne = true

		_, lost, problem := Of(k, c, root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

		if len(lost) != 0 || problem != "" || !slices.Equal(*k.limits, tc.want) {
			t.Errorf("%s: lost %v, problem %q, CPU limits %v; want none lost, %v", tc.name, ids(lost), problem, *k.limits, tc.want)
		}
	}
}
