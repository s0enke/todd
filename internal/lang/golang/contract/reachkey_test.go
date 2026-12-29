package contract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A pure test add after a production change in a package that calc's tests
// do not reach takes every answer about calc from the detection map
// (#1391, Q94).
func TestTestAddAfterAnUnrelatedProductionChangeHits(t *testing.T) {
	t.Parallel()
	const (
		e2e  = "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/calc\"\n)\n\nfunc TestE2E(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
		more = "\nfunc TestMore(t *testing.T) {\n\tif calc.Add(1, 3) != 4 {\n\t\tt.Fatal(\"want 4\")\n\t}\n}\n"
		last = "\nfunc TestLast(t *testing.T) {\n\tif calc.Add(4, 3) != 7 {\n\t\tt.Fatal(\"want 7\")\n\t}\n}\n"
	)
	step := reachSteps(t, map[string]string{
		"go.mod":              "module example.com/m\n\ngo 1.24\n",
		"calc/calc.go":        "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go":   "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other.go":      "package other\n\nfunc Double(n int) int { return 2 * n }\n",
		"other/other_test.go": "package other\n\nimport \"testing\"\n\nfunc TestDouble(t *testing.T) {\n\tif Double(3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
		"e2e/e2e_test.go":     e2e,
	})
	if got, lines := step("e2e/e2e_test.go", e2e+more); got.Verdict != "allow" || !slices.Contains(lines, "store miss reach") {
		t.Fatalf("first add: got %+v, store lines %v; want allow and a miss of the reach's key", got, lines)
	}
	if got, _ := step("other/other.go", "package other\n\nfunc Double(n int) int { return n + n }\n"); got.Verdict != "allow" {
		t.Fatalf("the unrelated change: got %+v, want allow", got)
	}

	got, lines := step("e2e/e2e_test.go", e2e+more+last)

	if got.Verdict != "allow" || len(lines) == 0 || slices.ContainsFunc(lines, func(l string) bool { return l != "store hit reach" }) {
		t.Errorf("second add: got %+v, store lines %v; want allow and only hits of the reach's key", got, lines)
	}
}

// A file that a package linked by p's test embeds changes so that the test
// stops checking: p's kept answers no longer hold, and an edit that weakens
// the only other check of p is denied (#1391, #1913). A linked package embeds
// the file, so only the reach keeps it in the key: one that p's own test
// files embed is in the read record of each unit of p (#1528).
func TestEmbeddedFileChangeEndsTheAnswersOfItsPackage(t *testing.T) {
	t.Parallel()
	e2e := func(check string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/p\"\n)\n\nfunc TestE2E(t *testing.T) {\n\tif " + check + "\n\t}\n}\n"
	}
	const tool = "package tool\n\nfunc One() int { return 1 }\n"
	step := reachSteps(t, map[string]string{
		"go.mod":                  "module example.com/m\n\ngo 1.24\n",
		"p/p.go":                  "package p\n\nfunc Double(n int) int { return 2 * n }\n",
		"p/p_test.go":             "package p\n\nimport (\n\t\"strings\"\n\t\"testing\"\n\n\t\"example.com/m/rules\"\n)\n\nfunc TestDouble(t *testing.T) {\n\tif got := Double(3); strings.Contains(rules.Src, \"strict\") && got != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
		"rules/rules.go":          "package rules\n\nimport _ \"embed\"\n\n// Src is the tool's code.\n//\n//go:embed tool/tool.go\nvar Src string\n",
		"rules/tool/tool.go":      "// Package tool is strict.\n" + tool,
		"rules/tool/tool_test.go": "package tool\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n",
		"e2e/e2e_test.go":         e2e("p.Double(3) != 6 {\n\t\tt.Fatal(\"want 6\")"),
	})
	if got, lines := step("e2e/e2e_test.go", e2e("p.Double(3) != 6 {\n\t\tt.Fatal(\"Double(3) should be 6\")")); got.Verdict != "allow" || !slices.Contains(lines, "store miss reach") {
		t.Fatalf("another message: got %+v, store lines %v; want allow and a miss of the reach's key", got, lines)
	}
	if got, _ := step("rules/tool/tool.go", "// Package tool is lenient.\n"+tool); got.Verdict != "allow" {
		t.Fatalf("the embedded file's change: got %+v, want allow", got)
	}

	got, lines := step("e2e/e2e_test.go", e2e("p.Double(3) < 0 {\n\t\tt.Fatal(\"Double(3) should be 6\")"))

	if got.Verdict != "deny" || got.Cause != "test-weakened" || slices.Contains(lines, "store hit reach") {
		t.Errorf("the weaker check: got %+v, store lines %v; want deny test-weakened and no hit", got, lines)
	}
}

// Only a mutant of p opens a data file of a package that p does not link
// (#2068). The file changes so that p's test no longer detects the mutant: the
// kept answer does not hold, the mutant runs again, and an edit that weakens
// the only other check of p is denied.
func TestAFileThatOnlyAMutantOpensEndsItsAnswer(t *testing.T) {
	t.Parallel()
	e2e := func(check string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/m/p\"\n)\n\nfunc TestE2E(t *testing.T) {\n\tif " + check + "\n\t}\n}\n"
	}
	step := reachSteps(t, map[string]string{
		"go.mod":          "module example.com/m\n\ngo 1.24\n",
		"p/p.go":          "package p\n\nimport \"os\"\n\nfunc Load(n int) string {\n\tif n == 3 {\n\t\tb, _ := os.ReadFile(\"../rules/rules.txt\")\n\t\treturn string(b)\n\t}\n\treturn \"own\"\n}\n",
		"p/p_test.go":     "package p\n\nimport (\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestLoad(t *testing.T) {\n\tif got := Load(1); strings.Contains(got, \"strict\") {\n\t\tt.Fatal(\"want no strict\")\n\t}\n}\n",
		"rules/rules.go":  "package rules\n\nconst File = \"rules.txt\"\n",
		"rules/rules.txt": "strict\n",
		"e2e/e2e_test.go": e2e("p.Load(1) != \"own\" {\n\t\tt.Fatal(\"want own\")"),
	})
	if got, lines := step("e2e/e2e_test.go", e2e("p.Load(1) != \"own\" {\n\t\tt.Fatal(\"Load(1) should be own\")")); got.Verdict != "allow" || !slices.Contains(lines, "reach key not used: file rules/rules.txt") {
		t.Fatalf("another message: got %+v, store lines %v; want allow and an answer without the reach's key for rules/rules.txt", got, lines)
	}
	if got, _ := step("rules/rules.txt", "lenient\n"); got.Verdict != "allow" {
		t.Fatalf("the data file's change: got %+v, want allow", got)
	}

	got, lines := step("e2e/e2e_test.go", e2e("p.Load(1) == \"\" {\n\t\tt.Fatal(\"Load(1) should be own\")"))

	if got.Verdict != "deny" || got.Cause != "test-weakened" || slices.ContainsFunc(lines, func(l string) bool { return l == "store hit reach" || l == "store hit tree" }) {
		t.Errorf("the weaker check: got %+v, store lines %v; want deny test-weakened and no hit", got, lines)
	}
}

// reachSteps commits files in a new repo and gives the check of one edit
// there, which lands if it is allowed: its verdict, and the message and key
// of each store line of map pass one it logged, and why an answer does not have
// the reach's key (#2068). GOFLAGS is cleared, as for the contract rows (#166).
func reachSteps(t *testing.T, files map[string]string) func(file, content string) (judge.Verdict, []string) {
	t.Helper()
	dir, cache := fixture.Committed(t, files), t.TempDir()
	return func(file, content string) (judge.Verdict, []string) {
		t.Helper()
		metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
		c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_CACHE=" + cache, "TODD_METRICS=" + metrics, "GOFLAGS="})
		got := check.Check(git.Adapter{}, golang.Go{}, c, dir, file, content)
		if got.Verdict == "allow" {
			fixture.WriteFile(t, filepath.Join(dir, file), content)
		}
		b, err := os.Open(metrics)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = b.Close() }()
		var lines []string
		for d := json.NewDecoder(b); d.More(); {
			var rec struct{ Msg, Store, Key, Why string }
			if err := d.Decode(&rec); err != nil {
				t.Fatal(err)
			}
			switch {
			case rec.Store == "map pass one":
				lines = append(lines, rec.Msg+" "+rec.Key)
			case rec.Msg == "reach key not used":
				lines = append(lines, rec.Msg+": "+rec.Why)
			}
		}
		return got, lines
	}
}
