//go:build php

package contract

import (
	"os/exec"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/php"
)

// The coverage map's run asked for no unit runs no test, not every test, and
// still gives a map (#2065).
func TestUnitsOfNoneRunsNoTest(t *testing.T) {
	dir := vendored(t, coverage(false))
	a := php.PHP{}.Units(0, []lang.Unit{})
	cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
	cmd.Dir = dir
	stdout, runErr := cmd.Output()

	m, err := php.PHP{}.ParseUnits(stdout)

	if runErr != nil || err != nil || len(m.Units) != 0 { // a run of testSubFails fails
		t.Errorf("run error %v, got %+v, %v; want no unit", runErr, m.Units, err)
	}
}
