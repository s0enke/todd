package runner

import "sync"

// Attempt is one run a check makes at most once, with its problem.
type Attempt struct {
	once    sync.Once
	problem string
}

// Do is run's problem, "" for none, from the first call; nil runs each time.
func (a *Attempt) Do(run func() string) string {
	if a == nil {
		return run()
	}
	a.once.Do(func() { a.problem = run() })
	return a.problem
}
