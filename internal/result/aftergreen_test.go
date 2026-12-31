package result

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit on a green tree runs the dirty tests, then one
// coverage run of the affected units for both the result and the map
// (Q91, #548): no batched run of them. A failed unit is red, a run killed
// at the test timeout amber, a failed build ends it, red dirty tests stay
// red (#1890), no affected test is green, and affected tests that are all
// gone run every test, as State does.
func TestAfterGreen(t *testing.T) {
	failed := "fail test_add\n"
	other := "pass test_add other\n"
	sibling := "pass test_other\n"
	for _, c := range []struct {
		name, file, content string
		dirty, cov, units   string
		hangs               bool
		result              lang.Result
		cause               string
		runs                []string
	}{
		{"affected test passes", "calc.toy", toySwap, toyNone, toyCovMap, "", false, lang.Green, "", []string{"dirty", "map"}},
		{"affected test fails", "calc.toy", toySub, toyNone, failed, failed, false, lang.Red, "", []string{"dirty", "map", "units"}},
		{"map run times out", "calc.toy", toySwap, toyNone, toyCovMap, "", true, lang.Amber, "timeout", []string{"dirty"}},
		{"build fails", "calc.toy", toyBroke, toyBroken, toyCovMap, "", false, lang.Amber, "compile-error", []string{"dirty"}},
		{"dirty tests red", "calc.toy", toySub, toyRed, toyCovMap, "", false, lang.Red, "", []string{"dirty", "map"}},
		{"no affected test", "zero.toy", "zero() {\n\techo 1\n}\n", toyNone, toyCovMap, "", false, lang.Green, "", []string{"dirty"}},
		{"affected tests gone, the same test elsewhere ran", "calc.toy", toySwap, toyNone, other, "", false, lang.Green, "", []string{"dirty", "map", "all"}},
		{"affected tests gone, another test ran", "calc.toy", toySwap, toyNone, sibling, "", false, lang.Green, "", []string{"dirty", "map", "all"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %v %q", s.Result, problem)
			}
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}
			var l lang.Language = toyCanned{dirty: c.dirty, all: toyGreen, cov: c.cov, units: c.units, log: log}
			conf := config()
			if c.hangs {
				// Only the map run times out, and always after the dirty run (#817).
				mapping := new(bool)
				l = toyMapTimesOut{toyCanned{dirty: c.dirty, log: log}, mapping}
				conf.After = func(d time.Duration) <-chan time.Time {
					if !*mapping {
						return time.After(d)
					}
					fired := make(chan time.Time)
					close(fired)
					return fired
				}
			}

			s, problem := AfterGreen(runwire.Kept, git.Adapter{}, l, conf, root, map[string]string{c.file: c.content})

			if got := testRuns(t, log); problem != "" || s.Result != c.result || s.Cause != c.cause || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q %q, runs %v; want %v %q, runs %v", s.Result, s.Cause, problem, got, c.result, c.cause, c.runs)
			}
		})
	}
}

// A coverage run that fails, unless its plain run says a build failed
// (#1023), or no shadow copy to run in, is a problem, never a result;
// without a shadow copy no test runs.
func TestAfterGreenProblems(t *testing.T) {
	for name, c := range map[string]struct {
		setup func(t *testing.T)
		runs  []string
	}{
		"map run fails":  {func(*testing.T) {}, []string{"dirty", "deps", "map", "units"}},
		"no shadow copy": {func(t *testing.T) { t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone")) }, nil},
	} {
		t.Run(name, func(t *testing.T) {
			root, log := toyProject(t)
			if _, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" {
				t.Fatal(problem)
			}
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}
			c.setup(t)

			_, problem := AfterGreen(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, cov: toyNoMap, log: log}, config(), root, map[string]string{"calc.toy": toySwap})

			if got := runs(t, log); problem == "" || !slices.Equal(got, c.runs) {
				t.Errorf("problem %q, runs %v; want a problem, runs %v", problem, got, c.runs)
			}
		})
	}
}

// toyMapTimesOut is toyCanned whose coverage map run never ends by
// itself: its Units marks that the map run starts, so a test's limit timer
// can fire on that event rather than on the wall clock (#817).
type toyMapTimesOut struct {
	toyCanned
	mapping *bool
}

func (k toyMapTimesOut) Units(time.Duration, []lang.Unit) *lang.Analysis {
	*k.mapping = true
	return &lang.Analysis{Argv: []string{"sleep", "30"}}
}
