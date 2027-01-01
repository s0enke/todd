package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	beforepkg "github.com/s0enke/todd/internal/before"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// loggedToy is toy with a store, whose runs log what they were asked: a run
// by name passes, a units run fails the units of package failing.
type loggedToy struct {
	toy.Toy
	log, failing string
}

func (loggedToy) Fingerprint() []string { return []string{"echo", "logged toy"} }

func (k loggedToy) NamedTestsCommand(_ time.Duration, tests []string) []string {
	return []string{"sh", "-c", `echo "named+$2" >> "$1"; echo "pass $2"`, "sh", k.log, strings.Join(tests, "+")}
}

func (k loggedToy) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	out := ""
	for _, u := range units {
		verdict := "pass "
		if u.Package == k.failing {
			verdict = "fail "
		}
		out += "package " + u.Package + "\n" + verdict + u.Test + "\n"
	}
	return []string{"sh", "-c", `echo units >> "$1"; printf %s "$2"`, "sh", k.log, out}
}

// unlistedToy is loggedToy without a list of the test files a build
// compiles.
type unlistedToy struct {
	lang.Language
	k loggedToy
}

func (u unlistedToy) Fingerprint() []string { return u.k.Fingerprint() }

// The before-run of a test edit takes the results a units run of the tree
// stored (#1077) for a test name if every test of that name on disk has one;
// else it runs the name. A test file whose package the map does not know, or
// that todd cannot read, may hold a test no result is known of.
func TestBeforeResultTakesUnitResults(t *testing.T) {
	const test = "test_add() {\n\t:\n}\n"
	named := []string{"named+test_add"}
	here := []lang.Unit{{Package: ".", Test: "test_add"}}
	both := []lang.Unit{here[0], {Package: "e2e", Test: "test_add"}}
	known := map[string]string{".": ".", "e2e": "e2e"}
	for _, tc := range []struct {
		name     string
		more     map[string]string // files beside calc.toy and its test
		packages map[string]string // the map's
		units    []lang.Unit       // run before
		failing  string
		unlisted bool
		runs     []string
		result   lang.Result
	}{
		{"the test's result is stored", nil, known, here, "", false, nil, lang.Green},
		{"the test failed", nil, known, here, ".", false, nil, lang.Red},
		{"each package's test of the name is stored", map[string]string{"e2e/a_test.toy": test}, known, both, "e2e", false, nil, lang.Red},
		{"another package's test of the name is not stored", map[string]string{"e2e/a_test.toy": test}, known, here, "", false, named, lang.Green},
		{"the map does not know another package's test of the name", map[string]string{"e2e/a_test.toy": test}, map[string]string{".": "."}, both, "e2e", false, named, lang.Green},
		{"no package is known", nil, nil, here, "", false, named, lang.Green},
		{"a test file does not parse", map[string]string{"e2e/a_test.toy": "test_add() {\n"}, known, here, "", false, named, lang.Green},
		{"a production file does not parse", map[string]string{"e2e/a.toy": "add() {\n"}, known, here, "", false, named, lang.Green},
		{"the language lists no test files", nil, known, here, "", true, named, lang.Green},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("TODD_EXEC", "") // the tests run on the host
			files := map[string]string{"calc.toy": "add() {\n\t:\n}\n", "calc_test.toy": test}
			for f, s := range tc.more {
				files[f] = s
			}
			root := fixture.Committed(t, files)
			k := loggedToy{log: filepath.Join(t.TempDir(), "runs"), failing: tc.failing}
			var l lang.Language = k
			if tc.unlisted {
				l = unlistedToy{k, k}
			}
			c := headConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
			m := covermap.Taken{Tree: covermap.Tree{Environment: runner.MapEnvironment(l, c, root)}, Map: lang.CoverageMap{Packages: tc.packages}}
			if err := runwire.Kept.SaveHead(root, m); err != nil {
				t.Fatal(err)
			}
			runner.DirtyRun(git.Adapter{}, l, c, nil, root, []string{"test_other"}) // it builds the tree
			runner.UnitsRunBy(git.Adapter{}, l, c, root, nil, tc.units)
			before := runs(t, k.log)
			c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root} // the next check, same tree

			r, cause, problem := beforepkg.BeforeResult(runwire.Kept, git.Adapter{}, l, c, root, ".")

			ran := runs(t, k.log)[len(before):]
			if !slices.Equal(ran, tc.runs) || r != tc.result || cause != "" || problem != "" {
				t.Errorf("ran %q, got %v %q (problem %q); want %q, %v", ran, r, cause, problem, tc.runs, tc.result)
			}
		})
	}
}
