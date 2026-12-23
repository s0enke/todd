package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// One changed test file has nothing to share: it keeps its own pass one, so
// a problem of it doesn't run twice (#1799).
func TestSharedRunOfOneFileIsItsOwn(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": sinceCalc})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
	}}
	fake := &sharedRunFake{}

	run := sharedRun(fake, toy.Toy{}, runner.Config{}, root, map[string]string{}, cov, []editedTests{{".", []string{"test_add"}}})

	if run != lastGreenRun(fake) || len(fake.targets) != 0 {
		t.Errorf("got %#v after %d pass ones, want the file's own run after none", run, len(fake.targets))
	}
}
