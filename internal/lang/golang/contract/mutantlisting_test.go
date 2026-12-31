package contract

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// listed are the mutants that the real mutago lists for package pkg of a new
// module with files.
func listed(t *testing.T, pkg string, files map[string]string) []lang.Mutant {
	t.Helper()
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "go.mod"), "module example.com/calc\n\ngo 1.24\n")
	fixture.WriteFiles(t, dir, files)
	argv, report := golang.Go{}.MutantList(pkg, nil)
	out := unseenRun(t, dir, argv)
	data, err := os.ReadFile(filepath.Join(dir, report))
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mutants, err := golang.Go{}.ParseMutation(data)
	if err != nil {
		t.Fatal(err)
	}
	return mutants
}

// absModule is a package whose function has a branch, and a package of tests
// of it: TestAbs does not run the branch, TestAbsNeg does.
func absModule() map[string]string {
	e2e := func(name, arg string) string {
		return "package e2e\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + name + "(t *testing.T) {\n\tif calc.Abs(" + arg + ") != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n"
	}
	return map[string]string{
		"calc.go":         "package calc\n\nfunc Abs(a int) int {\n\tif a < 0 {\n\t\ta = 0 - a\n\t}\n\treturn a\n}\n",
		"e2e/abs_test.go": e2e("TestAbs", "2"),
		"e2e/neg_test.go": e2e("TestAbsNeg", "-2"),
	}
}

// The mutants of mutago are at lines that the coverage of go test counts
// (#493): the line of a mutant, at the start of its statement, tells which
// tests ran it.
func TestMutantLinesAreCoverageLines(t *testing.T) {
	t.Parallel()
	files := absModule()
	mutants := listed(t, ".", files)
	stmts, err := golang.Go{}.StatementLines([]byte(files["calc.go"]))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "go.mod"), "module example.com/calc\n\ngo 1.24\n")
	fixture.WriteFiles(t, dir, files)
	units := golang.Go{}.Units(time.Minute, nil)
	for name, content := range units.Files {
		fixture.WriteFile(t, filepath.Join(dir, name), string(content))
	}
	m, err := golang.Go{}.ParseUnits(unseenRun(t, dir, units.Argv))
	if err != nil {
		t.Fatal(err)
	}

	for diff, want := range map[string][]string{
		"a <= 0": {"TestAbs", "TestAbsNeg"},
		"0 + a":  {"TestAbsNeg"},
	} {
		i := slices.IndexFunc(mutants, func(m lang.Mutant) bool { return strings.Contains(m.Diff, diff) })
		if i < 0 {
			t.Errorf("no mutant %s in %v", diff, mutants)
			continue
		}
		line := mutants[i].Line
		if s, ok := stmts[line]; ok {
			line = s
		}
		var ran []string
		for _, u := range m.Units {
			if slices.ContainsFunc(u.Ran, func(b lang.Block) bool {
				return filepath.Clean(b.File) == mutants[i].File && b.From <= line && line <= b.To
			}) {
				ran = append(ran, u.Test)
			}
		}
		slices.Sort(ran)
		if !slices.Equal(ran, want) {
			t.Errorf("mutant %s on line %d: run by %q, want %q", diff, line, ran, want)
		}
	}
}

// Two runs of mutago give a mutant the same id, in another dir and after an
// edit of the tests (#657, #658): by it the detection map finds the answer
// of an earlier run.
func TestMutantIDsOutliveATestEdit(t *testing.T) {
	t.Parallel()
	ids := func(files map[string]string) []string {
		var out []string
		for _, m := range listed(t, ".", files) {
			out = append(out, m.ID)
		}
		slices.Sort(out)
		return out
	}
	before := absModule()
	before["calc_test.go"] = "package calc\n\nimport \"testing\"\n\nfunc TestIn(t *testing.T) { Abs(1) }\n\nfunc TestCut(t *testing.T) { Abs(3) }\n"
	after := absModule()
	after["calc_test.go"] = strings.Replace(before["calc_test.go"], "\nfunc TestCut(t *testing.T) { Abs(3) }\n", "", 1)

	first, second := ids(before), ids(after)

	if len(first) == 0 || slices.Contains(first, "") || len(slices.Compact(slices.Clone(first))) != len(first) || !slices.Equal(first, second) {
		t.Errorf("ids %q, then %q; want the same ids, one for each mutant", first, second)
	}
}

// Mutago also lists a mutant that leaves a variable without a use, and so
// does not compile. TestTheAdapterReadsACheckOnlyRunOfItsFiles of package
// passone has these two mutants as a listing written by hand.
func TestMutagoListsAMutantThatDoesNotCompile(t *testing.T) {
	t.Parallel()
	const src = "package a\n\nfunc Add(x, y int) int {\n\tok := false\n\tif x > 0 {\n\t\tok = true\n\t}\n\tif ok || y > 0 {\n\t\treturn x + y\n\t}\n\treturn 0\n}\n"

	mutants := listed(t, "a", map[string]string{"a/a.go": src})

	for _, want := range []struct {
		line          int
		mutator, diff string
	}{
		{8, "expression/remove", "+\tif false ||\n"}, // mutago breaks the line here
		{9, "arithmetic/base", "x - y"},
	} {
		if !slices.ContainsFunc(mutants, func(m lang.Mutant) bool {
			return m.File == "a/a.go" && m.Line == want.line && m.Mutator == want.mutator && strings.Contains(m.Diff, want.diff)
		}) {
			t.Errorf("no mutant %s with %q on line %d of a/a.go in %v", want.mutator, want.diff, want.line, mutants)
		}
	}
}
