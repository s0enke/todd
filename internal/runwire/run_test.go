package runwire

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// setsToy is toy whose coverage map run gives test_add a data set for each
// set its loop names in calc_test.toy, as a Go test's subtests are (#227).
type setsToy struct{ toy.Toy }

func (setsToy) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"bash", "-c", `for s in $(sed -n 's/.*for set in \([^;]*\);.*/\1/p' calc_test.toy); do echo "pass test_add/$s"; done`}}
}

// The cached map stays on the lines of the code it maps (#211): after add
// grew, a unit kept from the first map still points into sub, so a change
// to sub re-runs test_sub.
func TestCoverageMapFollowsMovedLines(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := func(add, sub string) string {
		return "add() {\n" + add + "}\nsub() {\n" + sub + "}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc("\techo $(($1 + $2))\n", "\techo $(($1 - $2))\n"),
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n",
	})
	grown := "\ts=$1\n\ts=$((s + $2))\n\techo $s\n" // add: lines 1-5, sub: 6-8
	l, c := toy.Toy{}, runner.LoadConfig()

	var m lang.CoverageMap
	for _, files := range []map[string]string{
		nil,
		{"calc.toy": calc(grown, "\techo $(($1 - $2))\n")},
		{"calc.toy": calc(grown, "\techo $(($1 - $2 - 0))\n")},
	} {
		var problem string
		if m, problem = testrun.UnitsMap(runner.Maps(runner.Kept, git.Adapter{}, l, c), root, files); problem != "" {
			t.Fatal(problem)
		}
	}

	sub := false
	for _, u := range m.Units {
		for _, b := range u.Ran {
			if u.Test == "test_sub" && b.File != "calc_test.toy" { // its own lines may show too (#224)
				sub = true
				if b.From < 6 || b.To > 8 {
					t.Errorf("test_sub ran calc.toy %d-%d, want lines of sub (6-8)", b.From, b.To)
				}
			}
		}
	}
	if !sub {
		t.Errorf("no test_sub in the map: %v", m.Units)
	}
}

// A data set renamed in a test whose body alone changed leaves the map with
// the test's re-run (#227): its old unit would keep its old coverage, and
// its failure.
func TestCoverageMapDropsRenamedDataSet(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := func(set string) string {
		return ". ./calc.toy\ntest_add() {\n\tfor set in " + set + " pos; do [ \"$(add 2 3)\" = 5 ]; done\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": test("neg"),
	})
	l, c := setsToy{}, runner.LoadConfig()
	if _, problem := testrun.UnitsMap(runner.Maps(runner.Kept, git.Adapter{}, l, c), root, nil); problem != "" {
		t.Fatal(problem)
	}

	m, problem := testrun.UnitsMap(runner.Maps(runner.Kept, git.Adapter{}, l, c), root, map[string]string{"calc_test.toy": test("minus")})

	if problem != "" {
		t.Fatal(problem)
	}
	got := map[string]bool{}
	for _, u := range m.Units {
		got[u.Test] = true
	}
	if len(m.Units) != 2 || !got["test_add/minus"] || !got["test_add/pos"] {
		t.Errorf("units %v, want test_add/minus and test_add/pos", m.Units)
	}
}
