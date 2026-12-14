package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A file with fewer views than another sits out the views it has none for
// (#1276): calc.go has two mutants at one site and so two views, other.go
// one, and the finding in calc.go's second view falls back its mutant.
func TestOneBuildViewedFiles(t *testing.T) {
	dir := t.TempDir()
	const calc = "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n"
	const other = "package calc\n\nfunc Pos(n int) bool { return n > 0 }\n"
	files := map[string]string{
		"calc/calc.go":                  calc,
		"calc/other.go":                 other,
		".todd-passone/overlays/1.go":   strings.Replace(calc, "a == 1", "a != 1", 1),
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   strings.Replace(calc, "a == 1", "a >= 1", 1),
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
		".todd-passone/overlays/3.go":   strings.Replace(other, "n > 0", "n >= 0", 1),
		".todd-passone/overlays/3.json": `{"Replace":{"calc/other.go":".todd-passone/overlays/3.go"}}`,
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
	build := func(string, string) string { return "" }
	vet := func(overlay string) map[string][]int {
		b, _ := os.ReadFile(overlay)
		var ov struct{ Replace map[string]string }
		_ = json.Unmarshal(b, &ov)
		lines := map[string][]int{}
		for _, path := range ov.Replace {
			src, _ := os.ReadFile(path)
			if before, _, ok := strings.Cut(string(src), "a >= 1"); ok {
				lines[path] = append(lines[path], strings.Count(before, "\n")+1)
			}
		}
		return lines
	}

	fell, _, views := oneBuildViewed(dir, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}, {N: 3, ID: "c"}}, build, vet)

	if len(fell) != 1 || fell[2] != "vet finding" || views != 2 {
		t.Errorf("got fell %v, %d views; want mutant 2 as a vet finding and two views", fell, views)
	}
}
