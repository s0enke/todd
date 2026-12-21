package mutation

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// countedIDs is passTwoUnits that counts its test id reads in n.
type countedIDs struct {
	passTwoUnits
	n *int
}

func (k countedIDs) TestIDs(pkg, testOnly []lang.Shape) map[string]string {
	*k.n++
	return k.passTwoUnits.TestIDs(pkg, testOnly)
}

// Test ids cost a parse of the package's tests: without an outcome store
// there is no detection map to read them for, and with one, a package's
// are read once for all its units.
func TestDetectedInReadsTestIDsOncePerPackage(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\ntest_more() {\n\tadd 1 1\n}\n",
	})
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	ran := []lang.Block{{File: "calc.toy", From: 1, To: 3}}
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Ran: ran}, {Package: ".", Test: "test_more", Ran: ran}}, Packages: map[string]string{".": "."}}
	for _, tc := range []struct {
		name  string
		store bool
		want  int
	}{
		{"no outcome store", false, 0},
		{"an outcome store", true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := 0
			k := countedIDs{passTwoUnits{log: filepath.Join(t.TempDir(), "runs.log")}, &n}
			c := runner.LoadConfig()
			c.Cache = t.TempDir()
			if tc.store {
				c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
			}

			if _, _, problem := DetectedIn(base.Kept, git.Adapter{}, k, c, root, map[string]string{}, []lang.Mutant{m}, cov); problem != "" {
				t.Fatal(problem)
			}

			if n != tc.want {
				t.Errorf("read test ids %d times, want %d", n, tc.want)
			}
		})
	}
}
