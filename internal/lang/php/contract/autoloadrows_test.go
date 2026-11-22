//go:build php

package contract

import (
	"os/exec"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/runner"
)

// A class file the autoloader loads on a provider's first use gives the
// providers answer only the lines that provider ran (#857, #856): not its
// top-level statement or class. It rests on Codeception's loader running
// every provider while it loads the tests, before any answer window opens;
// this pins that. Its constant and property default are the parser's
// (uses.php): THREE stands for line 18, $seed is used by nothing.
func TestStandingAnswerAutoloadedClass(t *testing.T) {
	dir := fixture.Committed(t, codeception(autoload))
	var lines []lang.Line
	for n := 1; n <= 20; n++ {
		lines = append(lines, lang.Line{File: "src/Calc.php", Line: n})
	}
	a := php.PHP{}.StandingCommand(lines)
	if err := runner.WriteFiles(dir, a.Files); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	got, err := php.PHP{}.ParseStanding(stdout)

	want := map[lang.Line]lang.Stand{
		{File: "src/Calc.php", Line: 8}:  {Lines: []lang.Line{{File: "src/Calc.php", Line: 18}}, Tests: []lang.Unit{}},
		{File: "src/Calc.php", Line: 9}:  {Lines: []lang.Line{}, Tests: []lang.Unit{}},
		{File: "src/Calc.php", Line: 18}: {Tests: []lang.Unit{{Package: `Tests\Unit\CalcTest`, Test: "testMultiplies"}}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v (%v), want %+v", got, err, want)
	}
}
