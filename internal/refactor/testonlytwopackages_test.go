package refactor

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// toyHelpedAtOnce is toyHelped as a lang.Resolver, so pass one runs two
// packages at once (#1427). None of its mutants needs a rerun.
type toyHelpedAtOnce struct{ toyHelped }

func (toyHelpedAtOnce) ParseUnconfirmed([]byte) ([]lang.Mutant, error) { return nil, nil }

func (toyHelpedAtOnce) Planned(argv []string, _ lang.MutationRun) []string { return argv }

func (toyHelpedAtOnce) Rerun(argv []string, _ string) []string { return argv }

func (toyHelpedAtOnce) Resolve(report []byte, _ map[string][]byte) ([]byte, error) {
	return report, nil
}

// A test edit in a package without production code that runs two packages
// takes both through pass one, in one run each (#2102). The selection maps the
// edited tree once, and no run of a package maps it again.
func TestOfTestOnlyPackageTakesTwoPackagesThroughPassOne(t *testing.T) {
	own := func(name string) string {
		return ". ./" + name + "/" + name + ".toy\ntest_" + name + "() {\n\t[ \"$(add_" + name + " 2 3)\" = 5 ]\n}\n"
	}
	both := func(x, sum string) string {
		return ". ./a/a.toy\n. ./b/b.toy\ntest_both() {\n\t[ \"$(add_a " + x + " 3)\" = " + sum + " ] && [ \"$(add_b " + x + " 3)\" = " + sum + " ]\n}\n"
	}
	for name, tc := range map[string]struct {
		own  bool
		runs []string
	}{
		"with tests of their own":    {true, []string{"a helper", "b helper"}},
		"without tests of their own": {false, []string{"a listing", "b listing"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{
				"a/a.toy":           "add_a() {\n\techo $(($1 + $2))\n}\n",
				"b/b.toy":           "add_b() {\n\techo $(($1 + $2))\n}\n",
				"e2e/both_test.toy": both("2", "5"),
			}
			if tc.own {
				files["a/a_test.toy"], files["b/b_test.toy"] = own("a"), own("b")
			}
			root := fixture.Committed(t, files)
			c := headConfig()
			c.PassOne, c.Metrics = true, filepath.Join(t.TempDir(), "metrics.jsonl")

			got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, toyHelpedAtOnce{}, c, root, "e2e/both_test.toy", both("4", "7"), judge.State{Result: lang.Green}, nil)

			if got.Verdict != "allow" || got.Cause != "refactor" {
				t.Errorf("got %+v, want allow refactor", got)
			}
			var runs []string
			for _, r := range helpedLines(t, c.Metrics, "pass 1 run") {
				runs = append(runs, fmt.Sprint(r["package"], " ", r["path"]))
			}
			slices.Sort(runs)
			if !slices.Equal(runs, tc.runs) {
				t.Errorf("pass 1 runs %q, want %q", runs, tc.runs)
			}
			var mapped []string // the tree before the edit in full, then what the edit made stale
			for _, m := range helpedLines(t, c.Metrics, "coverage map") {
				mapped = append(mapped, fmt.Sprint(m["cached"]))
			}
			if want := []string{"full", "stale"}; !slices.Equal(mapped, want) {
				t.Errorf("map runs %q, want %q", mapped, want)
			}
		})
	}
}
