package vcstest

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// answersWith answers Ignored with no path and Differs with false, each with
// err.
type answersWith struct {
	vcs.VCS
	err error
}

func (a answersWith) Ignored(string) ([]string, error) { return nil, a.err }

func (a answersWith) Differs(_, _, _ string) (bool, error) { return false, a.err }

// The Check of an Ignored or a Differs row tells an error that the row does
// not want, and a missing one that it wants (#2163).
func TestChecksTellAWrongError(t *testing.T) {
	for _, err := range []error{nil, errors.New("fatal: a lock")} {
		for _, fails := range []bool{false, true} {
			v, right := answersWith{err: err}, fails == (err != nil)
			if got := (PathsRow{Fails: fails}).CheckIgnored(v, "/repo"); (got == nil) != right {
				t.Errorf("Ignored answers the error %v, the row wants one: %v; got %v", err, fails, got)
			}
			if got := (DiffersRow{RevName: "HEAD", Fails: fails}).Check(v, "/repo", Revs{}); (got == nil) != right {
				t.Errorf("Differs answers the error %v, the row wants one: %v; got %v", err, fails, got)
			}
		}
	}
}
