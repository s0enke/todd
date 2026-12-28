//go:build php

package contract

import (
	"archive/tar"
	"bytes"
	"encoding/xml"
	"os/exec"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/php"
)

// The coverage map's run asked for no unit runs no test, not every test, and
// still gives a map (#2065). Codeception wrote its report: ParseUnits takes a
// run that crashed for one of no unit too.
func TestUnitsOfNoneRunsNoTest(t *testing.T) {
	dir := vendored(t, coverage(false))
	a := php.PHP{}.Units(0, []lang.Unit{})
	cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, runErr := cmd.Output()

	m, err := php.PHP{}.ParseUnits(stdout)

	if runErr != nil || err != nil || len(m.Units) != 0 {
		t.Errorf("run error %v, got %+v, %v; want no unit", runErr, m.Units, err)
	}
	var report struct {
		XMLName xml.Name `xml:"testsuites"`
	}
	files := tar.NewReader(bytes.NewReader(stdout))
	h, err := files.Next()
	for err == nil && h.Name != "./junit.xml" {
		h, err = files.Next()
	}
	if err == nil {
		err = xml.NewDecoder(files).Decode(&report)
	}
	if err != nil {
		t.Errorf("no JUnit report: %v; Codeception printed:\n%s", err, stderr.String())
	}
}
