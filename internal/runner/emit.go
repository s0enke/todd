package runner

import (
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/logfile"
)

// Emit writes the line of e to the metrics file and the log file, and hands
// e and its origin to the listener, if there is one.
func (c Exec) Emit(e domainevent.Event) {
	msg, args := logfile.EventLine(e)
	c.LogLine(msg, args...)
	if c.Events != nil {
		c.Events.Hear(domainevent.Origin{CheckID: c.CheckID, Route: c.Route}, e)
	}
}
