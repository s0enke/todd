package result

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit on a green tree whose coverage run fails gives way to
// the plain run of its tests, as on red (#990, #1023): one that says a
// package does not build is amber, with that package as an unbuilt unit;
// any other failure stays a problem.
func TestAfterGreenCoverageBuildFails(t *testing.T) {
	for _, c := range []struct {
		name, units string
		result      lang.Result
		cause       string
		want        map[lang.UnitID]bool
		problem     bool
	}{
		{"a test no longer builds", "build-failed calc_test.toy\n", lang.Amber, "compile-error", map[lang.UnitID]bool{{".", ""}: false}, false},
		{"the plain run builds", toyGreen, 0, "", nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %v %q", s.Result, problem)
			}

			s, problem := AfterGreen(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, units: c.units, cov: toyNoMap, log: log}, config(), root, map[string]string{"calc.toy": toySub})

			if (problem != "") != c.problem || !c.problem && (s.Result != c.result || s.Cause != c.cause || !maps.Equal(s.Units, c.want)) {
				t.Errorf("got %v %q %v %q, want %v %q %v, a problem: %v", s.Result, s.Cause, s.Units, problem, c.result, c.cause, c.want, c.problem)
			}
		})
	}
}
