package testedit

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// An edit that changes none of a file's tests and nothing else they use, like
// removing an import no test uses, reaches no test: RanTargets gives no
// target, not every test of the package (#1158).
func TestRanTargetsNoTestChanged(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.toy"), toyCalc)
	writeFile(t, filepath.Join(root, "neg", "neg.toy"), toyNeg)
	tests := "test_add() {\n\t:\n}\ntest_neg() {\n\t:\n}\n"
	writeFile(t, filepath.Join(root, "e2e", "e2e_test.toy"), ". ./unused.toy\n"+tests)
	cov := lang.CoverageMap{
		Packages: map[string]string{"e2e": "e2e"},
		Units: []lang.Unit{
			{Package: "e2e", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
			{Package: "e2e", Test: "test_neg", Ran: []lang.Block{{File: "neg/neg.toy", From: 2, To: 2}}},
		},
	}
	k := toyEdit{e: lang.TestFileEdit{}} // the dropped line is no helper, decl or other change

	targets, sources := RanTargets(k, root, cov, filepath.Join("e2e", "e2e_test.toy"), tests)

	if len(targets) != 0 || len(sources) != 0 {
		t.Errorf("got %v, sources %v; want none: no test changed", targets, sources)
	}
}
