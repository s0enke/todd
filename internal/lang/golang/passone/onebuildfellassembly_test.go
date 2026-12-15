package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFellFiles writes files (path -> content) under dir.
func writeFellFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// oneBuildFell builds the package once (#1118), over an overlay that folds
// the switches into the source and adds a toddMutant variable the switches
// read. The build step is injected, so this test fakes the slow go build
// and exercises only the real assembly.
func TestOneBuildFellAssembly(t *testing.T) {
	dir := t.TempDir()
	writeFellFiles(t, dir, map[string]string{
		"calc/calc.go":                  "package calc\n\nfunc Sign(n int) int {\n\tif n > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Sign(n int) int {\n\tif n >= 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
	})
	t.Chdir(dir)

	var builds int
	var overlayPath string
	build := func(overlay, out string) string {
		builds++
		overlayPath = overlay
		return ""
	}
	fell, failed := oneBuildFell(dir, "calc", []mutant{{N: 1, ID: "a"}}, build)

	if failed || len(fell) != 0 || builds != 1 {
		t.Fatalf("fell %v, failed %v, %d builds; want mutant 1 switched in one build", fell, failed, builds)
	}
	var ov struct{ Replace map[string]string }
	b, err := os.ReadFile(overlayPath)
	if err != nil {
		t.Fatalf("overlay %q: %v", overlayPath, err)
	}
	if err := json.Unmarshal(b, &ov); err != nil {
		t.Fatalf("overlay %q: %v", b, err)
	}
	src, err := os.ReadFile(ov.Replace["calc/calc.go"])
	if err != nil || !strings.Contains(string(src), "toddMutant") {
		t.Errorf("switched calc.go = %q (err %v); want it read toddMutant", src, err)
	}
	mv, err := os.ReadFile(ov.Replace[filepath.Join("calc", "toddmutant.go")])
	if err != nil || !strings.Contains(string(mv), "package calc") || !strings.Contains(string(mv), "toddMutant") {
		t.Errorf("toddmutant.go = %q (err %v); want it declare package calc and toddMutant", mv, err)
	}
}

// oneBuildFell reads an original file at an absolute overlay key as go does
// (#1118), so the mutant switches rather than falling back.
func TestOneBuildFellAbsoluteKey(t *testing.T) {
	dir := t.TempDir()
	ov, err := json.Marshal(struct{ Replace map[string]string }{map[string]string{filepath.Join(dir, "calc", "calc.go"): ".todd-passone/overlays/1.go"}})
	if err != nil {
		t.Fatal(err)
	}
	writeFellFiles(t, dir, map[string]string{
		"calc/calc.go":                  "package calc\n\nfunc Positive(n int) bool { return n > 0 }\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Positive(n int) bool { return n >= 0 }\n",
		".todd-passone/overlays/1.json": string(ov),
	})
	t.Chdir(dir)

	fell, failed := oneBuildFell(dir, "calc", []mutant{{N: 1, ID: "a"}}, func(string, string) string { return "" })

	if failed || len(fell) != 0 {
		t.Errorf("fell %v, failed %v; want the mutant switched, its original read at the absolute key", fell, failed)
	}
}
