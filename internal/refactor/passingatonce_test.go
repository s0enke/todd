package refactor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// timedToy is toy that reports its one package's time, so a units run
// logs its "package time" line.
type timedToy struct{ toy.Toy }

func (timedToy) PackageTimes([]byte) map[string]lang.PackageTime {
	return map[string]lang.PackageTime{".": {Passed: true}}
}

// A failed unit that several mutants share runs plainly as one unit: its
// map time counts once in the run's expected time (roborev 1438, Q83).
func TestPassingAtRunsSharedUnitOnce(t *testing.T) {
	tree := passingAtTree(t, "test_a() {\n\t:\n}\n")
	log := filepath.Join(t.TempDir(), "metrics.jsonl")
	u := lang.Unit{Package: ".", Test: "test_a", Failed: true, Elapsed: 100 * time.Millisecond}
	m1, m2 := lang.Mutant{ID: "m1"}, lang.Mutant{ID: "m2"}
	units := map[lang.Mutant][]lang.Unit{m1: {u}, m2: {u}}

	_, _, problem := passingAt(timedToy{}, headConfig().LogTo(log), tree, []lang.Mutant{m1, m2}, []lang.Mutant{m1, m2}, units)

	got, _ := os.ReadFile(log)
	if problem != "" || !strings.Contains(string(got), `"expected_ms":100,`) {
		t.Errorf("problem %q, log:\n%s\nwant expected_ms 100", problem, got)
	}
}
