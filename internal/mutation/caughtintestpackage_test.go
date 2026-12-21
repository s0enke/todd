package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A mutant whose units all sit in one test package goes into that package's
// pass-one run, whatever package its file is in (#1148): calc.toy's mutant,
// tested only from other, runs in other's run, and the report decides it.
func TestCaughtInPassOneTestPackage(t *testing.T) {
	root := caughtInRoot(t)
	m := caughtInMutant("m1")
	c := runner.LoadConfig()
	c.PassOne = true
	l := newCaughtPassOne("printf 'k m1\\n' > report")

	got, problem := Caught(toddignore.VCS, l, c, map[string]string{".": ".", "other": "other"}, root, nil, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: "other", Test: "test_weak"}}
	})

	if problem != "" || !slices.Equal(got, []bool{true}) || !slices.Equal(*l.pkgs, []string{"other"}) {
		t.Errorf("caught %v, problem %q, runs of packages %v; want [true] from one run of other", got, problem, *l.pkgs)
	}
}
