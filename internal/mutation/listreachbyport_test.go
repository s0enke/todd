package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/runner"
)

// ListReachBy asks the port it is given which files to leave out of the
// shadow it lists (#1686): with uses.txt ignored, the listing fails and the
// reach is unknown.
func TestListReachByAsksItsPort(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\n",
		"uses.txt":      "# uses lib\n",
	})
	c := runner.Config{TestTimeout: time.Minute}

	if reach := ListReachBy(ignoresUses{}, usesLister{}, c, root, "calc_test.toy", ". ./calc.toy\n", []string{"."}); reach != nil {
		t.Errorf("reach %v; want unknown without uses.txt", reach)
	}
}
