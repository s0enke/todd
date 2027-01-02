package start

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// failing is toy whose coverage run has one test that passes and one that
// fails. It lists no packages.
type failing struct{ toy.Toy }

func (failing) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"printf", "%s", passes + "fail test_sub\n"}}
}

func (failing) DepsCommand() []string { return []string{"true"} }

// A start on an unseen tree with a failing test is red, and its record is the
// base of the next check, as a last green is: that check makes no start, and
// what changed since is told against the tree of the red start (#1703).
func TestARedStartIsTheBaseOfTheNextCheck(t *testing.T) {
	eachVCS(t, calc(add), func(t *testing.T, root string, vcs vcstest.Memory) {
		c := ownCache(t)
		was{record: calc(sub)}.save(t, root)

		got, started, problem := Before(runwire.Broker, runwire.Kept, vcs, failing{}, c, root)

		if !started || problem != "" || got.Result != lang.Red {
			t.Fatalf("got %+v, started %v, problem %q; want a red start", got, started, problem)
		}
		read := c
		read.Read = base.DiskFiles(vcs, failing{}, root)
		After(vcs, failing{}, read, root, "calc.toy", sub, true)
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), sub)
		if got, started, problem := Before(runwire.Broker, runwire.Kept, vcs, failing{}, c, root); started || problem != "" {
			t.Errorf("the next check: got %+v, started %v, problem %q; want no start", got, started, problem)
		}
		since := base.For(vcs, failing{}, root, c)
		if b, err := since.File(vcs, root, "calc.toy"); err != nil || string(b) != add {
			t.Errorf("the base has calc.toy %q (%v), want that of the start %q", b, err, add)
		}
		if changed := since.ChangedBy(vcs, root); !slices.Equal(changed, []string{"calc.toy"}) {
			t.Errorf("changed since the base: %v, want calc.toy", changed)
		}
		if units, want := keptOf(root).units(), map[lang.UnitID]bool{{".", "test_add"}: true, {".", "test_sub"}: false}; !maps.Equal(units, want) {
			t.Errorf("the map of the base has the units %v, want %v", units, want)
		}
	})
}
