package todd_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test add after a change to a linked function that the tests could not call
// runs no stored mutant again (#2069): the detection map keys the answers on
// the functions that they could call. After a change to one that they could
// call, the mutants run again. The exec prefix logs each mutation run.
func TestTestAddAfterAChangeThatNoTestCouldCallRunsNoMutant(t *testing.T) {
	t.Parallel()
	const (
		minus = "minus() {\n\techo $(($1 - $2))\n}\n"
		spare = "spare() {\n\techo 1\n}\n"
		tests = ". ./calc/calc.toy\n. ./lib/lib.toy\ntest_runs() {\n\tsub 3 2 > /dev/null\n}\n"
	)
	for _, tc := range []struct {
		name, lib string
		runs      bool
	}{
		{"could not call", minus + "spare() {\n\techo 2\n}\n", false},
		{"could call", "minus() {\n\techo $((0 - $2 + $1))\n}\n" + spare, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t, map[string]string{
				"calc/calc.toy":      "sub() {\n\tminus $1 $2\n}\n",
				"calc/calc_test.toy": tests,
				"lib/lib.toy":        minus + spare,
			})
			t.Cleanup(func() { cachedir.Drop(dir) }) // the maps are in the user's cache: a parallel test cannot set HOME
			log := filepath.Join(t.TempDir(), "mutated.log")
			prefix := filepath.Join(t.TempDir(), "prefix.sh")
			write(t, prefix, "#!/bin/sh\n[ \"$7\" = .todd-toy-mutation ] && echo \"tests=$6\" >> "+log+"\nexec \"$@\"\n")
			if err := os.Chmod(prefix, 0o755); err != nil {
				t.Fatal(err)
			}
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s", "TODD_EXEC=" + prefix})
			c.Cache = t.TempDir()
			add := func() (ran bool) {
				t.Helper()
				v := check.Check(runwire.Broker, runwire.Kept, gitAdapter, storedToy{}, c, dir, "calc/calc_test.toy", tests+"test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n")
				if v.Verdict != "allow" {
					t.Fatalf("got %s %s (%s), want allow", v.Verdict, v.Cause, v.Reason)
				}
				_, err := os.Stat(log)
				return err == nil
			}

			if !add() {
				t.Fatal("the first check ran no mutant, so the test shows nothing")
			}
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(dir, "lib/lib.toy"), tc.lib)
			if ran := add(); ran != tc.runs {
				t.Errorf("mutants ran again: %v, want %v", ran, tc.runs)
			}
		})
	}
}
