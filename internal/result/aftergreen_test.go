package result

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A production edit on a green tree runs the dirty tests, then one
// coverage run of the affected units for both the result and the map
// (Q91, #548): no batched run of them. A failed unit is red, a run killed
// at the test timeout amber, a failed build or red dirty tests end it, no
// affected test is green, and affected tests that are all gone run every
// test, as State does.
func TestAfterGreen(t *testing.T) {
	failed := `{"Units":[{"Package":"example.com/calc","Test":"TestAdd","Failed":true}],"Packages":{"example.com/calc":"."}}`
	other := `{"Units":[{"Package":"example.com/other","Test":"TestAdd"}],"Packages":{"example.com/calc":".","example.com/other":"other"}}`
	sibling := `{"Units":[{"Package":"example.com/calc","Test":"TestOther"}],"Packages":{"example.com/calc":"."}}`
	for _, c := range []struct {
		name, file, content string
		dirty, cov          string
		hangs               bool
		result              lang.Result
		cause               string
		runs                []string
	}{
		{"affected test passes", "calc.go", swap, none, covMap, false, lang.Green, "", []string{"dirty", "map"}},
		{"affected test fails", "calc.go", sub, none, failed, false, lang.Red, "", []string{"dirty", "map"}},
		{"map run times out", "calc.go", swap, none, covMap, true, lang.Amber, "timeout", []string{"dirty"}},
		{"build fails", "calc.go", broke, broken, covMap, false, lang.Amber, "compile-error", []string{"dirty"}},
		{"dirty tests red", "calc.go", sub, red, covMap, false, lang.Red, "", []string{"dirty"}},
		{"no affected test", "zero.go", "package calc\n\nfunc Zero() int { return 1 }\n", none, covMap, false, lang.Green, "", []string{"dirty"}},
		{"affected tests gone, the same test elsewhere ran", "calc.go", swap, none, other, false, lang.Green, "", []string{"dirty", "map", "all"}},
		{"affected tests gone, another test ran", "calc.go", swap, none, sibling, false, lang.Green, "", []string{"dirty", "map", "all"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := project(t)
			if s, problem := Before(canned{dirty: none, all: green, cov: covMap, log: log}, config(), root); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %v %q", s.Result, problem)
			}
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}
			var l lang.Language = canned{dirty: c.dirty, all: green, cov: c.cov, log: log}
			conf := config()
			if c.hangs {
				l, conf.Until = slow{canned{dirty: c.dirty, log: log}}, time.Now().Add(time.Second) // the check's deadline kills it, not the watchdog grace
			}

			s, problem := AfterGreen(l, conf, root, map[string]string{c.file: c.content})

			if got := runs(t, log); problem != "" || s.Result != c.result || s.Cause != c.cause || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q %q, runs %v; want %v %q, runs %v", s.Result, s.Cause, problem, got, c.result, c.cause, c.runs)
			}
		})
	}
}

// A coverage run that fails, or no shadow copy to run in, is a problem,
// never a result; without a shadow copy no test runs.
func TestAfterGreenProblems(t *testing.T) {
	for name, c := range map[string]struct {
		setup func(t *testing.T)
		runs  []string
	}{
		"map run fails":  {func(*testing.T) {}, []string{"dirty", "map"}},
		"no shadow copy": {func(t *testing.T) { t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone")) }, nil},
	} {
		t.Run(name, func(t *testing.T) {
			root, log := project(t)
			if _, problem := Before(canned{dirty: none, all: green, cov: covMap, log: log}, config(), root); problem != "" {
				t.Fatal(problem)
			}
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}
			c.setup(t)

			_, problem := AfterGreen(canned{dirty: none, cov: "not a map", log: log}, config(), root, map[string]string{"calc.go": swap})

			if got := runs(t, log); problem == "" || !slices.Equal(got, c.runs) {
				t.Errorf("problem %q, runs %v; want a problem, runs %v", problem, got, c.runs)
			}
		})
	}
}
