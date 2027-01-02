package todd_test

import (
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// eventsOf are the events of type E that heard has, in the order heard.
func eventsOf[E domainevent.Event](heard *domaineventtest.Memory) []E {
	var es []E
	for _, e := range heard.Events() {
		if e, ok := e.(E); ok {
			es = append(es, e)
		}
	}
	return es
}

// reachReused counts the detection map's hits under the reach's key that
// heard has.
func reachReused(heard *domaineventtest.Memory) int {
	n := 0
	for _, hit := range eventsOf[domainevent.DetectionMapHit](heard) {
		if hit.Key == "reach" {
			n++
		}
	}
	return n
}

// toyCheckHeard is the verdict of `todd check` in-process on the toy adapter,
// with the events of the check.
func toyCheckHeard(t *testing.T, root, file, content string) (judge.Verdict, *domaineventtest.Memory) {
	t.Helper()
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=60s"})
	heard := &domaineventtest.Memory{}
	c.Events = heard
	return check.Check(runwire.Broker, runwire.Kept, gitAdapter, toy.Toy{}, c, root, file, content), heard
}
