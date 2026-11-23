package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The helper reads the asked lines from .todd-standing/lines.json, where
// todd wrote them, and prints its answers as JSON.
func TestMainPrintsAnswers(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":                    "module example.com/s\n\ngo 1.24\n",
		"calc/calc.go":              "package calc\n\nconst Limit = 10\n\nfunc Over(n int) bool { return n > Limit }\n",
		".todd-standing/lines.json": `[{"File": "calc/calc.go", "Line": 3}]`,
	} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	main()
	os.Stdout = stdout

	got, err := os.ReadFile(out.Name())
	want := `[{"File":"calc/calc.go","Line":3,"Lines":[{"File":"calc/calc.go","Line":5}]}]` + "\n"
	if err != nil || string(got) != want {
		t.Errorf("printed %q (%v), want %q", got, err, want)
	}
}
