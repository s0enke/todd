//go:build php

package contract

import (
	"cmp"
	"maps"
	"os/exec"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/php"
)

// Suites, as TODD_PHP_SUITES names them (#286), are the only ones
// Codeception runs: horst's tests run in neither the test command, a units
// run nor the coverage map's run, the paths a checkpoint and the next one
// take. With no Suites, every suite runs.
func TestSuitesRunOnlyTheirTests(t *testing.T) {
	adds, fails := lang.UnitID{`Tests\Unit\CalcTest`, "testAdds"}, lang.UnitID{`Tests\horst\FailTest`, "testFails"}
	files := map[string]string{
		"tests/Unit/CalcTest.php":  "<?php\nnamespace Tests\\Unit;\n\nfinal class CalcTest extends \\Codeception\\Test\\Unit\n{\n    public function testAdds(): void\n    {\n        $this->assertSame(5, 2 + 3);\n    }\n}\n",
		"tests/horst.suite.yml":    "actor: UnitTester\nmodules:\n  enabled: [Asserts]\n",
		"tests/horst/FailTest.php": "<?php\nnamespace Tests\\horst;\n\nfinal class FailTest extends \\Codeception\\Test\\Unit\n{\n    public function testFails(): void\n    {\n        $this->fail('horst ran');\n    }\n}\n",
	}
	unit := php.PHP{Suites: "Unit"}
	for _, c := range []struct {
		name string
		argv []string
		want []lang.UnitID
	}{
		{"test command", unit.TestCommand(0), []lang.UnitID{adds}},
		{"units", unit.UnitsCommand(nil, []lang.Unit{{Package: adds[0], Test: adds[1]}, {Package: fails[0]}}), []lang.UnitID{adds}},
		{"every suite", php.PHP{}.TestCommand(0), []lang.UnitID{adds, fails}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := vendored(t, files)
			cmd := exec.Command(c.argv[0], c.argv[1:]...)
			cmd.Dir = dir
			stdout, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			got := slices.SortedFunc(maps.Keys(unit.UnitResults(stdout)), func(a, b lang.UnitID) int {
				return cmp.Compare(a[0]+":"+a[1], b[0]+":"+b[1])
			})
			if !slices.Equal(got, c.want) {
				t.Errorf("ran %v, want %v", got, c.want)
			}
		})
	}
	t.Run("map", func(t *testing.T) {
		dir := vendored(t, files)
		a := unit.Units(0, nil)
		cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
		cmd.Dir = dir
		stdout, _ := cmd.Output()

		m, err := unit.ParseUnits(stdout)

		var got []lang.UnitID
		for _, u := range m.Units {
			got = append(got, lang.UnitID{u.Package, u.Test})
		}
		if err != nil || !slices.Equal(got, []lang.UnitID{adds}) {
			t.Errorf("mapped %v (%v), want only %v", got, err, adds)
		}
	})
}
