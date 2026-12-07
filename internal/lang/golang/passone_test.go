package golang

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
	"github.com/s0enke/todd/internal/runner"
)

// PassOneReruns reads the helper report's rerun count, which todd logs per
// package (#1092). A report without the field — mutago's own, on the wrapper
// path — is zero.
func TestPassOneReruns(t *testing.T) {
	if got := (Go{}).PassOneReruns([]byte(`{"reruns":3,"killed":[]}`)); got != 3 {
		t.Errorf("PassOneReruns = %d, want 3", got)
	}
	if got := (Go{}).PassOneReruns([]byte(`{"killed":[]}`)); got != 0 {
		t.Errorf("PassOneReruns with no field = %d, want 0", got)
	}
}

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
	wantPlan, _ := json.Marshal(passoneplan.Plan(mutants, nil, runner.Limit(t0)))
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

// MutationFiles writes each mutant's overlay (#1090): its source with the
// mutant's diff applied, numbered in listing order, and the overlay JSON that
// points go's build at it by the package-relative source path.
func TestPassOneOverlays(t *testing.T) {
	listing := []byte(`{"killed":[` +
		`{"ID":"m1","Diff":"@@ -1 +1 @@\n-a\n+A\n","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":1,"MutatorName":"x"}},` +
		`{"ID":"m2","Diff":"@@ -2 +2 @@\n-b\n+B\n","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":2,"MutatorName":"y"}}` +
		`]}`)
	files := map[string]string{"calc/calc.go": "a\nb\nc\n"}

	fm := Go{}.PassOne(listing, 0, "", files, true).(filesMutator).MutationFiles("calc", nil)

	if got := string(fm[".todd-passone/overlays/1.go"]); got != "A\nb\nc\n" {
		t.Errorf("overlays/1.go = %q; want the first line mutated", got)
	}
	if got := string(fm[".todd-passone/overlays/2.go"]); got != "a\nB\nc\n" {
		t.Errorf("overlays/2.go = %q; want the second line mutated", got)
	}
	var ov struct{ Replace map[string]string }
	if err := json.Unmarshal(fm[".todd-passone/overlays/1.json"], &ov); err != nil {
		t.Fatalf("overlays/1.json %q: %v", fm[".todd-passone/overlays/1.json"], err)
	}
	if ov.Replace["calc/calc.go"] != ".todd-passone/overlays/1.go" {
		t.Errorf("overlays/1.json Replace = %v; want calc/calc.go -> overlays/1.go", ov.Replace)
	}
}

// For a mutant on a file the shadow's files map omits (a changed-file run
// mutates other files of the package too), the overlay's source comes from the
// project root, not the shadow (#1090, Q78).
func TestPassOneOverlaysFromRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "calc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "calc", "calc.go"), []byte("a\nb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	listing := []byte(`{"killed":[{"ID":"m1","Diff":"@@ -1 +1 @@\n-a\n+A\n","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":1,"MutatorName":"x"}}]}`)

	fm := Go{}.PassOne(listing, 0, root, nil, true).(filesMutator).MutationFiles("calc", nil)

	if got := string(fm[".todd-passone/overlays/1.go"]); got != "A\nb\n" {
		t.Errorf("overlays/1.go = %q; want the source read from root and mutated", got)
	}
}

// A mutant whose diff does not fit its source writes no overlay (#1090): the
// helper then finds it missing and errors the mutant, which todd reruns, rather
// than building an empty file that does not compile and drops the mutant. The
// loop goes on to the next mutant rather than stopping at the skipped one.
func TestPassOneOverlaySkipsUnappliableDiff(t *testing.T) {
	listing := []byte(`{"killed":[` +
		`{"ID":"m1","Diff":"@@ -5 +5 @@\n-x\n+Y\n","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":5,"MutatorName":"x"}},` +
		`{"ID":"m2","Diff":"@@ -1 +1 @@\n-a\n+A\n","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":1,"MutatorName":"y"}}` +
		`]}`)
	files := map[string]string{"calc/calc.go": "a\nb\n"}

	fm := Go{}.PassOne(listing, 0, "", files, true).(filesMutator).MutationFiles("calc", nil)

	if _, ok := fm[".todd-passone/overlays/1.go"]; ok {
		t.Error("overlays/1.go written for an unappliable diff; want it skipped so the helper errors the mutant")
	}
	if got := string(fm[".todd-passone/overlays/2.go"]); got != "A\nb\n" {
		t.Errorf("overlays/2.go = %q; want the loop to go on to m2 after skipping m1", got)
	}
}

// WithSelection runs each mutant against only the selected tests, each stopped
// after the selected limit (#1102, #497): every plan entry gets those tests and
// that limit, in place of all the package's tests at Q84's limit for t0.
func TestPassOneWithSelection(t *testing.T) {
	listing := []byte(`{"killed":[` +
		`{"ID":"m1","Diff":"d1","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":3,"MutatorName":"arithmetic/base"}},` +
		`{"ID":"m2","Diff":"d2","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":5,"MutatorName":"numbers/incrementer"}}` +
		`]}`)
	sel, ok := Go{}.PassOne(listing, 2*time.Second, "", nil, true).(interface {
		WithSelection(tests []string, limit time.Duration) lang.Language
	})
	if !ok {
		t.Fatal("the pass-one helper does not take a selection")
	}

	fm := sel.WithSelection([]string{"TestX"}, 5*time.Second).(filesMutator).MutationFiles("calc", nil)

	mutants := []lang.Mutant{
		{File: "calc/calc.go", Line: 3, Mutator: "arithmetic/base", Diff: "d1", ID: "m1"},
		{File: "calc/calc.go", Line: 5, Mutator: "numbers/incrementer", Diff: "d2", ID: "m2"},
	}
	wantPlan, _ := json.Marshal(passoneplan.Plan(mutants, [][]string{{"TestX"}, {"TestX"}}, 5*time.Second))
	if !bytes.Equal(fm[".todd-passone/plan.json"], wantPlan) {
		t.Errorf("plan.json = %s; want every entry against TestX at 5s", fm[".todd-passone/plan.json"])
	}
}

// filesMutator is the file-carrying part of a mutator (mutation.filesMutation),
// here so the test can reach MutationFiles on the adapter.
type filesMutator interface {
	MutationFiles(pkg string, funcs []string) map[string][]byte
}
