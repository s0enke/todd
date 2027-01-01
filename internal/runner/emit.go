package runner

import (
	"fmt"

	"github.com/s0enke/todd/internal/domainevent"
)

// Emit writes the line of e to the metrics file and the log file, and hands
// e to the listener, if there is one.
func (c Exec) Emit(e domainevent.Event) {
	msg, args := eventLine(e)
	c.LogLine(msg, args...)
	if c.Events != nil {
		c.Events.Emit(e)
	}
}

// eventLine is the line of e: the name and the key/value pairs. An event
// type with no line is a programming error, so it panics.
func eventLine(e domainevent.Event) (string, []any) {
	switch e := e.(type) {
	case domainevent.MutantNeededPassTwo:
		return "pass 2 mutant", []any{"file", e.File, "line", e.Line, "mutator", e.Mutator, "id", e.ID, "units", e.Units, "survived", e.Survived, "package", e.Package, "test", e.Test, "ms", e.Took.Milliseconds()}
	case domainevent.DetectionMapKeyNotUsed:
		return e.Key + " key not used", []any{"package", e.Package, "function", e.Function, "mutant", e.Mutant, "why", e.Why}
	case domainevent.DetectionMapMissed:
		return "store miss", []any{"store", "map pass one", "key", e.Key, "argv", e.Argv}
	default:
		panic(fmt.Sprintf("the domain event %T has no line: add it to eventLine", e))
	}
}
