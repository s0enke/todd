package logfile

import (
	"bytes"
	"sync"

	"github.com/s0enke/todd/internal/domainevent"
)

// Lines is the adapter of the Listener that keeps the log in memory: each
// event is one line, the same as the line that Files writes.
type Lines struct {
	mu   sync.Mutex // parallel runs emit, and so does work that a check leaves behind at its deadline
	kept bytes.Buffer
}

// NewLines is an adapter with no line yet.
func NewLines() *Lines { return &Lines{} }

// Hear adds the line of e, which ends with its origin.
func (l *Lines) Hear(of domainevent.Origin, e domainevent.Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	writeLine(e, of, &l.kept)
}

// String is a copy of the lines so far.
func (l *Lines) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.kept.String()
}
