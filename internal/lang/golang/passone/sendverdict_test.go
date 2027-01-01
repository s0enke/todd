package main

import (
	"errors"
	"slices"
	"testing"
)

// verdictWrites keeps each write apart; with err set, every write fails.
type verdictWrites struct {
	got []string
	err error
}

func (w *verdictWrites) Write(p []byte) (int, error) {
	w.got = append(w.got, string(p))
	return len(p), w.err
}

// Each final verdict is one stream event of the kind verdict (#1811): one
// line in one write call, with the listing entry of the mutant and, when it
// is known, the test that caught it (#2134).
func TestWriteVerdict(t *testing.T) {
	w := &verdictWrites{}
	failed := func(problem string) { t.Errorf("failed with %q", problem) }

	writeVerdict(w, "killed", raw(`{"ID":"a","Diff":"x\ny"}`), "TestA", failed)
	writeVerdict(w, "escaped", raw(`{"ID":"b"}`), "", failed)

	want := []string{
		`{"verdict":{"verdict":"killed","entry":{"ID":"a","Diff":"x\ny"},"test":"TestA"}}` + "\n",
		`{"verdict":{"verdict":"escaped","entry":{"ID":"b"}}}` + "\n",
	}
	if !slices.Equal(w.got, want) {
		t.Errorf("writes %q, want %q", w.got, want)
	}
}

// A verdict that cannot be written ends the helper with a problem (#1811), as
// each stream event does.
func TestWriteVerdictFails(t *testing.T) {
	var problems []string

	writeVerdict(&verdictWrites{err: errors.New("disk full")}, "killed", raw(`{"ID":"a"}`), "", func(problem string) { problems = append(problems, problem) })

	if !slices.Equal(problems, []string{"todd: could not write a stream event: disk full"}) {
		t.Errorf("problems %q, want the one of the failed write", problems)
	}
}
