package golang

import (
	"bytes"
	"encoding/json"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
)

// PassOne's mutator runs todd's embedded helper from the shadow root and reads
// the report the helper writes there (#1090).
func TestPassOneMutation(t *testing.T) {
	argv, report := Go{}.PassOne(nil, 0, "", nil, false).Mutation("calc", nil)

	wantArgv := []string{"go", "run", "./.todd-passone/main.go"}
	if !slices.Equal(argv, wantArgv) || report != ".todd-passone/report.json" {
		t.Errorf("Mutation = %v, %q; want %v, %q", argv, report, wantArgv, ".todd-passone/report.json")
	}
}

// MutationFiles writes the helper and its inputs into the shadow (#1090): the
// embedded helper, config with the package and checked, the run plan at t0's
// limit, and the listing's entries carried verbatim.
func TestPassOneFiles(t *testing.T) {
	listing := []byte(`{"killed":[` +
		`{"ID":"m1","Diff":"d1","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":3,"MutatorName":"arithmetic/base"}},` +
		`{"ID":"m2","Diff":"d2","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":5,"MutatorName":"numbers/incrementer"}}` +
		`]}`)
	t0 := 2 * time.Second

	fm := Go{}.PassOne(listing, t0, "", nil, true).(filesMutator).MutationFiles("calc", nil)

	var cfg struct {
		Pkg     string
		Workers int
		Checked bool
	}
	if err := json.Unmarshal(fm[".todd-passone/config.json"], &cfg); err != nil {
		t.Fatalf("config.json %q: %v", fm[".todd-passone/config.json"], err)
	}
	if cfg.Pkg != "calc" || cfg.Workers != runtime.GOMAXPROCS(0) || !cfg.Checked {
		t.Errorf("config.json = %+v; want calc, %d workers, checked", cfg, runtime.GOMAXPROCS(0))
	}

	mutants := []lang.Mutant{
		{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", Diff: "d1", ID: "m1"},
		{File: "calc/calc.go", Line: 5, Mutator: "numbers/incrementer", Diff: "d2", ID: "m2"},
	}
	wantPlan, _ := json.Marshal(mutation.Plan(mutants, nil, t0))
	if !bytes.Equal(fm[".todd-passone/plan.json"], wantPlan) {
		t.Errorf("plan.json = %s; want %s", fm[".todd-passone/plan.json"], wantPlan)
	}

	var entries []struct{ ID string }
	if err := json.Unmarshal(fm[".todd-passone/listing.json"], &entries); err != nil {
		t.Fatalf("listing.json %q: %v", fm[".todd-passone/listing.json"], err)
	}
	if len(entries) != 2 || entries[0].ID != "m1" || entries[1].ID != "m2" {
		t.Errorf("listing.json entries = %+v; want m1, m2 verbatim", entries)
	}

	if !bytes.Equal(fm[".todd-passone/main.go"], passOneHelper) {
		t.Error("main.go is not the embedded helper source")
	}
}

// filesMutator is the file-carrying part of a mutator (mutation.filesMutation),
// here so the test can reach MutationFiles on the adapter.
type filesMutator interface {
	MutationFiles(pkg string, funcs []string) map[string][]byte
}
