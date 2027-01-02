package base

import (
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
)

// mapsBehind are the events that heard has of a map behind its record.
func mapsBehind(heard *domaineventtest.Memory) []domainevent.LastGreenMapBehind {
	var behind []domainevent.LastGreenMapBehind
	for _, e := range heard.Events() {
		if b, ok := e.(domainevent.LastGreenMapBehind); ok {
			behind = append(behind, b)
		}
	}
	return behind
}
