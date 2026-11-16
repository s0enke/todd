// Package toy is a toy language adapter for the core's tests (Q99): its
// runs are sh scripts, no toolchain, so a test of the core runs in
// milliseconds.
package toy

import (
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// Toy is the toy adapter. The embedded Language stays nil on purpose: a
// method the toy lacks panics, so a test that needs it fails loudly and
// names it. Add the method then; don't fill the rest in with zeros.
type Toy struct{ lang.Language }

// Classify says what the file at path is.
func (Toy) Classify(path string) lang.Kind {
	switch {
	case strings.HasSuffix(path, "_test.toy"):
		return lang.Test
	case strings.HasSuffix(path, ".toy"):
		return lang.Production
	}
	return lang.Other
}

// TestCommand runs each _test.toy file of the project root with sh and
// prints one record per file for Parse. The limit is not passed on: todd's
// own run timeout stops it.
func (Toy) TestCommand(time.Duration) []string {
	return []string{"sh", "-c", `for f in *_test.toy; do
	[ -e "$f" ] || continue
	if sh "$f"; then echo "pass $f"; else echo "fail $f"; fi
done`}
}

// Parse reads the test command's stdout: one "pass <file>" or "fail <file>"
// record per line. That is toy's own protocol, structured output it
// defines, not a tool's messages. A fail is red, no record at all is amber
// zero-tests.
func (Toy) Parse(stdout []byte) (lang.Result, string) {
	if len(stdout) == 0 {
		return lang.Amber, "zero-tests"
	}
	for line := range strings.Lines(string(stdout)) {
		if strings.HasPrefix(line, "fail ") {
			return lang.Red, ""
		}
	}
	return lang.Green, ""
}
