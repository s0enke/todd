package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// partReachLister is reachLister whose listing prints part of its output,
// then fails: as go list on a package it cannot load.
type partReachLister struct{ reachLister }

func (partReachLister) DepsCommand() []string {
	return []string{"sh", "-c", "cat calc_test.toy; exit 3"}
}

// A listing that fails after printing gives no reach (#1390): unknown,
// never the reach read from its partial output (roborev 983).
func TestListReachOfAListingFailedAfterOutputIsNone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc_test.toy": ". ./calc.toy\n"})
	c := runner.Config{TestTimeout: time.Minute}

	if reach := ListReachBy(git.Adapter{}, partReachLister{}, c, root, "calc_test.toy", "# uses lib\n", []string{"."}); reach != nil {
		t.Errorf("reach %v, want none", reach)
	}
}
