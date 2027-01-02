package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/runner"
)

// hear makes c emit its events to the memory that it returns, and to no file
// that TODD_METRICS names (#1884).
func hear(c *runner.Config) *domaineventtest.Memory {
	heard := &domaineventtest.Memory{}
	c.Events, c.Metrics = heard, ""
	return heard
}

// eventsOf are the events of type E that heard has, in the order heard.
func eventsOf[E domainevent.Event](heard *domaineventtest.Memory) []E {
	var out []E
	for _, e := range heard.Events() {
		if of, ok := e.(E); ok {
			out = append(out, of)
		}
	}
	return out
}

// mapAnswers are the answers of the detection map that heard has, in the
// order heard: "store hit" or "store miss", and the key.
func mapAnswers(heard *domaineventtest.Memory) []string {
	var answers []string
	for _, e := range heard.Events() {
		switch e := e.(type) {
		case domainevent.DetectionMapHit:
			answers = append(answers, "store hit "+e.Key)
		case domainevent.DetectionMapMissed:
			answers = append(answers, "store miss "+e.Key)
		}
	}
	return answers
}

// wantHelperRuns checks that pass one ran, and each run by the helper, with no
// reason against it.
func wantHelperRuns(t *testing.T, heard *domaineventtest.Memory) {
	t.Helper()
	runs := eventsOf[domainevent.PassOneRunPlanned](heard)
	if len(runs) == 0 {
		t.Error("no pass 1 run")
	}
	for _, r := range runs {
		if r.Path != "helper" || r.PreambleWhy != "" {
			t.Errorf("pass 1 run %+v; want the helper's, with no reason", r)
		}
	}
}
