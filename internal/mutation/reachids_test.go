package mutation

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// reached is ided with ids from the test code a test reaches (reachIDer):
// it keeps the sources it is given in srcs.
type reached struct {
	ided
	srcs *map[string]string
}

func (r reached) ReachTestIDs(srcs map[string]string, _ []lang.Shape) (map[string]string, bool) {
	*r.srcs = srcs
	return map[string]string{"test_add": "reached"}, true
}

// An adapter that gives ids by reach (#699) gets the package's test files,
// with the edit's in place, and its ids are the package's.
func TestPackageTestIDsByReach(t *testing.T) {
	edited := ". ./calc.toy\ntest_add() {\n\tadd 1 1\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":           "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":      ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
		"sub/other_test.toy": "test_other() {\n\t:\n}\n",
	})
	var srcs map[string]string
	r := reached{srcs: &srcs}

	ids, ok := packageTestIDs(base.Kept, r, r, root, ".", map[string]string{"calc_test.toy": edited})

	if want := map[string]string{"test_add": "reached"}; !ok || !maps.Equal(ids, want) {
		t.Errorf("ids %v, ok %v; want %v, ok", ids, ok, want)
	}
	if want := map[string]string{"calc_test.toy": edited}; !maps.Equal(srcs, want) {
		t.Errorf("reach got %v, want the package's test files %v", srcs, want)
	}
}
