package main

import (
	"errors"
	"slices"
	"testing"
)

// eventWrites keeps each write apart; with err set, every write fails.
type eventWrites struct {
	got []string
	err error
}

func (w *eventWrites) Write(p []byte) (int, error) {
	w.got = append(w.got, string(p))
	return len(p), w.err
}

// Each stream event is one line in one write call (#1807): a JSON object
// whose one key names its kind.
func TestWriteEvent(t *testing.T) {
	w := &eventWrites{}
	failed := func(problem string) { t.Errorf("failed with %q", problem) }

	writeEvent(w, "progress", map[string]any{"event": "start", "mutants": 3}, failed)
	writeEvent(w, "progress", map[string]any{"event": "progress", "mutant": "a\nb"}, failed)

	want := []string{
		`{"progress":{"event":"start","mutants":3}}` + "\n",
		`{"progress":{"event":"progress","mutant":"a\nb"}}` + "\n",
	}
	if !slices.Equal(w.got, want) {
		t.Errorf("writes %q, want %q", w.got, want)
	}
}

// A failed write of a stream event ends the helper with a problem that names
// the cause (#1807): todd must not wait for a run whose answers are lost.
func TestWriteEventFails(t *testing.T) {
	var problems []string

	writeEvent(&eventWrites{err: errors.New("disk full")}, "progress", map[string]any{}, func(problem string) { problems = append(problems, problem) })

	if !slices.Equal(problems, []string{"todd: could not write a stream event: disk full"}) {
		t.Errorf("problems %q, want the one of the failed write", problems)
	}
}
