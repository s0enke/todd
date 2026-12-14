package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// keepFixture is a package calc with mutant 1 (|| -> &&) and its overlay,
// in a temp dir the test runs in.
func keepFixture(t *testing.T) {
	dir := t.TempDir()
	const calc = "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n"
	files := map[string]string{
		"calc/calc.go":                  calc,
		".todd-passone/overlays/1.go":   strings.Replace(calc, "||", "&&", 1),
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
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
	t.Chdir(dir)
}

// A one build that compiles needs no vet (#1272): one build, no fallback.
func TestOneBuildVettedCompiles(t *testing.T) {
	keepFixture(t)
	builds, vets := 0, 0
	build := func(string, string) string { builds++; return "" }
	vet := func(string) map[string][]int { vets++; return nil }

	fell, out := oneBuildVetted(".", "calc", []mutant{{N: 1, ID: "a"}}, build, vet)

	if len(fell) != 0 || out != "" || builds != 1 || vets != 0 {
		t.Errorf("got fell %v, output %q, %d builds, %d vets; want one build and no vet", fell, out, builds, vets)
	}
}

// A vet finding in no mutant's arm (#1272) keeps the failed one build's
// output, so the package falls back whole; no mutant is a vet finding.
func TestOneBuildVettedOutsideArms(t *testing.T) {
	keepFixture(t)
	const failed = "# calc\nvet: something outside\n"
	builds := 0
	build := func(string, string) string { builds++; return failed }
	vet := func(string) map[string][]int {
		return map[string][]int{".todd-passone/sw_calc_calc.go": {1}}
	}

	fell, out := oneBuildVetted(".", "calc", []mutant{{N: 1, ID: "a"}}, build, vet)

	if len(fell) != 0 || out != failed || builds != 1 {
		t.Errorf("got fell %v, output %q, %d builds; want the first output after one build", fell, out, builds)
	}
}
