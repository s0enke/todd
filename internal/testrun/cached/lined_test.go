package cached

import (
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/logfile"
)

// lined hears each domain event as its line in the log (#1874).
type lined func(msg string, args ...any)

func (l lined) Emit(e domainevent.Event) {
	msg, args := logfile.EventLine(e)
	l(msg, args...)
}
