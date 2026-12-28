package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// typeCheck checks each mutant in its own package (#1148): with the tested
// package use and the mutants in calc, the broken one is removed and the clean
// one stays, as when calc were the tested package.
func TestTypeCheckCrossPackage(t *testing.T) {
	orig := "package calc\n\nfunc F() int {\n\tc := 0\n\tc++\n\treturn c\n}\n"
	broken := "package calc\n\nfunc F() int {\n\tc := 0\n\tnope()\n\treturn c\n}\n"
	clean := "package calc\n\nfunc F() int {\n\tc := 0\n\tc--\n\treturn c\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/m\n\ngo 1.25\n",
		"calc/calc.go":                  orig,
		"use/use_test.go":               "package use\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/calc\"\n)\n\nfunc TestF(t *testing.T) {\n\tif calc.F() != 1 {\n\t\tt.Fatal(calc.F())\n\t}\n}\n",
		".todd-passone/overlays/1.go":   broken,
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   clean,
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
	})
	t.Chdir(root)

	removed, problem := typeCheck(root, "use", []mutant{{N: 1, ID: "a", Pkg: "calc"}, {N: 2, ID: "b", Pkg: "calc"}})

	if !removed[1] || removed[2] || problem != "" {
		t.Errorf("removed = %v, problem %q; want the broken mutant 1 only", removed, problem)
	}
}

// A mutant's test can sit in another package than the mutant (#1148): the
// plan names the test package (config Pkg "use") and each entry the mutant's
// own package ("calc"). One build of use, with calc's mutants switched in,
// decides both: overlay 1 flips the comparison TestPositive in use pins
// (killed), overlay 2 one no test reaches (escaped). Neither falls back to an
// own build.
func TestPassOneCrossPackage(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath") // path-independent build cache: fast on reruns
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":          "module example.com/m\n\ngo 1.24\n",
		"calc/calc.go":    "package calc\n\nfunc Positive(n int) bool { return n > 0 }\n\nfunc Big(n int) bool { return n > 100 }\n",
		"use/use_test.go": "package use\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/calc\"\n)\n\nfunc TestPositive(t *testing.T) {\n\tif calc.Positive(0) {\n\t\tt.Fatal(\"0 is not positive\")\n\t}\n}\n",
		// Two switchable comparisons in calc; use's test reaches only the first.
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Positive(n int) bool { return n >= 0 }\n\nfunc Big(n int) bool { return n > 100 }\n",
		".todd-passone/overlays/2.go":   "package calc\n\nfunc Positive(n int) bool { return n > 0 }\n\nfunc Big(n int) bool { return n >= 100 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
		".todd-passone/config.json":     `{"Pkg":"use","Workers":1}`,
		".todd-passone/plan.json":       `[{"n":1,"mutant":"m1","pkg":"calc","limit_ms":120000},{"n":2,"mutant":"m2","pkg":"calc","limit_ms":120000}]`,
		".todd-passone/listing.json":    `[{"ID":"m1","Diff":"d1"},{"ID":"m2","Diff":"d2"}]`,
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, ".todd-passone", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Chdir(dir)
	main()

	b, err := os.ReadFile(filepath.Join(dir, ".todd-passone", "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("report %q: %v", b, err)
	}
	want := report{
		Killed:   []entry{raw(`{"ID":"m1","Diff":"d1"}`)},
		Escaped:  []entry{raw(`{"ID":"m2","Diff":"d2"}`)},
		VetViews: 1, // calc's two comparisons in place together (#1276)
		CaughtBy: map[string]string{"m1": "TestPositive"},
	}
	got.TypeCheckMs = 0 // wall time is not deterministic; these tests pin the rest
	got.VetMs = 0
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}
