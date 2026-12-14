package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A one build that fails on a vet finding in one mutant's arm (#1272) builds
// again without that mutant, which falls back to its own build; the rest
// stay switched, with no whole fallback.
func TestOneBuildVetted(t *testing.T) {
	dir := t.TempDir()
	const calc = "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n\nfunc Pos(n int) bool { return n > 0 }\n"
	files := map[string]string{
		"calc/calc.go":                  calc,
		".todd-passone/overlays/1.go":   strings.Replace(calc, "||", "&&", 1),
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   strings.Replace(calc, "n > 0", "n >= 0", 1),
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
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
	const switched = ".todd-passone/sw_calc_calc.go"
	var builds []string
	build := func(string, string) string {
		src, _ := os.ReadFile(switched)
		builds = append(builds, string(src))
		if strings.Contains(string(src), "a == 1 && a == 2") {
			return "# calc\n# [calc]\n" + switched + ": suspect and\n"
		}
		return ""
	}
	vet := func(string) map[string][]int {
		src, _ := os.ReadFile(switched)
		before, _, _ := strings.Cut(string(src), "return a == 1 && a == 2")
		return map[string][]int{switched: {strings.Count(before, "\n") + 1}}
	}

	fell, out := oneBuildVetted(dir, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}, build, vet)

	if len(fell) != 1 || fell[1] != "vet finding" || out != "" {
		t.Errorf("got fell %v, output %q; want mutant 1 as a vet finding and a one build that compiled", fell, out)
	}
	if len(builds) != 2 || strings.Contains(builds[1], "case 1:") || !strings.Contains(builds[1], "case 2:") {
		t.Errorf("got builds %q, want a second without mutant 1 and with mutant 2", builds)
	}
}
