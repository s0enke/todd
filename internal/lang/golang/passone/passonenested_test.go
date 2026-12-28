package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A comparison around comparisons switches in the one build, theirs in its
// original (#1251): mutant 1 sits in the outer's original arm and is killed
// only if its inner switch is reached, mutant 2 is the outer, and mutant 3,
// also inner, escapes the tests. None falls back to its own build.
func TestPassOneNested(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath") // path-independent build cache: fast on reruns
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":                        "module example.com/m\n\ngo 1.24\n",
		"calc/calc.go":                  "package calc\n\nfunc InRange(n int) bool { return n > 0 && n < 10 }\n",
		"calc/calc_test.go":             "package calc\n\nimport \"testing\"\n\nfunc TestInRange(t *testing.T) {\n\tfor n, want := range map[int]bool{0: false, 5: true, 20: false} {\n\t\tif InRange(n) != want {\n\t\t\tt.Errorf(\"InRange(%d) != %v\", n, want)\n\t\t}\n\t}\n}\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc InRange(n int) bool { return n >= 0 && n < 10 }\n",
		".todd-passone/overlays/2.go":   "package calc\n\nfunc InRange(n int) bool { return n > 0 || n < 10 }\n",
		".todd-passone/overlays/3.go":   "package calc\n\nfunc InRange(n int) bool { return n > 0 && n <= 10 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
		".todd-passone/overlays/3.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/3.go"}}`,
		".todd-passone/config.json":     `{"Pkg":"calc","Workers":1}`,
		".todd-passone/plan.json":       `[{"n":1,"mutant":"m1","limit_ms":120000},{"n":2,"mutant":"m2","limit_ms":120000},{"n":3,"mutant":"m3","limit_ms":120000}]`,
		".todd-passone/listing.json":    `[{"ID":"m1","Diff":"d1"},{"ID":"m2","Diff":"d2"},{"ID":"m3","Diff":"d3"}]`,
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
		Killed:  []entry{raw(`{"ID":"m1","Diff":"d1"}`), raw(`{"ID":"m2","Diff":"d2"}`)},
		Escaped: []entry{raw(`{"ID":"m3","Diff":"d3"}`)},
		// The outer's view, then the inner sites' view (#1276).
		VetViews: 2,
		CaughtBy: map[string]string{"m1": "TestInRange", "m2": "TestInRange"},
	}
	got.TypeCheckMs = 0 // wall time is not deterministic; these tests pin the rest
	got.VetMs = 0
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}
