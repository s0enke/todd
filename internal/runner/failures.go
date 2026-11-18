package runner

import (
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// keptLines is how many of a failed unit's last output lines its line keeps.
const keptLines = 100

// LogFailures logs a "failing test" line for each unit that failed in a run
// with this stdout, with its last output lines, if l reads them (#802).
func LogFailures(l lang.Language, c Exec, stdout []byte) {
	f, ok := l.(lang.FailureOutput)
	if !ok {
		return
	}
	for _, u := range f.FailedOutput(stdout) {
		cut := max(0, len(u.Lines)-keptLines)
		c.LogLine("failing test", "package", u.Package, "test", u.Test, "output", strings.Join(u.Lines[cut:], "\n"), "truncated", cut)
	}
}
