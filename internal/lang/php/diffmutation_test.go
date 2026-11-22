//go:build php

package php

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// diffCalc is Calc of the diff-mode project; its methods are at the lines
// add, sub and mul name.
const diffCalc = "<?php\nnamespace Kata;\n\nfinal class Calc\n{\n" +
	"    public static function add(int $a, int $b): int\n    {\n        return $a + $b;\n    }\n\n" +
	"    public static function sub(int $a, int $b): int\n    {\n        if ($a < 0) {\n            return 0;\n        }\n        return $a - $b;\n    }\n\n" +
	"    public static function mul(int $a, int $b): int\n    {\n        return $a * $b;\n    }\n}\n"

// diffProject is a Codeception project with calc as src/Calc.php and a
// second file in src; its tests run add and mul, no test runs sub.
func diffProject(calc string) map[string]string {
	return map[string]string{
		"codeception.yml":              "namespace: Tests\nsupport_namespace: Support\npaths:\n  tests: tests\n  output: tests/_output\n  data: tests/Support/Data\n  support: tests/Support\n  envs: tests/_envs\nactor_suffix: Tester\n",
		"tests/Unit.suite.yml":         "actor: UnitTester\nmodules:\n  enabled: [Asserts]\n",
		"tests/Support/UnitTester.php": "<?php\nnamespace Tests\\Support;\n\nclass UnitTester extends \\Codeception\\Actor\n{\n    use _generated\\UnitTesterActions;\n}\n",
		"tests/Unit/CalcTest.php": "<?php\nnamespace Tests\\Unit;\n\nrequire_once __DIR__ . '/../../src/Calc.php';\n\nuse Kata\\Calc;\n\nfinal class CalcTest extends \\Codeception\\Test\\Unit\n{\n" +
			"    public function testAdds(): void\n    {\n        $this->assertSame(5, Calc::add(2, 3));\n    }\n\n" +
			"    public function testMultiplies(): void\n    {\n        $this->assertSame(6, Calc::mul(2, 3));\n    }\n}\n",
		"src/Calc.php":  calc,
		"src/Other.php": "<?php\nnamespace Kata;\n\nfinal class Other\n{\n    public static function twice(int $a): int\n    {\n        return $a * 2;\n    }\n}\n",
	}
}

// A production edit to one file of a dir of several mutates only its
// changed lines (#492, ADR 0010): Infection's diff mode in the base repo
// the cycle builds around the run; with all tests, a changed line no test
// runs has its mutants listed uncovered. If the tests a run selected ran
// no line of the diff, Infection exits 0 with no log and lists no mutant,
// not even the uncovered ones; then today's run of the whole dir stands
// in, so no mutant goes unseen. Real Codeception and Infection, in the php
// compose service (make corpus-php).
func TestDiffMutationMutatesOnlyTheChangedLines(t *testing.T) {
	allTests := func(l lang.Language) ([]string, string) { return l.Mutation("src", nil) }
	onlyMul := func(run, uncovered []int) bool {
		return len(run) > 0 && !slices.ContainsFunc(append(run, uncovered...), func(l int) bool { return !mul(l) })
	}
	subUncovered := func(run, uncovered []int) bool {
		return len(run) == 0 && len(uncovered) > 0 && !slices.ContainsFunc(uncovered, func(l int) bool { return !sub(l) })
	}
	wholeDir := func(run, uncovered []int) bool {
		return slices.ContainsFunc(run, add) && slices.ContainsFunc(run, mul) && slices.ContainsFunc(uncovered, sub)
	}
	for _, tc := range []struct {
		name     string
		old, new string // the edit of Calc.php
		run      func(l lang.Language) ([]string, string)
		want     func(run, uncovered []int) bool
		what     string
	}{
		{"all tests", "$a * $b", "$b * $a", allTests, onlyMul, "some, all of them mul's (19-22)"},
		{"a line no test runs", "$a - $b", "$b - $a", allTests, subUncovered, "none run, sub's (11-17) uncovered"},
		{"the selected tests run none of the diff", "$a * $b", "$b * $a", func(l lang.Language) ([]string, string) {
			return l.(lang.TestsMutator).TestsMutation("src", nil, []string{"testGone"}, 30*time.Second)
		}, wholeDir, "the whole dir's: add's and mul's run, sub's uncovered"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, diffProject(diffCalc))
			edit := map[string]string{"src/Calc.php": strings.Replace(diffCalc, tc.old, tc.new, 1)}

			l, set := cycle.Diffing(PHP{}, root, cycle.Rev("HEAD"), edit)

			shadow := t.TempDir() // as todd's shadow copy: the project without .git, the edit set, vendor linked
			for name, content := range diffProject(diffCalc) {
				fixture.WriteFile(t, filepath.Join(shadow, name), content)
			}
			for name, content := range set {
				fixture.WriteFile(t, filepath.Join(shadow, name), content)
			}
			if err := os.Symlink("/opt/todd-php/vendor", filepath.Join(shadow, "vendor")); err != nil {
				t.Fatal(err)
			}
			argv, report := tc.run(l)
			run, uncovered := mutationLines(t, shadow, argv, report)

			if !tc.want(run, uncovered) {
				t.Errorf("mutants run on lines %v, uncovered %v; want %s", run, uncovered, tc.what)
			}
		})
	}
}
