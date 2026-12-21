//go:build php

package contract

import (
	"os/exec"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/php"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

var (
	multiplies = lang.Unit{Package: `Tests\Unit\CalcTest`, Test: "testMultiplies"}
	swapped    = lang.Unit{Package: `Tests\Unit\CalcTest`, Test: "testMultipliesSwapped"}
)

// A line only a data provider runs stands for the tests that use the
// provider, Codeception's attribute and the @dataProvider docblock alike,
// each method once across its data sets (#857). Lines a test runs itself,
// or none runs, are left out.
func TestStandingAnswerRows(t *testing.T) {
	dir := vendored(t, providers)
	a := php.PHP{}.StandingCommand([]lang.Line{{File: "src/Calc.php", Line: 18}, {File: "src/Calc.php", Line: 13}, {File: "src/Calc.php", Line: 8}})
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

	want := map[lang.Line]lang.Stand{{File: "src/Calc.php", Line: 18}: {Tests: []lang.Unit{multiplies, swapped}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v (%v), want %+v", got, err, want)
	}
}

// Through the runner, the provider-only line is covered by the map's units
// of the tests using the provider (#857).
func TestStandingCoversProviderLines(t *testing.T) {
	dir := vendored(t, providers)
	u := php.PHP{}.Units(0, nil)
	cmd := exec.Command(u.Argv[0], u.Argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	cov, err := php.PHP{}.ParseUnits(stdout)
	if err != nil {
		t.Fatal(err)
	}
	// The shadow copy leaves vendor out for the exec prefix to mount.
	c := runner.Config{Exec: runner.Exec{ExecPrefix: "ln -s /opt/todd-php/vendor vendor &&"}, TestTimeout: time.Minute}
	line := lang.Line{File: "src/Calc.php", Line: 18}

	covering, _, err := covcache.CoveringTests(cov, []lang.Line{line}, runner.Standing(toddignore.VCS, php.PHP{}, c, dir, nil))

	var names []lang.Unit
	for _, u := range covering[line] {
		names = append(names, lang.Unit{Package: u.Package, Test: u.Test})
	}
	if want := []lang.Unit{multiplies, swapped}; err != nil || !reflect.DeepEqual(names, want) {
		t.Errorf("got %+v (%v), want %+v", names, err, want)
	}
}
