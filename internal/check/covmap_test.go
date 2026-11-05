package check

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// The map of HEAD is the map of the clean tree (#194), even when the latest
// map, of a dirty tree, needs no unit to run again for it: no test runs Mul.
func TestHeadMapIsOfTheCleanTree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := func(mul string) string {
		return "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Mul(a, b int) int { return " + mul + " }\n"
	}
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc("a * b"),
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	l, c := golang.Go{}, LoadConfig()
	if _, problem := testUnits(l, c, root, nil); problem != "" {
		t.Fatal(problem)
	}
	if _, problem := testUnits(l, c, root, map[string]string{"calc.go": calc("b * a")}); problem != "" {
		t.Fatal(problem)
	}

	if _, problem := beforeResult(l, c, root); problem != "" {
		t.Fatal(problem)
	}

	head, ok := covcache.LoadHead(root)
	sum := sha256.Sum256([]byte(calc("a * b")))
	if !ok || head.Tree.Files["calc.go"] != hex.EncodeToString(sum[:]) {
		t.Errorf("map of HEAD has calc.go %q (found %v), want the clean tree's", head.Tree.Files["calc.go"], ok)
	}
}

// A test edit on a clean tree saves the map of HEAD too (#259), so the
// production edit after it runs only the tests it affects. TestOther, in a
// package that never runs calc, leaves a marker file when it runs outside
// the map's coverage runs.
func TestTestEditOnCleanTreeSavesHeadMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	mark := filepath.Join(t.TempDir(), "other-ran")
	t.Setenv("TODD_MARK", mark)
	root := committed(t, map[string]string{
		"go.mod":              "module example.com/calc\n\ngo 1.24\n",
		"calc.go":             "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	l, c := golang.Go{}, LoadConfig()
	mulTest := "package calc\n\nimport \"testing\"\n\nfunc TestMul(t *testing.T) {\n\tif Mul(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n"
	if v := Check(l, c, root, "mul_test.go", mulTest); v.Verdict != "allow" {
		t.Fatalf("test edit: %+v", v)
	}
	writeFile(t, filepath.Join(root, "mul_test.go"), mulTest)

	v := Check(l, c, root, "mul.go", "package calc\n\nfunc Mul(a, b int) int { return 0 }\n")

	if v.Verdict != "allow" {
		t.Fatalf("production edit: %+v", v)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestOther ran, want only the tests the production edit affects")
	}
}

// A checkpoint on a dirty tree with no map of HEAD builds it in a git
// worktree of HEAD (#286), so it runs only the tests the change affects.
// TestOther leaves a marker file when it runs outside the map's coverage
// runs, as above.
func TestCheckpointBuildsHeadMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	mark := filepath.Join(t.TempDir(), "other-ran")
	t.Setenv("TODD_MARK", mark)
	root := committed(t, map[string]string{
		"go.mod":              "module example.com/calc\n\ngo 1.24\n",
		"calc.go":             "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	writeFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int { return b + a }\n")

	v := CheckTree(golang.Go{}, LoadConfig(), root, "HEAD")

	if v.Verdict != "allow" {
		t.Fatalf("checkpoint: %+v", v)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestOther ran, want only the tests the change affects")
	}
}

// The map of HEAD a checkpoint builds holds the files git ignores, as the
// tree it judges does (#286): an ignored .env, with no package at the root
// to give it, is no change that runs every test.
func TestCheckpointHeadMapHasIgnoredFiles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	mark := filepath.Join(t.TempDir(), "other-ran")
	t.Setenv("TODD_MARK", mark)
	root := committed(t, map[string]string{
		"go.mod":              "module example.com/calc\n\ngo 1.24\n",
		".gitignore":          ".env\n",
		"calc/calc.go":        "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go":   "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	writeFile(t, filepath.Join(root, ".env"), "SECRET=x\n")
	writeFile(t, filepath.Join(root, "calc", "calc.go"), "package calc\n\nfunc Add(a, b int) int { return b + a }\n")

	v := CheckTree(golang.Go{}, LoadConfig(), root, "HEAD")

	if v.Verdict != "allow" {
		t.Fatalf("checkpoint: %+v", v)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestOther ran, want only the tests the change affects")
	}
}

// A second checkpoint on the same HEAD keeps the map the first one built
// (#286). TestOther adds a line to a marker file in each coverage run: the
// second checkpoint makes none.
func TestCheckpointKeepsHeadMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	mark := filepath.Join(t.TempDir(), "other-mapped")
	t.Setenv("TODD_MARK", mark)
	root := committed(t, map[string]string{
		"go.mod":              "module example.com/calc\n\ngo 1.24\n",
		"calc.go":             "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif testing.CoverMode() == \"\" {\n\t\treturn\n\t}\n\tf, err := os.OpenFile(os.Getenv(\"TODD_MARK\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tdefer f.Close()\n\tif _, err := f.WriteString(\"mapped\\n\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	writeFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int { return b + a }\n")
	l, c := golang.Go{}, LoadConfig()
	mapped := func() int {
		b, _ := os.ReadFile(mark)
		return strings.Count(string(b), "\n")
	}
	if v := CheckTree(l, c, root, "HEAD"); v.Verdict != "allow" {
		t.Fatalf("first checkpoint: %+v", v)
	}
	first := mapped()

	v := CheckTree(l, c, root, "HEAD")

	if v.Verdict != "allow" {
		t.Fatalf("second checkpoint: %+v", v)
	}
	if n := mapped(); n != first {
		t.Errorf("TestOther mapped %d times after the second checkpoint, %d after the first: want no new map", n, first)
	}
}

// A checkpoint that cannot make the worktree of HEAD still answers (#286).
// Without a temp dir there is no shadow copy either: todd's error.
func TestCheckpointWithoutTempDir(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	writeFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int { return b + a }\n")
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone"))

	v := CheckTree(golang.Go{}, LoadConfig(), root, "HEAD")

	if v.Cause != "todd-error" {
		t.Errorf("got %+v, want todd-error", v)
	}
}

// The cached map stays on the lines of the code it maps (#211): after Add
// grew, a unit kept from the first map still points into Sub, so a change
// to Sub re-runs TestSub.
func TestCoverageMapFollowsMovedLines(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := func(add, sub string) string {
		return "package calc\n\nfunc Add(a, b int) int {\n" + add + "}\n\nfunc Sub(a, b int) int {\n" + sub + "}\n"
	}
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc("\treturn a + b\n", "\treturn a - b\n"),
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n",
	})
	grown := "\ts := a\n\ts += b\n\treturn s\n" // Add: lines 3-7, Sub: 9-11
	l, c := golang.Go{}, LoadConfig()

	var m lang.CoverageMap
	for _, files := range []map[string]string{
		nil,
		{"calc.go": calc(grown, "\treturn a - b\n")},
		{"calc.go": calc(grown, "\treturn a - b - 0\n")},
	} {
		var problem string
		if m, problem = testUnits(l, c, root, files); problem != "" {
			t.Fatal(problem)
		}
	}

	sub := false
	for _, u := range m.Units {
		for _, b := range u.Ran {
			if u.Test == "TestSub" && b.File != "calc_test.go" { // its own lines may show too (#224)
				sub = true
				if b.From < 9 || b.To > 11 {
					t.Errorf("TestSub ran calc.go %d-%d, want lines of Sub (9-11)", b.From, b.To)
				}
			}
		}
	}
	if !sub {
		t.Errorf("no TestSub in the map: %v", m.Units)
	}
}

// A data set renamed in a test whose body alone changed leaves the map with
// the test's re-run (#227): its old unit would keep its old coverage, and
// its failure.
func TestCoverageMapDropsRenamedDataSet(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := func(set string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tfor _, name := range []string{\"" + set + "\", \"pos\"} {\n\t\tt.Run(name, func(t *testing.T) {\n\t\t\tif Add(2, 3) != 5 {\n\t\t\t\tt.Fatal(\"want 5\")\n\t\t\t}\n\t\t})\n\t}\n}\n"
	}
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go": test("neg"),
	})
	l, c := golang.Go{}, LoadConfig()
	if _, problem := testUnits(l, c, root, nil); problem != "" {
		t.Fatal(problem)
	}

	m, problem := testUnits(l, c, root, map[string]string{"calc_test.go": test("minus")})

	if problem != "" {
		t.Fatal(problem)
	}
	got := map[string]bool{}
	for _, u := range m.Units {
		got[u.Test] = true
	}
	if len(m.Units) != 2 || !got["TestAdd/minus"] || !got["TestAdd/pos"] {
		t.Errorf("units %v, want TestAdd/minus and TestAdd/pos", m.Units)
	}
}

// The map shows which test ran which lines of a test helper (#224): TestA
// calls check (calc_test.go lines 15-19), TestB doesn't. An external test
// that imports its own package can't become code of it; its package still
// maps, without its test files.
func TestCoverageMapRunsTestHelpers(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := committed(t, map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"calc.go":         "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tcheck(t, Add(2, 3), 5)\n}\n\nfunc TestB(t *testing.T) {\n\tif Add(1, 1) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n\nfunc check(t *testing.T, got, want int) {\n\tif got != want {\n\t\tt.Fatal(got)\n\t}\n}\n",
		"neg/neg.go":      "package neg\n\nfunc Neg(n int) int { return -n }\n",
		"neg/neg_test.go": "package neg_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc/neg\"\n)\n\nfunc TestNeg(t *testing.T) {\n\tif neg.Neg(2) != -2 {\n\t\tt.Fatal(\"want -2\")\n\t}\n}\n",
	})

	m, problem := testUnits(golang.Go{}, LoadConfig(), root, nil)

	if problem != "" {
		t.Fatal(problem)
	}
	helper := map[string]bool{} // test -> ran a line of check
	for _, u := range m.Units {
		for _, b := range u.Ran {
			helper[u.Test] = helper[u.Test] || b.File == "calc_test.go" && b.From >= 15 && b.To <= 19
		}
	}
	if !helper["TestA"] || helper["TestB"] {
		t.Errorf("ran check: %v, want TestA only; units %v", helper, m.Units)
	}
	if _, ok := helper["TestNeg"]; !ok {
		t.Errorf("no TestNeg in the map: %v", m.Units)
	}
}

// The coverage map times each unit's run (#396): pass 2 derives its limits
// from these times instead of timing runs of its own.
func TestCoverageMapTimesEachUnit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc_test.go": "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestFast(t *testing.T) {}\n\nfunc TestSlow(t *testing.T) { time.Sleep(time.Second) }\n",
	})

	m, problem := testUnits(golang.Go{}, LoadConfig(), root, nil)

	if problem != "" {
		t.Fatal(problem)
	}
	took := map[string]float64{}
	for _, u := range m.Units {
		took[u.Test] = u.Elapsed.Seconds()
	}
	if took["TestSlow"] < 1 || took["TestFast"] >= 1 {
		t.Errorf("seconds per unit %v, want TestSlow at least its 1 s sleep, TestFast under it", took)
	}
}
