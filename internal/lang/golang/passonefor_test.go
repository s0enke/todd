package golang

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
	"github.com/s0enke/todd/internal/runner"
)

// PassOneFor builds the pass-one helper from a lang.PassOneRun (#1118): every
// plan entry gets the run's tests and limit, with the -run patterns todd's
// units run of those tests takes (#1148); a run without tests keeps all the
// package's tests, with no patterns. The limit is the run's alone, never one
// derived from T0 (#1135).
func TestPassOneFor(t *testing.T) {
	listing := []byte(`{"killed":[` +
		`{"ID":"m1","Diff":"d1","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":3,"MutatorName":"arithmetic/base"}},` +
		`{"ID":"m2","Diff":"d2","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":5,"MutatorName":"numbers/incrementer"}}` +
		`]}`)
	mutants := []lang.Mutant{
		{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", Diff: "d1", ID: "m1"},
		{File: "calc/calc.go", Line: 5, Mutator: "numbers/incrementer", Diff: "d2", ID: "m2"},
	}
	for _, c := range []struct {
		name      string
		run       lang.PassOneRun
		wantTests [][]string
		wantLimit time.Duration
		wantRuns  []string
	}{
		{"a selection", lang.PassOneRun{Listing: listing, T0: 2 * time.Second, Checked: true, Tests: []string{"TestX"}, Limit: 5 * time.Second}, [][]string{{"TestX"}, {"TestX"}}, 5 * time.Second, []string{"^(TestX)$"}},
		{"no selection", lang.PassOneRun{Listing: listing, T0: 2 * time.Second, Checked: true, Limit: runner.Limit(9 * time.Second)}, [][]string{nil, nil}, runner.Limit(9 * time.Second), nil},
		{"no limit", lang.PassOneRun{Listing: listing, T0: 2 * time.Second, Checked: true}, [][]string{nil, nil}, 0, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			fm := Go{}.PassOneFor(c.run).(filesMutator).MutationFiles("calc", nil)
			planned := passoneplan.Plan(mutants, c.wantTests, c.wantLimit)
			for i := range planned {
				planned[i].Runs = c.wantRuns
			}
			wantPlan, _ := json.Marshal(planned)
			if !bytes.Equal(fm[".todd-passone/plan.json"], wantPlan) {
				t.Errorf("plan.json = %s; want %s", fm[".todd-passone/plan.json"], wantPlan)
			}
		})
	}
}
