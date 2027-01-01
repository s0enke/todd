package refactor

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// An edit that only adds an import to a Go test file that was not at the
// last green names no test (#1193), so no mutant needs a passing test to
// detect it. TestLastGreenNewFileComparesDisk pins that the edit is read
// against the file on disk (#1186).
func TestLastGreenNewGoFileImportOnly(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const mod = "module calc\n\ngo 1.22\n"
	const calc = "package calc\n\nfunc Double(n int) int {\n\treturn n * 2\n}\n"
	const test = "package calc\n\nimport \"testing\"\n\nfunc TestDouble(t *testing.T) {\n\tif Double(2) != 4 {\n\t\tt.Fatal(\"double\")\n\t}\n}\n"
	const body = "\nfunc TestErr(t *testing.T) {\n\tif errors.New(\"e\") == nil {\n\t\tt.Fatal(\"nil\")\n\t}\n}\n"
	const before = "package calc\n\nimport (\n\t\"testing\"\n)\n" + body
	const after = "package calc\n\nimport (\n\t\"errors\"\n\t\"testing\"\n)\n" + body
	hash := func(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }
	files := map[string]string{"go.mod": mod, "calc.go": calc, "calc_test.go": test}
	root := fixture.Committed(t, files)
	record := base.Record{Files: map[string]string{}, Contents: map[string]string{}}
	for f, s := range files {
		record.Files[f], record.Contents[hash(s)] = hash(s), s
	}
	if err := base.Save(root, record); err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"calc.go": hash(calc), "calc_test.go": hash(test)}, Environment: runner.MapEnvironment(golang.Go{}, headConfig(), root)},
		Map: lang.CoverageMap{Packages: map[string]string{"calc": "."}, Units: []lang.Unit{
			{Package: "calc", Test: "TestDouble", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "new_test.go"), []byte(before), 0o644); err != nil {
		t.Fatal(err)
	}
	c := headConfig()
	none := func(cov lang.CoverageMap) lastGreenRun { // no unit passes after the edit
		return selectionRun{s: mutation.BoundSelection(testruntest.MapOf(cov), golang.Go{}, c, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{}}), vcs: git.Adapter{}, broker: runwire.Broker}
	}

	got := judge.OfLost(lostAtLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, golang.Go{}, c, root, "new_test.go", after, none))

	if got.Cause != "refactor" {
		t.Errorf("got %+v, want refactor", got)
	}
}
