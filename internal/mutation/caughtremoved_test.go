package mutation

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// removedPassOne is caughtPassOne whose reports name m2 as removed by the
// type check (#1169).
type removedPassOne struct{ caughtPassOne }

func (removedPassOne) PassOneStats([]byte) lang.PassOneStats {
	return lang.PassOneStats{TypeCheckRemoved: 1, TypeCheckRemovedMutants: []lang.PassOneRemoved{{File: "calc.toy", Line: 2, Mutator: "statement/remove", ID: "m2"}}}
}

// A mutant pass one's type check removed does not compile, so Caught counts
// it caught without its own run (#1169): m2's own run against test_weak would
// survive. m1 after it is still decided by the report. The "pass 1 caught"
// line counts m2 as removed, not as a fallback.
func TestCaughtInTypeCheckRemoved(t *testing.T) {
	root := caughtInRoot(t)
	weak := []lang.Unit{{Package: ".", Test: "test_weak"}}
	c := runner.LoadConfig()
	c.PassOne = true
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	got, problem := Caught(toddignore.VCS, removedPassOne{newCaughtPassOne("printf 'k m1\\n' > report")}, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m2"), caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit { return weak })

	if problem != "" || !slices.Equal(got, []bool{true, true}) {
		t.Errorf("caught %v, problem %q; want [true true], m2 caught as removed", got, problem)
	}
	lines := metricsNamed(t, c.Metrics, "pass 1 caught")
	if len(lines) != 1 {
		t.Fatalf("%d pass 1 caught lines; want 1", len(lines))
	}
	if l := lines[0]; l["killed"] != 1.0 || l["survived"] != 0.0 || l["removed"] != 1.0 || l["fallback"] != 0.0 {
		t.Errorf("line %v; want 1 killed, 0 survived, 1 removed, 0 fallback", l)
	}
}
