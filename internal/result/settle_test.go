package result

import (
	"os"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// settle reports a unit's plain result, not its coverage-run result (#118): a
// unit that fails under coverage but passes when re-run plainly is reported
// passed, and the run is green. A unit that fails both ways stays failed.
func TestSettleRerunsFailedPlainly(t *testing.T) {
	for _, c := range []struct {
		name   string
		ran    []lang.Unit
		rerun  string
		result lang.Result
		passed bool
	}{
		{"fails under coverage, passes plainly", []lang.Unit{{Package: ".", Test: "test_neg", Failed: true}}, "pass test_neg\n", lang.Green, true},
		{"fails both ways stays failed", []lang.Unit{{Package: ".", Test: "test_bad", Failed: true}}, "fail test_bad\n", lang.Red, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			files := map[string]string{"calc.toy": toySub}
			shadow, problem := runner.ShadowWith(toddignore.VCS, root, files)
			if problem != "" {
				t.Fatal(problem)
			}
			defer func() { _ = os.RemoveAll(shadow) }()
			l := toyCanned{units: c.rerun, log: log}

			r, _, results, problem := settle(toddignore.VCS, l, config(), root, files, shadow, c.ran)

			key := lang.UnitID{c.ran[0].Package, c.ran[0].Test}
			if problem != "" || r != c.result || results[key] != c.passed {
				t.Errorf("got %v %q, results[%v]=%v; want %v, passed %v", r, problem, key, results[key], c.result, c.passed)
			}
		})
	}
}
