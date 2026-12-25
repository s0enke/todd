//go:build php

package contract

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/php"
)

// diffProject has coverageCalc as src/Calc.php and a second file in src;
// its tests run add and mul, no test runs sub.
var diffProject = map[string]string{
	"tests/Unit/CalcTest.php": "<?php\nnamespace Tests\\Unit;\n\nrequire_once __DIR__ . '/../../src/Calc.php';\n\nuse Kata\\Calc;\n\nfinal class CalcTest extends \\Codeception\\Test\\Unit\n{\n" +
		"    public function testAdds(): void\n    {\n        $this->assertSame(5, Calc::add(2, 3));\n    }\n\n" +
		"    public function testMultiplies(): void\n    {\n        $this->assertSame(6, Calc::mul(2, 3));\n    }\n}\n",
	"src/Calc.php":  coverageCalc,
	"src/Other.php": "<?php\nnamespace Kata;\n\nfinal class Other\n{\n    public static function twice(int $a): int\n    {\n        return $a * 2;\n    }\n}\n",
}

// A production edit to one file of a dir of several mutates only its
// changed lines (#492, ADR 0010): Infection's diff mode in the base repo
// the cycle builds around the run; with all tests, a changed line no test
// runs has its mutants listed uncovered. If the tests a run selected ran
// no line of the diff, Infection exits 0 with no log and lists no mutant,
// not even the uncovered ones; then today's run of the whole dir stands
// in, so no mutant goes unseen.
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
			root := fixture.Committed(t, codeception(diffProject))
			edit := map[string]string{"src/Calc.php": strings.Replace(coverageCalc, tc.old, tc.new, 1)}

			l, set := cycle.Diffing(git.Adapter{}, php.PHP{}, root, cycle.Rev("HEAD"), edit)

			shadow := t.TempDir() // as todd's shadow copy: the project without .git, the edit set, vendor linked
			for name, content := range codeception(diffProject) {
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
