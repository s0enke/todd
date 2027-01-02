package runner

import "github.com/s0enke/todd/internal/domainevent"

// Emit hands e and its origin to the listener, if there is one.
func (c Exec) Emit(e domainevent.Event) {
	if c.Events != nil {
		c.Events.Hear(domainevent.Origin{CheckID: c.CheckID, Route: c.Route}, e)
	}
}
