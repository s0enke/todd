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

// Manifest is the file that marks a toy project root, as go.mod marks a
// Go module (#770).
func (Toy) Manifest() string { return "toy.mod" }

// TestCommand runs every test of the project root, one record per test for
// Parse. The limit is not passed on: todd's own run timeout stops it.
func (Toy) TestCommand(time.Duration) []string {
	return []string{"bash", "-c", run}
}

// Parse reads the test command's stdout: one "pass <file>" or "fail <file>"
// record per line. That is toy's own protocol, structured output it
// defines, not a tool's messages. A fail is red, no record at all is amber
// zero-tests, and a "build-failed <file>" record anywhere amber
// compile-error, as in Go a package that does not build wins (#832).
func (Toy) Parse(stdout []byte) (lang.Result, string) {
	if len(stdout) == 0 {
		return lang.Amber, "zero-tests"
	}
	result := lang.Green
	for line := range strings.Lines(string(stdout)) {
		if strings.HasPrefix(line, "build-failed ") {
			return lang.Amber, "compile-error"
		}
		if strings.HasPrefix(line, "fail ") {
			result = lang.Red
		}
	}
	return result, ""
}
