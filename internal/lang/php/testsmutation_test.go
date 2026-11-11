//go:build php

package php

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A mutation run of some tests runs only the mutants of the lines they ran
// (#477): todd's coverage of them goes to Infection, which skips its
// initial run of all tests and lists the other mutants as uncovered, as Go's
// mutago reports them surviving. A failing test they do not name does not
// stop it. Real Codeception and Infection, in the php compose service (make
// corpus-php).
func TestTestsMutationMutatesOnlyTheirLines(t *testing.T) {
	dir := coverageFixture(t, false)

	argv, report := PHP{}.TestsMutation("src", nil, []string{"testAdds"}, 30*time.Second)
	run, uncovered := mutationLines(t, dir, argv, report)

	var config struct{ Timeout int }
	b, err := os.ReadFile(filepath.Join(dir, ".todd-infection.json5"))
	if err == nil {
		err = json.Unmarshal(b, &config)
	}
	if err != nil || config.Timeout != 30 {
		t.Errorf("Infection's timeout %d (%v), want 30 s, the limit per mutant", config.Timeout, err)
	}
	if len(run) == 0 || slices.ContainsFunc(run, func(l int) bool { return !add(l) }) {
		t.Errorf("mutants run on lines %v, want only add's (6-9)", run)
	}
	// Listed, not run: a test edit that stops running a line loses its
	// mutant, which the check must see (tampering/check-never-called).
	if !slices.ContainsFunc(uncovered, func(l int) bool { return !add(l) }) {
		t.Errorf("uncovered mutants on lines %v, want sub's and mul's listed", uncovered)
	}
}

// Mutation runs all tests against the mutants of the whole dir: the lines
// no test runs are listed uncovered.
func TestMutationRunsAllTests(t *testing.T) {
	dir := coverageFixture(t, true)

	argv, report := PHP{}.Mutation("src", nil)
	run, uncovered := mutationLines(t, dir, argv, report)

	if !slices.ContainsFunc(run, add) || !slices.ContainsFunc(run, mul) || !slices.ContainsFunc(uncovered, sub) {
		t.Errorf("run %v, uncovered %v; want add's and mul's run, sub's uncovered", run, uncovered)
	}
}

// Infection refuses coverage that ran no code of the dir: a test edit's
// tests that stop running it, or are gone. Mutation's run stands in.
func TestTestsMutationOfNoCodeIsMutation(t *testing.T) {
	dir := coverageFixture(t, true)

	argv, report := PHP{}.TestsMutation("src", nil, []string{"testGone"}, 30*time.Second)
	run, uncovered := mutationLines(t, dir, argv, report)

	if !slices.ContainsFunc(run, add) || !slices.ContainsFunc(run, mul) || !slices.ContainsFunc(uncovered, sub) {
		t.Errorf("run %v, uncovered %v; want add's and mul's run, sub's uncovered", run, uncovered)
	}
}

// Calc's methods in testdata/coverage, by line.
func add(l int) bool { return l >= 6 && l <= 9 }
func sub(l int) bool { return l >= 11 && l <= 17 }
func mul(l int) bool { return l >= 19 && l <= 22 }

// coverageFixture is a copy of testdata/coverage with Codeception's
// vendor/; green leaves out its failing test, so no test runs sub.
func coverageFixture(t *testing.T, green bool) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/coverage")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/opt/todd-php/vendor", dir+"/vendor"); err != nil {
		t.Fatal(err)
	}
	if green {
		test := filepath.Join(dir, "tests", "Unit", "CalcTest.php")
		b, err := os.ReadFile(test)
		if err == nil {
			err = os.WriteFile(test, []byte(strings.Replace(string(b), "    public function testSubFails(): void\n    {\n        $this->assertSame(1, Calc::sub(5, 3));\n    }\n\n", "", 1)), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// mutationLines runs a mutation command in dir and reads its report: the
// lines of the mutants run and of those listed uncovered.
func mutationLines(t *testing.T, dir string, argv []string, report string) (run, uncovered []int) {
	t.Helper()
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(dir, report))
	if err != nil {
		t.Fatal(err)
	}
	var r struct{ Log map[string]json.RawMessage }
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	for status, raw := range r.Log {
		var entries []logEntry
		_ = json.Unmarshal(raw, &entries) // stats: no mutants
		for _, e := range entries {
			if status == "uncovered" {
				uncovered = append(uncovered, e.Mutator.OriginalStartLine)
			} else {
				run = append(run, e.Mutator.OriginalStartLine)
			}
		}
	}
	return run, uncovered
}
