// Package domaineventtest holds the in-memory adapter of the Emitter, for
// unit tests (the form of vcs/vcstest).
package domaineventtest

import (
	"slices"
	"sync"

	"github.com/s0enke/todd/internal/domainevent"
)

// Memory keeps the events it hears. Its zero value is ready to use.
type Memory struct {
	mu     sync.Mutex
	events []domainevent.Event
}

func (m *Memory) Emit(e domainevent.Event) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, e)
}

// Events are a copy of the events, in the order heard.
func (m *Memory) Events() []domainevent.Event {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.events)
}
