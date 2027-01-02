package logfile

import (
	"bytes"
	"io"
	"log/slog"
	"os"

	"github.com/s0enke/todd/internal/domainevent"
)

// Files is the adapter of the Listener that writes the log: each event is one
// JSON line in the metrics file, and then in the log of the check.
type Files struct {
	Metrics, Log string // "" = no such file
}

// Hear appends the line of e, which ends with its origin, to each file. It
// opens a file for one line and writes the line with one write, so the lines
// of parallel processes do not mix. A file that does not open gets no line:
// the log never fails a check.
func (f Files) Hear(of domainevent.Origin, e domainevent.Event) {
	line := &bytes.Buffer{}
	writeLine(e, of, line)
	for _, path := range []string{f.Metrics, f.Log} {
		file, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644) // nil if it does not open: its methods only return an error
		_, _ = file.Write(line.Bytes())
		_ = file.Close()
	}
}

// writeLine writes the line of e to w with one write: the time, the line of
// EventLine, and then the id of the check and the route of its origin.
func writeLine(e domainevent.Event, of domainevent.Origin, w io.Writer) {
	msg, args := EventLine(e)
	if of.CheckID != "" {
		args = append(args, "check_id", of.CheckID)
	}
	if of.Route != "" {
		args = append(args, "route", of.Route)
	}
	slog.New(slog.NewJSONHandler(w, nil)).Info(msg, args...)
}
