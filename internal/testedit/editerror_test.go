package testedit

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// emptyOldEdit is toyEdit whose test file edit fails on an empty old file,
// as Go's does on a new file's missing source.
type emptyOldEdit struct{ toyEdit }

func (k emptyOldEdit) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	if len(old) == 0 {
		return lang.TestFileEdit{}, errors.New("no package clause")
	}
	return k.toyEdit.TestFileEdit(old, new)
}

// An edit todd cannot read, like a new file without tests, reaches every
// test of the package (#1158): its init may change what they all run.
func TestRanTargetsEditUnread(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.toy"), toyCalc)
	writeFile(t, filepath.Join(root, "neg", "neg.toy"), toyNeg)
	cov := lang.CoverageMap{
		Packages: map[string]string{"e2e": "e2e"},
		Units: []lang.Unit{
			{Package: "e2e", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
			{Package: "e2e", Test: "test_neg", Ran: []lang.Block{{File: "neg/neg.toy", From: 2, To: 2}}},
		},
	}

	targets, _ := RanTargets(emptyOldEdit{}, root, cov, filepath.Join("e2e", "new_test.toy"), ". ./unused.toy\n")

	if len(targets) != 2 {
		t.Errorf("got %v; want the targets of both tests", targets)
	}
}
