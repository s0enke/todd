package toy

import (
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// The coverage map's run follows a test into the bash it starts (#783): a
// script the test runs as a child process counts as run by the test, line
// by line, as Go's coverage sees a binary a test runs.
func TestUnitsSeeAChildProcess(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"neg_test.toy":    "test_neg_script() {\n\t[ \"$(bash ./cmd/neg/neg.toy 3)\" = -3 ]\n}\n",
		"cmd/neg/neg.toy": "neg() {\n\techo $((0 - $1))\n}\nneg \"$1\"\n",
	} {
		fixture.WriteFile(t, filepath.Join(dir, name), src)
	}
	a := Toy{}.Units(0, nil)
	cmd := exec.Command(a.Argv[0], a.Argv[1:]...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v", out, err)
	}

	m, err := Toy{}.ParseUnits(out)

	var ran []lang.Block
	for _, u := range m.Units {
		if u.Test == "test_neg_script" {
			ran = u.Ran
		}
	}
	if err != nil || !slices.Contains(ran, lang.Block{File: "cmd/neg/neg.toy", From: 2, To: 2}) {
		t.Errorf("test_neg_script ran %v (%v), want cmd/neg/neg.toy line 2 among them", ran, err)
	}
}
