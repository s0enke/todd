package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

const (
	offSub         = "sub() {\n\techo $(($1 - $2))\n}\n"
	offWeakAdd     = ". ./calc.toy\ntest_add() {\n\tadd 2 3 >/dev/null\n}\n" // runs add and checks nothing
	offNotWeakened = "mutants off: not checked if this edit weakens a test"
	offNotAdded    = "mutants off: not checked if the new test detects anything new"
)

// With TODD_MUTANTS=off a check of a test edit runs no mutant and does not
// list any (#2261): the tests and the coverage judge the edit, an allowed green
// one moves the last green, and the reason says what todd did not check. With
// on, the mutants judge it too.
func TestTestEditWithMutantsOnAndOff(t *testing.T) {
	for _, tc := range []struct {
		name            string
		tests           string // at the last green, with the production code add and sub
		calcNow, testsN string // on disk before the edit, if not those of the last green
		edit            string
		on, off         string // the verdict, the cause and the tests after the edit
		reason          string // with off
	}{
		{"a changed test loses its assertion", offTestAdd, "", "", offWeakAdd, "deny test-weakened ", "allow refactor green", offNotWeakened},
		{"a deleted test", offTestAdd + offTestSub, "", "", offTestAdd, "deny test-weakened ", "allow refactor green", offNotWeakened},
		{"an added test that detects more", offTestAdd, "", "", offTestAdd + offTestSub, "allow test-added green", "allow refactor green", offNotAdded},
		{"an added test that detects no more", offTestAdd, "", "", offTestAdd + "test_again() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n", "allow test-redundant green", "allow refactor green", offNotAdded},
		{"a test edit that ends red", offTestAdd, "", "", offWeakAdd + "test_red() {\n\tfalse\n}\n", "deny test-weakened ", "allow red red", ""},
		{"against the last green, from red", offTestAdd + offTestSub, "", offTestAdd + "test_sub() {\n\t[ \"$(sub 5 3)\" = 9 ]\n}\n", offTestAdd, "deny test-weakened ", "allow refactor green", offNotWeakened},
		{"a test file changed since the last green", offTestAdd + offTestSub, "", offTestAdd, offTestAdd + "# add only\nx=1\n", "deny test-weakened ", "allow refactor green", offNotWeakened},
		{"back to the tests of the last green", offTestAdd + offTestSub, offAdd + "sub() {\n\tx=$1\n\techo $(($1 - $2))\n}\n", offTestAdd + "test_sub() {\n\t[ \"$(sub 5 3)\" = 9 ]\n}\n", offTestAdd + offTestSub, "allow committed-content ", "allow red green", offNotWeakened}, // on: the gate denies the content of HEAD (#1575)
	} {
		for mutants, want := range map[string]string{"on": tc.on, "off": tc.off} {
			t.Run(tc.name+"/"+mutants, func(t *testing.T) {
				c := mutantsConfig(t, mutants)
				root := greenAt(t, map[string]string{"calc.toy": offAdd + offSub, "calc_test.toy": tc.tests})
				if tc.calcNow != "" {
					fixture.WriteFile(t, filepath.Join(root, "calc.toy"), tc.calcNow)
				}
				if tc.testsN != "" {
					fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tc.testsN)
				}
				markSeen(t, git.Adapter{}, toy.Toy{}, root)

				v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", tc.edit)

				if got := v.Verdict + " " + v.Cause + " " + v.After; got != want {
					t.Errorf("got %s (%s), want %s", got, v.Reason, want)
				}
				if mutants == "off" && v.Reason != tc.reason {
					t.Errorf("got the reason %q, want %q", v.Reason, tc.reason)
				}
				mutantsRanOnlyWithOn(t, c, mutants)
				r, _ := base.Load(root)
				if moved := r.Contents[r.Files["calc_test.toy"]] == tc.edit; mutants == "off" && moved != (v.After == "green") {
					t.Errorf("after %s: the last green has the edit: %v", v.After, moved)
				}
			})
		}
	}
}

// mutantsRanOnlyWithOn checks in the metrics that a check ran mutants with on,
// and neither ran nor listed one with off.
func mutantsRanOnlyWithOn(t *testing.T, c runner.Config, mutants string) {
	if ran := mutantRuns(t, c); ran != (mutants == "on") {
		t.Errorf("got mutant runs %v, want %v", ran, !ran)
	}
	if n := listings(t, c.Metrics); mutants == "off" && n != 0 {
		t.Errorf("got %d mutant listings, want none", n)
	}
}
