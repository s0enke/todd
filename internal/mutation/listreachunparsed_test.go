package mutation

import (
	"errors"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// unparsedReachLister is reachLister whose listing output does not parse.
type unparsedReachLister struct{ reachLister }

func (unparsedReachLister) TestDeps([]byte, string) (map[string]bool, error) {
	return map[string]bool{".": true}, errors.New("unparsable listing")
}

func (u unparsedReachLister) TestDepDirs(stdout []byte, dir string) (map[string]bool, error) {
	return u.TestDeps(stdout, dir)
}

// A listing whose output does not parse gives no reach (#1390): unknown,
// never the part read before the error.
func TestListReachOfAnUnparsedListingIsNone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc_test.toy": ". ./calc.toy\n"})
	c := runner.Config{TestTimeout: time.Minute}

	if reach := ListReachBy(git.Adapter{}, unparsedReachLister{}, c, root, "calc_test.toy", "# uses lib\n", []string{"."}); reach != nil {
		t.Errorf("reach %v, want none", reach)
	}
}
