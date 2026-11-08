package check

import (
	"log/slog"
	"os"
	"time"
)

// logRun appends one JSON line for a tool run to the metrics file (#75).
// A write failure is ignored: metrics never change a verdict. A failed
// open leaves f nil, and a nil *os.File only returns os.ErrInvalid.
func (c Config) logRun(argv []string, took time.Duration, exit int, timedOut bool) {
	c.logLine("tool run", "argv", argv, "ms", took.Milliseconds(), "exit", exit, "timed_out", timedOut)
}

// logLine appends one JSON line with msg and the key/value args to the
// metrics file and the log file, if there are any.
func (c Config) logLine(msg string, args ...any) {
	for _, path := range []string{c.Metrics, c.Log} {
		if path == "" {
			continue
		}
		f, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		slog.New(slog.NewJSONHandler(f, nil)).Info(msg, args...)
		_ = f.Close()
	}
}
