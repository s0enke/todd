package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// A run of units starts unless the check's deadline has passed (#330):
// without a deadline or before it, the tests run; past it, the run is a
// problem.
func TestUnitsRunDeadline(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	units := []lang.Unit{{Package: "example.com/calc", Test: "TestAdd"}}
	for name, c := range map[string]struct {
		until time.Time
		ran   bool
	}{
		"no deadline": {time.Time{}, true},
		"before it":   {time.Now().Add(time.Hour), true},
		"past it":     {time.Now().Add(-time.Second), false},
	} {
		cfg := LoadConfig()
		cfg.TestTimeout, cfg.Until = 60*time.Second, c.until

		r, _, _, problem := UnitsRun(golang.Go{}, cfg, root, nil, units)

		if ran := r == lang.Green && problem == ""; ran != c.ran {
			t.Errorf("%s: result %v, problem %q; want a run: %v", name, r, problem, c.ran)
		}
	}
}
