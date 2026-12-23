package weakened

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// childToy is passOneToy whose map says that a child process ran each block of
// unit child, and that records each mutant's ByChild tests (#1740).
type childToy struct {
	passOneToy
	child   lang.UnitID
	byChild *[][]string
}

func (p childToy) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	cov, err := p.passOneToy.ParseUnits(stdout)
	for _, u := range cov.Units {
		for i := range u.Ran {
			u.Ran[i].Child = p.child == lang.UnitID{u.Package, u.Test}
		}
	}
	return cov, err
}

func (p childToy) PassOneFor(run lang.PassOneRun) lang.Language {
	for _, m := range run.Mutants {
		*p.byChild = append(*p.byChild, m.ByChild)
	}
	return p.passOneToy.PassOneFor(run)
}

// The touched tests meet a candidate by a child process where the map says a
// child of theirs ran its line (#1740), also when the map holds the test as
// its data sets. A child of another test, or of a test of the same name in
// another package, does not count.
func TestOfTouchedTestByChild(t *testing.T) {
	for _, tc := range []struct {
		child lang.UnitID
		want  []string
	}{
		{lang.UnitID{toyPkg, "test_add/b"}, []string{"test_add"}},
		{lang.UnitID{toyPkg, "test_sub"}, nil},
		{lang.UnitID{"other", "test_add"}, nil},
	} {
		root, log := toyProject(t)
		elsewhere := toyUnit("test_add", false, toyLines(1, 3))
		elsewhere.Package = "other"
		both := toyCoverage(toyUnit("test_add/a", false, toyLines(4, 6)), toyUnit("test_add/b", false, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(1, 3)), elsewhere)
		k := childToy{passOneToy{toyCanned{before: both, after: both, list: toyListed(toyAdd), catch: map[string]string{"test_add": toyAddLine}, catchAfter: map[string]string{"test_add": toyAddLine}, log: log}, &[][]string{}}, tc.child, &[][]string{}}
		c := config()
		c.PassOne = true

		_, lost, problem := Of(k, c, root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

		if len(lost) != 0 || problem != "" || !slices.EqualFunc(*k.byChild, [][]string{tc.want, tc.want}, slices.Equal) {
			t.Errorf("child of %v: lost %v, problem %q, by child %v; want none lost, %v twice", tc.child, ids(lost), problem, *k.byChild, tc.want)
		}
	}
}
