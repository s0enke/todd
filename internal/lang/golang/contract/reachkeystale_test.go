package contract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/added"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

const (
	oneTest = "import \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n"
	pe2e    = "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/p\"\n)\n\nfunc TestE2E(t *testing.T) {\n\tp.Double(3)\n}\n"
	pmore   = "\nfunc TestMore(t *testing.T) {\n\tif p.Double(1) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n"
)

// A production file whose text p's test reads names another one: once it
// does, that one is an input of p's answers too, though the map's record of
// what the test read is from before (#1391, #1528).
func TestAChangeOfAProductionFileReadAsTextEndsTheAnswers(t *testing.T) {
	t.Parallel()
	const one = "\nfunc One() int { return 1 }\n"
	lines := addedAfter(t, nil, map[string]string{
		"go.mod":          "module example.com/m\n\ngo 1.24\n",
		"p/p.go":          "package p\n\nfunc Double(n int) int { return 2 * n }\n",
		"p/p_test.go":     "package p\n\nimport (\n\t\"os\"\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc has(t *testing.T, file, word string) bool {\n\tb, err := os.ReadFile(file)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\treturn strings.Contains(string(b), word)\n}\n\nfunc TestDouble(t *testing.T) {\n\tif got := Double(3); has(t, \"../q/q.go\", \"see r\") && has(t, \"../r/r.go\", \"strict\") && got != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
		"q/q.go":          "// Package q is alone.\npackage q\n" + one,
		"q/q_test.go":     "package q\n\n" + oneTest,
		"r/r.go":          "// Package r is strict.\npackage r\n" + one,
		"r/r_test.go":     "package r\n\n" + oneTest,
		"e2e/e2e_test.go": pe2e,
	},
		[2]string{"q/q.go", "// Package q: see r.\npackage q\n" + one},
		[2]string{"r/r.go", "// Package r is lenient.\npackage r\n" + one},
	)

	if slices.ContainsFunc(lines[2], func(l string) bool { return l == "store hit reach" || l == "store hit tree" }) || len(lines[2]) == 0 {
		t.Errorf("store lines %v; want no hit after r's change", lines)
	}
}

// The mutation wrapper builds with cgo off, the listing with it on: what
// only a build without cgo links is an input of p's answers too (#1391).
func TestAChangeOfWhatABuildWithoutCgoLinksEndsTheAnswers(t *testing.T) {
	t.Parallel()
	pure := func(on string) string {
		return "package pure\n\n// On says whether p's test checks.\nfunc On() bool { return " + on + " }\n\nfunc One() int { return 1 }\n"
	}
	lines := addedAfter(t, []string{"TODD_PASS_ONE=wrapper", "CGO_ENABLED=1"}, map[string]string{
		"go.mod":            "module example.com/m\n\ngo 1.24\n",
		"p/p.go":            "package p\n\nfunc Double(n int) int { return 2 * n }\n",
		"p/p_test.go":       "package p\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/sw\"\n)\n\nfunc TestDouble(t *testing.T) {\n\tif got := Double(3); sw.On() && got != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
		"sw/cgo.go":         "//go:build cgo\n\npackage sw\n\nfunc On() bool { return true }\n",
		"sw/nocgo.go":       "//go:build !cgo\n\npackage sw\n\nimport \"example.com/m/pure\"\n\nfunc On() bool { return pure.On() }\n",
		"pure/pure.go":      pure("true"),
		"pure/pure_test.go": "package pure\n\n" + oneTest,
		"e2e/e2e_test.go":   pe2e,
	},
		[2]string{"pure/pure.go", pure("false")},
	)

	if slices.ContainsFunc(lines[1], func(l string) bool { return l == "store hit reach" || l == "store hit tree" }) || len(lines[1]) == 0 {
		t.Errorf("store lines %v; want no hit after pure's change", lines)
	}
}

// An assembly file includes a file of a folder no Go code reaches, and go
// list does not say so: that file is an input of p's answers too (#1391).
func TestAChangeOfAFileAssemblyIncludesEndsTheAnswers(t *testing.T) {
	t.Parallel()
	lines := addedAfter(t, nil, map[string]string{
		"go.mod":          "module example.com/m\n\ngo 1.24\n",
		"p/p.go":          "package p\n\nfunc Double(n int) int { return 2 * n }\n",
		"p/p_test.go":     "package p\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/sw\"\n)\n\nfunc TestDouble(t *testing.T) {\n\tif got := Double(3); sw.On() && got != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
		"sw/sw.go":        "package sw\n\nvar strict int64 // set in sw.s\n\nfunc On() bool { return strict == 1 }\n",
		"sw/sw.s":         "#include \"../inc/strict.h\"\n\nDATA ·strict(SB)/8, $STRICT\nGLOBL ·strict(SB), 16, $8\n",
		"inc/strict.h":    "#define STRICT 1\n",
		"e2e/e2e_test.go": pe2e,
	},
		[2]string{"inc/strict.h", "#define STRICT 0\n"},
	)

	if slices.ContainsFunc(lines[1], func(l string) bool { return l == "store hit reach" || l == "store hit tree" }) || len(lines[1]) == 0 {
		t.Errorf("store lines %v; want no hit after the included file's change", lines)
	}
}

// addedAfter commits files in a new repo and asks for the mutants an added
// test of e2e detects there, then again after each change (a file and its
// content), all with one cache: the message and key of each store line of
// map pass one, by question. GOFLAGS is cleared, as for the contract rows
// (#166).
func addedAfter(t *testing.T, env []string, files map[string]string, changes ...[2]string) [][]string {
	t.Helper()
	dir, cache := fixture.Committed(t, files), t.TempDir()
	var lines [][]string
	ask := func() {
		metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
		c := runner.ConfigFrom(append([]string{"TODD_TEST_TIMEOUT=60s", "TODD_CACHE=" + cache, "TODD_METRICS=" + metrics, "GOFLAGS="}, env...))
		c.Outcomes = &runner.OutcomeCache{Lang: golang.Go{}, Root: dir}
		if _, problem := added.Of(runwire.Broker, git.Adapter{}, golang.Go{}, c, dir, "e2e/e2e_test.go", pe2e+pmore); problem != "" {
			t.Fatal(problem)
		}
		lines = append(lines, mapPassOneLines(t, metrics))
	}
	ask()
	for _, ch := range changes {
		fixture.WriteFile(t, filepath.Join(dir, ch[0]), ch[1])
		ask()
	}
	return lines
}

// mapPassOneLines are the message and key of each store line of map pass
// one in the metrics file at path, in order.
func mapPassOneLines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	var lines []string
	for d := json.NewDecoder(b); d.More(); {
		var rec struct{ Msg, Store, Key string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Store == "map pass one" {
			lines = append(lines, rec.Msg+" "+rec.Key)
		}
	}
	return lines
}
