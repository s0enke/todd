package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// usesLister is reachLister whose listing prints uses.txt.
type usesLister struct{ reachLister }

func (usesLister) DepsCommand() []string { return []string{"cat", "uses.txt"} }

// ignoresUses is a VCS port whose only ignored file is uses.txt; any
// other question panics.
type ignoresUses struct{ vcs.VCS }

func (ignoresUses) IgnoredBy(root, patterns string) map[string]bool {
	return map[string]bool{"uses.txt": true}
}

// ListReachBuiltBy asks the port it is given which files to leave out of
// the shadow it lists (#1686): with uses.txt ignored, the listing fails and
// the reach is unknown.
func TestListReachBuiltByAsksItsPort(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\n",
		"uses.txt":      "# uses lib\n",
	})
	c := runner.Config{TestTimeout: time.Minute}

	reach, built := ListReachBuiltBy(ignoresUses{}, usesLister{}, c, root, "calc_test.toy", ". ./calc.toy\n", []string{"."})

	if reach != nil || built != nil {
		t.Errorf("reach %v, built %v; want unknown without uses.txt", reach, built)
	}
}
