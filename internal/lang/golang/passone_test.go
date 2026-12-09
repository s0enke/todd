package golang

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
	"github.com/s0enke/todd/internal/runner"
)

// PassOneStats reads the helper report's per-package counts, which todd logs
// (#1092, #1118, #1119): a report without the fields — mutago's own, on the
// wrapper path — is the zero stats.
func TestPassOneStats(t *testing.T) {
	got := (Go{}).PassOneStats([]byte(`{"reruns":3,"ownBuilds":2,"wholeFallback":true,"typeCheckRemoved":4,"typeCheckMs":12,"typeCheckRemovedMutants":[{"Mutator":{"MutatorName":"statement/remove","OriginalFilePath":"calc/calc.go","OriginalStartLine":4},"ID":"x","Diff":"d"}],"killed":[]}`))
	want := lang.PassOneStats{
		Reruns: 3, OwnBuilds: 2, WholeFallback: true, TypeCheckRemoved: 4, TypeCheckMs: 12,
		TypeCheckRemovedMutants: []lang.PassOneRemoved{{File: "calc/calc.go", Line: 4, Mutator: "statement/remove", ID: "x"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PassOneStats = %+v, want %+v", got, want)
	}
	if got := (Go{}).PassOneStats([]byte(`{"killed":[]}`)); !reflect.DeepEqual(got, lang.PassOneStats{}) {
		t.Errorf("PassOneStats with no fields = %+v, want zero", got)
	}
}

// PassOneStats reads the type check's problem (#1119): a report whose
// typeCheckProblem is set reads it into the stats, so todd logs the error on the
// pass 1 stats line rather than the check removing none in silence.
func TestPassOneStatsProblem(t *testing.T) {
	got := (Go{}).PassOneStats([]byte(`{"typeCheckProblem":"todd: cannot type-check calc: boom","killed":[]}`))
	if got.TypeCheckProblem != "todd: cannot type-check calc: boom" {
		t.Errorf("TypeCheckProblem = %q; want the report's problem", got.TypeCheckProblem)
	}
}

// fingerprint folds every shipped helper file's content into the key, not only
// main.go's (#1118): a change to plan.go's content alone changes the
// fingerprint, so a report an older helper with a different plan.go wrote is
// not reused.
func TestFingerprintCoversEveryShippedFile(t *testing.T) {
	base := map[string][]byte{"main.go": {1}, "plan.go": {2}, "onebuild.go": {3}}
	changed := map[string][]byte{"main.go": {1}, "plan.go": {9}, "onebuild.go": {3}}
	if fingerprint(base) == fingerprint(changed) {
		t.Error("fingerprint ignored a change to plan.go's content")
	}
}

// PassOne's mutator runs todd's embedded helper from the shadow root and reads
// the report the helper writes there (#1090).
func TestPassOneMutation(t *testing.T) {
	argv, report := Go{}.PassOneFor(lang.PassOneRun{}).Mutation("calc", nil)

	wantArgv := []string{"go", "run", "./.todd-passone/main.go", "./.todd-passone/plan.go", "./.todd-passone/onebuild.go", "./.todd-passone/typecheck.go", "./.todd-passone/astdiff.go"}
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

	fm := Go{}.PassOneFor(lang.PassOneRun{Listing: listing, Checked: true, Limit: runner.Limit(t0)}).(filesMutator).MutationFiles("calc", nil)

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
	if !bytes.Equal(fm[".todd-passone/plan.go"], passOnePlan) {
		t.Error("plan.go is not the embedded helper source")
	}
	if !bytes.Equal(fm[".todd-passone/onebuild.go"], passOneOneBuild) {
		t.Error("onebuild.go is not the embedded helper source")
	}
	if !bytes.Equal(fm[".todd-passone/typecheck.go"], passOneTypeCheck) {
		t.Error("typecheck.go is not the embedded helper source")
	}
	if !bytes.Equal(fm[".todd-passone/astdiff.go"], passOneAstDiff) {
		t.Error("astdiff.go is not the embedded helper source")
	}
}

// MutationFiles writes each mutant's overlay (#1090): the mutated file core
// sends for it (#1137), numbered in listing order, and the overlay JSON that
// points go's build at it by the package-relative source path.
func TestPassOneOverlays(t *testing.T) {
	listing := []byte(`{"killed":[` +
		`{"ID":"m1","Diff":"@@ -1 +1 @@\n-a\n+A\n","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":1,"MutatorName":"x"}},` +
		`{"ID":"m2","Diff":"@@ -2 +2 @@\n-b\n+B\n","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":2,"MutatorName":"y"}}` +
		`]}`)
	mutated := map[string]string{"m1": "A\nb\nc\n", "m2": "a\nB\nc\n"}

	fm := Go{}.PassOneFor(lang.PassOneRun{Listing: listing, Mutated: mutated, Checked: true}).(filesMutator).MutationFiles("calc", nil)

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

	fm := Go{}.PassOneFor(lang.PassOneRun{Listing: listing, Root: root, Checked: true}).(filesMutator).MutationFiles("calc", nil)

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

	fm := Go{}.PassOneFor(lang.PassOneRun{Listing: listing, Files: files, Checked: true}).(filesMutator).MutationFiles("calc", nil)

	if _, ok := fm[".todd-passone/overlays/1.go"]; ok {
		t.Error("overlays/1.go written for an unappliable diff; want it skipped so the helper errors the mutant")
	}
	if got := string(fm[".todd-passone/overlays/2.go"]); got != "A\nb\n" {
		t.Errorf("overlays/2.go = %q; want the loop to go on to m2 after skipping m1", got)
	}
}

// filesMutator is the file-carrying part of a mutator (mutation.filesMutation),
// here so the test can reach MutationFiles on the adapter.
type filesMutator interface {
	MutationFiles(pkg string, funcs []string) map[string][]byte
}
