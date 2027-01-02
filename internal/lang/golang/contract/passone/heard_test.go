package passone

import (
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
)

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
