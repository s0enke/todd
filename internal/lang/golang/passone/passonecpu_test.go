package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// The wiring of the CPU limit through main (#1047): with CPULimit on, the
// helper measures the unmutated tests' CPU time once, and a mutant that
// makes the test spin ends at the CPU budget that gives (2 × ~0 s + 10 s),
// inside its widened wall limit. That is a detection with no rerun alone.
func TestPassOneCPULimit(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  "package calc\n\nfunc Next(i int) int { return i + 1 }\n",
		"calc/calc_test.go":             "package calc\n\nimport \"testing\"\n\nfunc TestNext(t *testing.T) {\n\tfor i := 0; i != 3; i = Next(i) {\n\t}\n}\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Next(i int) int { return i - 1 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/config.json":     `{"Pkg":"calc","Workers":1,"Checked":true,"CPULimit":true}`,
		".todd-passone/plan.json":       `[{"n":1,"mutant":"spin","limit_ms":5000}]`,
		".todd-passone/listing.json":    `[{"ID":"spin","Diff":"d1"}]`,
	})
	if err := os.MkdirAll(filepath.Join(root, ".todd-passone", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)

	main()

	b, err := os.ReadFile(filepath.Join(root, ".todd-passone", "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("report %q: %v", b, err)
	}
	if len(got.Killed) != 1 || got.CPULimited != 1 || got.Reruns != 0 || got.CPUBaselines != 1 {
		t.Errorf("got killed %d, cpuLimited %d, reruns %d, cpuBaselines %d; want 1, 1, 0, 1", len(got.Killed), got.CPULimited, got.Reruns, got.CPUBaselines)
	}
}
