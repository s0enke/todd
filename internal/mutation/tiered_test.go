package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// tiered is toy whose units runs fail each unit named fail_*, pass the
// others and log the units each run ran.
type tiered struct {
	toy.Toy
	log string
}

func (k tiered) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	script := `log=$1; shift; names=
for t; do a=pass; case $t in fail_*) a=fail;; esac; names=$names+$t; echo "$a $t"; done
echo "units$names" >> "$log"`
	argv := []string{"sh", "-c", script, "sh", k.log}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

// TestCommand logs a run of all tests, which passes.
func (k tiered) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", `echo "pass all"; echo all >> "$1"`, "sh", k.log}
}

// Pass two runs a mutant's units in packages whose units take under 30 s
// by the map first (#1291): the units of a slower package run only when
// those leave the mutant alive.
func TestRunMutantRunsSlowPackagesLast(t *testing.T) {
	files := map[string]string{"calc.toy": "sub() {\n\techo $(($1 - $2))\n}\n"}
	root := fixture.Committed(t, files)
	m := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 - $2))\n+:\n"}
	unit := func(pkg, test string, took time.Duration) lang.Unit {
		return lang.Unit{Package: pkg, Test: test, Elapsed: took}
	}
	for _, c := range []struct {
		name     string
		units    []lang.Unit
		runs     []string
		survived bool
	}{
		{"a fast unit detects it", []lang.Unit{unit("slow", "test_slow", 40*time.Second), unit("fast", "fail_fast", time.Second)}, []string{"units+fail_fast"}, false},
		{"the slow units detect it next", []lang.Unit{unit("slow", "fail_slow", 40*time.Second), unit("fast", "test_fast", time.Second)}, []string{"units+test_fast", "units+fail_slow"}, false},
		{"it survives both", []lang.Unit{unit("slow", "test_slow", 40*time.Second), unit("fast", "test_fast", time.Second)}, []string{"units+test_fast", "units+test_slow"}, true},
		{"30 s is slow", []lang.Unit{unit("edge", "fail_edge", 30*time.Second), unit("fast", "test_fast", time.Second)}, []string{"units+test_fast", "units+fail_edge"}, false},
		{"just under 30 s is fast", []lang.Unit{unit("slow", "fail_slow", 40*time.Second), unit("edge", "test_edge", 29500*time.Millisecond)}, []string{"units+test_edge", "units+fail_slow"}, false},
		{"a package's units add up", []lang.Unit{unit("slow", "test_a", 20*time.Second), unit("fast", "test_fast", time.Second), unit("slow", "test_b", 20*time.Second)}, []string{"units+test_fast", "units+test_a+test_b"}, true},
		{"all fast: one run", []lang.Unit{unit("a", "test_a", time.Second), unit("b", "fail_b", time.Second)}, []string{"units+test_a+fail_b"}, false},
		{"all fast, it survives: one run", []lang.Unit{unit("a", "test_a", time.Second)}, []string{"units+test_a"}, true},
		{"all slow: one run", []lang.Unit{unit("slow", "test_slow", 40*time.Second)}, []string{"units+test_slow"}, true},
	} {
		k := tiered{log: filepath.Join(t.TempDir(), "runs.log")}
		p := covcache.PlanAgainst(c.units, lang.UnitID{})

		survived, _, problem := runMutant(toddignore.VCS, k, runner.ConfigFrom(nil), root, files, m, p, p)

		if got := runLines(t, k.log); survived != c.survived || problem != "" || !slices.Equal(got, c.runs) {
			t.Errorf("%s: survived %v, runs %v, problem %q; want %v, %v", c.name, survived, got, problem, c.survived, c.runs)
		}
	}
}
