package result

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// An edit's check without a record finds its dirty tests since T0 (Q86,
// #560): a test file changed before todd's first check is not dirty.
func TestStateSinceT0(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": toyTest})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), toyMore)
	base.Of(git.Adapter{}, toy.Toy{}, root) // todd's first check: T0 has toyMore
	c := config()
	c.T0 = true
	var names [][]string

	_, problem := State(runwire.Kept, git.Adapter{}, namesSeen{names: &names}, c, root, map[string]string{"zero.toy": "zero() {\n\techo 1\n}\n"}, false)

	if problem != "" || len(names) == 0 || len(names[0]) != 0 {
		t.Errorf("dirty runs %v, %q; want the first to name no test", names, problem)
	}
}
