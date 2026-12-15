package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A one build that fails falls every mutant back to its own build, so
// oneBuildViewed vets no views then (#1276, roborev 683).
func TestOneBuildViewedFailed(t *testing.T) {
	dir := t.TempDir()
	const calc = "package calc\n\nfunc Pos(n int) bool { return n > 0 }\n"
	files := map[string]string{
		"calc/calc.go":                  calc,
		".todd-passone/overlays/1.go":   strings.Replace(calc, "n > 0", "n >= 0", 1),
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
	var vetted []string
	vet := func(overlay string) map[string][]int {
		vetted = append(vetted, overlay)
		return nil
	}

	_, out, views := oneBuildViewed(dir, "calc", []mutant{{N: 1, ID: "a"}}, func(string, string) string { return "# calc\nbroken\n" }, vet)

	if out == "" || views != 0 || len(vetted) != 1 {
		t.Errorf("got output %q, %d views, vetted %v; want the failed build, no views and only the one build's vet", out, views, vetted)
	}
}
