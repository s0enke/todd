// Package domaineventtest holds the in-memory adapter of the Emitter and of
// the Listener, for unit tests (the form of vcs/vcstest).
package domaineventtest

import (
	"slices"
	"sync"

	"github.com/s0enke/todd/internal/domainevent"
)

// Memory keeps the events it hears. Its zero value is ready to use.
type Memory struct {
	mu    sync.Mutex
	heard []Heard
}

// Heard is an event and where it comes from.
type Heard struct {
	Of    domainevent.Origin
	Event domainevent.Event
}

func (m *Memory) Hear(of domainevent.Origin, e domainevent.Event) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.heard = append(m.heard, Heard{of, e})
}

// Emit keeps e with no origin.
func (m *Memory) Emit(e domainevent.Event) { m.Hear(domainevent.Origin{}, e) }

// Heard are a copy of the events with their origins, in the order heard.
func (m *Memory) Heard() []Heard {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.heard)
}

// Events are the events alone, in the order heard.
func (m *Memory) Events() []domainevent.Event {
	var events []domainevent.Event
	for _, h := range m.Heard() {
		events = append(events, h.Event)
	}
	return events
}
