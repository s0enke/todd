package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// passOneMisses counts the functions that pass one did not find in the
// detection map, in the metrics file at path.
func passOneMisses(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	n := 0
	for d := json.NewDecoder(f); d.More(); {
		var rec struct{ Msg, Store string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "store miss" && rec.Store == "map pass one" {
			n++
		}
	}
	return n
}

// Pass one of a test add after a change to a linked function that the tests
// could not call finds each answer in the detection map, so it runs no stored
// mutant again (#2069): the answers are keyed on the functions that the tests
// could call. After a change to one that they could call, it finds none. What
// survives pass one still runs against the added test.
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
			c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s", "TODD_EXEC=" + os.Getenv("TODD_EXEC")})
			c.Cache = t.TempDir()
			add := func() (ran bool) {
				t.Helper()
				c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
				v := check.Check(runwire.Broker, runwire.Kept, gitAdapter, storedToy{}, c, dir, "calc/calc_test.toy", tests+"test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n")
				if v.Verdict != "allow" {
					t.Fatalf("got %s %s (%s), want allow", v.Verdict, v.Cause, v.Reason)
				}
				return passOneMisses(t, c.Metrics) > 0
			}

			if !add() {
				t.Fatal("the first check found each answer, so the test shows nothing")
			}
			write(t, filepath.Join(dir, "lib/lib.toy"), tc.lib)
			if ran := add(); ran != tc.runs {
				t.Errorf("mutants ran again: %v, want %v", ran, tc.runs)
			}
		})
	}
}
