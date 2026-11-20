//go:build php

package php

import (
	"os"
	"os/exec"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A class file the autoloader loads on a provider's first use gives the
// providers answer only the lines that provider ran (#857, #856): not its
// top-level statement, class, constant or property default. It rests on
// Codeception's loader running every provider while it loads the tests,
// before any answer window opens; this pins that.
func TestStandingAnswerAutoloadedClass(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/autoload")); err != nil {
		t.Fatal(err)
	}
	var lines []lang.Line
	for n := 1; n <= 20; n++ {
		lines = append(lines, lang.Line{File: "src/Calc.php", Line: n})
	}
	a := PHP{}.StandingCommand(lines)
	if err := runner.WriteFiles(dir, a.Files); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	got, err := PHP{}.ParseStanding(stdout)

	want := map[lang.Line]lang.Stand{{File: "src/Calc.php", Line: 18}: {Tests: []lang.Unit{{Package: `Tests\Unit\CalcTest`, Test: "testMultiplies"}}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v (%v), want %+v", got, err, want)
	}
}
