package base

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// unparsedMarks is toy whose test packages don't parse from its listing.
type unparsedMarks struct{ toy.Toy }

func (unparsedMarks) ParseTestPackages([]byte) ([]string, error) {
	return nil, errors.New("no marks")
}

// A listing whose test packages don't parse is a failed listing (#1684):
// no deps, so a map's reader lists again instead of reading "no marks".
func TestDepsOfAListingWhoseMarksDontParse(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root, m := vcstest.Committed(t, map[string]string{"calc.toy": add})

	d, marks := deps(m, unparsedMarks{}, runner.LoadConfig(), root, nil)

	if d != nil || marks != nil {
		t.Errorf("deps %v, marks %v; want none", d, marks)
	}
}
