package check

import (
	"slices"
	"sync"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// CheckEvents is Check with the domain events of its run, in the order they
// happened (#1874): of a check that its deadline stopped, the events so far.
func CheckEvents(broker runner.MapsBroker, kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) (judge.Verdict, []domainevent.Event) {
	return recorded(c, func(c runner.Config) judge.Verdict {
		return Check(broker, kept, vcs, l, c, root, file, content)
	})
}

// recorded is the verdict of check, run with c, and the domain events that it
// emitted until then. The listener of c hears them too.
func recorded(c runner.Config, check func(runner.Config) judge.Verdict) (judge.Verdict, []domainevent.Event) {
	r := &recorder{next: c.Events}
	c.Events = r
	v := check(c)
	return v, r.soFar()
}

// recorder keeps the domain events it hears and hands each one on to next, if
// there is one. Parallel runs emit, and after the deadline the work that the
// check left behind does too.
type recorder struct {
	next   domainevent.Listener
	mu     sync.Mutex
	events []domainevent.Event
}

func (r *recorder) Hear(of domainevent.Origin, e domainevent.Event) {
	r.mu.Lock()
	r.events = append(r.events, e)
	r.mu.Unlock()
	if r.next != nil {
		r.next.Hear(of, e)
	}
}

// soFar is a copy of the events heard until now.
func (r *recorder) soFar() []domainevent.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.events)
}
