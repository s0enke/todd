package testedit

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// Covered mutates the whole package (nil), with no coverage run, for an
// edit to more than tests (#81): a helper or a line outside the tests
// other files' tests may use; or a new file.
func TestCoveredWholePackage(t *testing.T) {
	head := ". ./calc.toy\n"
	add := "test_add() {\n\t:\n}\n"
	old := head + "want=$(cat testdata/sub.txt)\n" + add
	for _, c := range []struct{ name, file, content string }{
		{"a var added", "calc_test.toy", old + "seed=1\n"},
		{"a line outside the tests changed", "calc_test.toy", head + "want=$(cat testdata/any.txt)\n" + add},
		{"a new file", "sub_test.toy", head + add},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), old)

			funcs, problem := Covered(runwire.Broker, git.Adapter{}, textOnly{toy.Toy{}}, runner.Config{}, root, ".", c.file, c.content)

			if funcs != nil || problem != "" {
				t.Errorf("got %v, problem %q; want nil, the whole package", funcs, problem)
			}
		})
	}
}

// toyCovering is toyEdit whose coverage map can't be read if mapFails, and
// whose coverage run records the tests it runs in ran.
type toyCovering struct {
	toyEdit
	mapFails bool
	ran      *[]string
}

func (k toyCovering) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	if k.mapFails {
		return lang.CoverageMap{}, errors.ErrUnsupported
	}
	return k.toyEdit.ParseUnits(stdout)
}

func (k toyCovering) Coverage(dir string, tests []string) ([]string, string) {
	*k.ran = tests
	return k.toyEdit.Coverage(dir, tests)
}

// calcToy is a toy package of add and sub.
const calcToy = "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"

// An edit that adds a helper next to the tests and changes one test runs
// coverage of only that test (#298), not the whole package. With no
// changed helper it needs no coverage map: one that can't be read changes
// nothing.
func TestCoveredAddedHelper(t *testing.T) {
	sub := "test_sub() {\n\tsub 3 2\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calcToy,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 1 2\n}\n" + sub,
	})
	edit := ". ./calc.toy\nsum() {\n\techo \"sum $1\"\n}\ntest_add() {\n\t[ \"$(add 1 2)\" = 3 ] || sum \"$(add 1 2)\"\n}\n" + sub
	var ran []string

	funcs, problem := Covered(runwire.Broker, git.Adapter{}, toyCovering{mapFails: true, ran: &ran}, runner.LoadConfig(), root, ".", "calc_test.toy", edit)

	if problem != "" || funcs == nil || !slices.Equal(ran, []string{"test_add"}) {
		t.Errorf("got %v, ran %v, problem %q; want the coverage of test_add, the changed test", funcs, ran, problem)
	}
}

// A changed helper in a file without tests runs coverage of the tests that
// ran it (#298): only test_add uses eq, test_sub checks on its own.
func TestCoveredChangedHelper(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":         calcToy,
		"helpers_test.toy": "eq() {\n\t[ \"$1\" = \"$2\" ] || return 1\n}\n",
		"calc_test.toy":    ". ./calc.toy\n. ./helpers_test.toy\ntest_add() {\n\teq \"$(add 1 2)\" 3\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n",
	})
	weak := "eq() {\n\t[ \"$1\" = \"$2\" ] || :\n}\n"
	eq := lang.TestFileEdit{Helpers: map[int]bool{1: true, 2: true, 3: true}}
	var ran []string

	// Without the map todd can't tell which tests reach eq: a problem, not
	// a scope without them. First, before a map is stored.
	if funcs, problem := Covered(runwire.Broker, git.Adapter{}, toyCovering{toyEdit: toyEdit{e: eq}, mapFails: true, ran: &ran}, runner.LoadConfig(), root, ".", "helpers_test.toy", weak); problem == "" {
		t.Errorf("got %v and no problem; want one: the coverage map failed", funcs)
	}
	funcs, problem := Covered(runwire.Broker, git.Adapter{}, toyCovering{toyEdit: toyEdit{e: eq}, ran: &ran}, runner.LoadConfig(), root, ".", "helpers_test.toy", weak)

	if problem != "" || funcs == nil || !slices.Equal(ran, []string{"test_add"}) {
		t.Errorf("got %v, ran %v, problem %q; want the coverage of test_add, which ran eq", funcs, ran, problem)
	}
}

// slowCoverage's coverage run takes 5 s.
type slowCoverage struct{ toy.Toy }

func (slowCoverage) Coverage(string, []string) ([]string, string) {
	return []string{"sleep", "5"}, "cover.out"
}

// A coverage run cut off at its limit is a problem that names the limit as
// a Go duration (#523).
func TestCoveredTimeout(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calcToy,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 1 2\n}\n",
	})
	c := runner.Config{TestTimeout: 4 * time.Minute}
	c.After = func(time.Duration) <-chan time.Time { return time.After(0) } // the limit is over at once

	_, problem := Covered(runwire.Broker, git.Adapter{}, slowCoverage{}, c, root, ".", "calc_test.toy", ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n")

	if want := "the coverage run took longer than TODD_TEST_TIMEOUT (4m0s)"; problem != want {
		t.Errorf("got %q, want %q", problem, want)
	}
}

// A changed const runs coverage of the tests that name it, or ran a helper
// that does (#298), next to the changed test_slack: test_add names slack,
// test_mul runs near, test_sub neither. If something before every test
// names it, any test may see it: the whole package.
func TestCoveredChangedConst(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	tests := ". ./calc.toy\n. ./slack_test.toy\nnear() {\n\t[ $(($1 - $2)) -le \"$slack\" ]\n}\n" +
		"test_add() {\n\t[ $(($(add 1 2) - 3)) -le \"$slack\" ]\n}\n" +
		"test_mul() {\n\tnear \"$(mul 2 3)\" 6\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	slackTest := func(slack, msg string) string {
		return ". ./calc.toy\nslack=" + slack + "\ntest_slack() {\n\t[ \"$(add 0 0)\" = 0 ] || echo \"" + msg + "\"\n}\n"
	}
	for _, c := range []struct {
		name  string
		whole bool
		want  []string
	}{
		{"named or run through a helper", false, []string{"test_add", "test_mul", "test_slack"}},
		{"named before every test", true, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{
				"calc.toy":       calcToy + "mul() {\n\techo $(($1 * $2))\n}\n",
				"slack_test.toy": slackTest("0", "want 0"),
				"calc_test.toy":  tests,
			})
			k := toyCovering{toyEdit: toyEdit{e: lang.TestFileEdit{Decls: []string{"slack"}}, named: []string{"test_add"}, helpers: map[string]map[int]bool{"calc_test.toy": {3: true, 4: true, 5: true}}, whole: c.whole}, ran: new([]string)}

			funcs, problem := Covered(runwire.Broker, git.Adapter{}, k, runner.LoadConfig(), root, ".", "slack_test.toy", slackTest("100", "want zero"))

			if problem != "" || (funcs == nil) != (c.want == nil) || !slices.Equal(*k.ran, c.want) {
				t.Errorf("got %v, ran %v, problem %q; want the coverage of %v", funcs, *k.ran, problem, c.want)
			}
		})
	}
}

// Changed tests that ran none of the package's code cover none of its
// functions (#484): an empty list, not nil, which is the whole package.
func TestCoveredNone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc_test.toy": "test_add() {\n\t:\n}\n",
	})

	funcs, problem := Covered(runwire.Broker, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, ".", "calc_test.toy", "test_add() {\n\ttrue\n}\n")

	if problem != "" || funcs == nil || len(funcs) != 0 {
		t.Errorf("got %#v, problem %q; want none, not nil", funcs, problem)
	}
}

// The coverage run names the changed tests sorted: the same edit, the same
// command (#347).
func TestCoveredSortsTests(t *testing.T) {
	var old, edit string
	for _, name := range []string{"test_e", "test_d", "test_c", "test_b", "test_a"} {
		old += name + "() {\n\t:\n}\n"
		edit += name + "() {\n\ttrue\n}\n"
	}
	root := fixture.Committed(t, map[string]string{"calc_test.toy": old})
	var tests []string

	_, problem := Covered(runwire.Broker, git.Adapter{}, toyCovering{ran: &tests}, runner.LoadConfig(), root, ".", "calc_test.toy", edit)

	if want := []string{"test_a", "test_b", "test_c", "test_d", "test_e"}; problem != "" || !slices.Equal(tests, want) {
		t.Errorf("ran %v, problem %q; want %v", tests, problem, want)
	}
}

// A changed helper of one line reaches the tests that ran it (#298), as a
// longer one does: test_sub runs two, test_add does not.
func TestCoveredChangedOneLineHelper(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	tests := func(two string) string {
		return ". ./calc.toy\ntwo() {\n\techo " + two + "\n}\ntest_add() {\n\tadd 1 2\n}\ntest_sub() {\n\tsub 3 \"$(two)\"\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calcToy,
		"calc_test.toy": tests("2"),
	})
	var ran []string

	_, problem := Covered(runwire.Broker, git.Adapter{}, toyCovering{toyEdit: toyEdit{e: lang.TestFileEdit{Helpers: map[int]bool{3: true}}}, ran: &ran}, runner.LoadConfig(), root, ".", "calc_test.toy", tests("$((1 + 1))"))

	if problem != "" || !slices.Equal(ran, []string{"test_sub"}) {
		t.Errorf("ran %v, problem %q; want [test_sub]", ran, problem)
	}
}
