package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner splits the mutants' runs into build and test ms (#1344): a
// switched run is test time only, an own build is both. It writes each
// progress line to stdout as a stream event (#1807), which todd logs while
// the helper runs, and to no file.
func TestRealRunnerProgress(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":                  "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go":             "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestAdd(t *testing.T) {\n\ttime.Sleep(50 * time.Millisecond)\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal(Add(1, 2))\n\t}\n}\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Add(a, b int) int { return a - b }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/bin/onebuild":    "#!/bin/sh\nsleep 0.05\nexit 1\n",
	})
	if err := os.Chmod(filepath.Join(root, ".todd-passone/bin/onebuild"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	t.Cleanup(func() { os.Stdout = stdout; _ = out.Close() })
	rr := realRunner(root)
	m := mutant{N: 1, ID: "a", LimitMs: 60000}

	rr.switched(m, "calc")
	switchedBuild, switchedTest := rr.split()
	v := rr.mutant(m, nil, "calc")
	buildMs, testMs := rr.split()
	rr.progress(map[string]any{"event": "start", "mutants": 1})
	rr.progress(map[string]any{"event": "progress", "done": 1})

	b, _ := os.ReadFile(out.Name())
	ownTest := testMs - switchedTest // its test run alone, not its build
	if switchedBuild != 0 || switchedTest < 50 || v != "killed" || buildMs <= 0 || ownTest < 50 || ownTest >= buildMs+50 || string(b) != `{"progress":{"event":"start","mutants":1}}`+"\n"+`{"progress":{"done":1,"event":"progress"}}`+"\n" {
		t.Errorf("switched split %d/%d, own build %s with %d/%d, stdout %q", switchedBuild, switchedTest, v, buildMs, testMs, b)
	}
	if _, err := os.Stat(filepath.Join(root, ".todd-passone/progress.jsonl")); !os.IsNotExist(err) {
		t.Errorf("progress.jsonl: %v, want no such file", err)
	}
}
