package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A one build that compiles still hides a closure-switched mutant from go
// test's vet (#1276): oneBuildViewed vets each view of the switched files,
// and the mutant a finding's arm holds falls back to its own build as "vet
// finding", while the one build stands. It gives the number of views.
func TestOneBuildViewed(t *testing.T) {
	dir := t.TempDir()
	const calc = "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n\nfunc Pos(n int) bool { return n > 0 }\n"
	files := map[string]string{
		"calc/calc.go":                  calc,
		".todd-passone/overlays/1.go":   strings.Replace(calc, "a == 1", "a != 1", 1),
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
	builds := 0
	build := func(string, string) string { builds++; return "" }
	vet := func(overlay string) map[string][]int {
		b, _ := os.ReadFile(overlay)
		var ov struct{ Replace map[string]string }
		_ = json.Unmarshal(b, &ov)
		lines := map[string][]int{}
		for _, path := range ov.Replace {
			src, _ := os.ReadFile(path)
			if before, _, ok := strings.Cut(string(src), "a != 1"); ok {
				lines[path] = append(lines[path], strings.Count(before, "\n")+1)
			}
		}
		return lines
	}

	fell, out, views := oneBuildViewed(dir, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}, build, vet)

	if len(fell) != 1 || fell[1] != "vet finding" || out != "" || views != 1 || builds != 1 {
		t.Errorf("got fell %v, output %q, %d views, %d builds; want mutant 1 as a vet finding, one view and the one build standing", fell, out, views, builds)
	}
}
