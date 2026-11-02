package check

import (
	"log/slog"
	"os"
	"time"
)

// logRun appends one JSON line for a tool run to the metrics file (#75).
// A write failure is ignored: metrics never change a verdict. A failed
// open leaves f nil, and a nil *os.File only returns os.ErrInvalid.
func logRun(c Config, argv []string, took time.Duration, exit int, timedOut bool) {
	logLine(c, "tool run", "argv", argv, "ms", took.Milliseconds(), "exit", exit, "timed_out", timedOut)
}

// logLine appends one JSON line with msg and the key/value args to the
// metrics file, if there is one.
func logLine(c Config, msg string, args ...any) {
	if c.metrics == "" {
		return
	}
	f, _ := os.OpenFile(c.metrics, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	defer func() { _ = f.Close() }()
	slog.New(slog.NewJSONHandler(f, nil)).Info(msg, args...)
}
