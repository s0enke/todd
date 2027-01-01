package outcomes_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/outcomes"
)

// The detection map's keys see the production code only (#657, Q94): a
// changed test file keeps them, a changed production file misses. The
// check they come from keeps its own keys.
func TestProductionLeavesTestsOut(t *testing.T) {
	root, dir := project(t), filepath.Join(t.TempDir(), "outcomes")
	test := func(path string) bool { return strings.HasSuffix(path, "_test.go") }
	start := func() *outcomes.Check {
		return outcomes.Start(dir, adapter{}, outcomes.Run{Root: root}, toolchain("go1.26.6"))
	}
	first := start()
	first.PutReport(nil, mutago, []byte("run"))
	first.Production(test).PutReport(nil, mutago, []byte("entry"))

	if got, _, ok := first.ReportFrom(nil, mutago); !ok || string(got) != "run" {
		t.Errorf("the check's own key: got %q (hit %v), want the run", got, ok)
	}
	write(t, root, "calc_test.go", "package calc // changed\n")
	if got, _, ok := start().Production(test).ReportFrom(nil, mutago); !ok || string(got) != "entry" {
		t.Errorf("a test file changed: got %q (hit %v), want the entry", got, ok)
	}
	write(t, root, "calc.go", "package calc // changed\n")
	if _, _, ok := start().Production(test).ReportFrom(nil, mutago); ok {
		t.Error("a production file changed: want a miss")
	}
	var off *outcomes.Check
	if off.Production(test) != nil {
		t.Error("no outcome cache: want none")
	}
}
