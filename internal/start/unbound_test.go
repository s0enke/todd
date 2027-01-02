package start

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// unbound is unmapped whose adapter has no answer for the bindings.
type unbound struct{ unmapped }

func (unbound) BindingsCommand() *lang.Analysis { return &lang.Analysis{Argv: []string{"false"}} }

func (unbound) ParseBindings([]byte) (lang.Bindings, error) { return nil, errors.New("no answer") }

// A tree without an answer for its bindings is no start: no test runs, also
// not plainly, and nothing is written (#2231).
func TestBeforeOfATreeWithoutBindingsRunsNoTest(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, calc(add))
	was{calc(sub), calc(sub)}.save(t, root)
	before := keptOf(root)
	l := unbound{unmapped{cov: []string{"false"}, plain: []string{"echo", "pass test_add"}, runs: new([]string)}}

	got, started, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root)

	if started || !strings.Contains(problem, "bindings") || !reflect.DeepEqual(got, judge.State{}) {
		t.Errorf("got %+v, started %v, problem %q; want only the problem of the bindings", got, started, problem)
	}
	if after := keptOf(root); !reflect.DeepEqual(after, before) || startLines(t, c) != nil {
		t.Errorf("kept %+v, lines %v; want all as before: %+v", after, startLines(t, c), before)
	}
	if len(*l.runs) != 0 {
		t.Errorf("ran %q, want no run", *l.runs)
	}
}
