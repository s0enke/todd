package runwire

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// coverPrinted is toy with a toolchain fingerprint.
type coverPrinted struct{ toy.Toy }

func (coverPrinted) Fingerprint() []string { return []string{"echo", "cover toolchain"} }

// A cached map built with the toolchain that builds the next one stands;
// one built with another is rebuilt (#967).
func TestCoverageRunToolchain(t *testing.T) {
	for _, tc := range []struct {
		name, saved string
		runs        bool
	}{
		{"the same toolchain", runner.MapEnvironment(coverPrinted{}, runner.LoadConfig(), t.TempDir()), false},
		{"another toolchain", "old\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
			})
			l, c := coverPrinted{}, runner.LoadConfig()
			if _, _, problem := CoverageMap(git.Adapter{}, l, c, root, nil); problem != "" {
				t.Fatal(problem)
			}
			saved, _ := runner.Kept.Latest(root)
			saved.Tree.Environment = tc.saved
			if err := runner.Kept.Save(root, saved); err != nil {
				t.Fatal(err)
			}

			_, ran, _, problem := coverageRun(git.Adapter{}, l, c, root, nil, nil, false)

			if (len(ran) > 0) != tc.runs || problem != "" {
				t.Errorf("ran %v, problem %q; want units run: %v", ran, problem, tc.runs)
			}
		})
	}
}
