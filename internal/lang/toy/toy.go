// Package toy is a toy language adapter for the core's tests (Q99): its
// runs are sh scripts, no toolchain, so a test of the core runs in
// milliseconds.
package toy

import (
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// Toy is the toy adapter. The embedded Language stays nil on purpose: a
// method the toy lacks panics, so a test that needs it fails loudly and
// names it. Add the method then; don't fill the rest in with zeros.
type Toy struct {
	lang.Language
	// testPackages holds the dirs of testing helpers, one per line (#1684):
	// a string keeps Toy comparable, and tests compare it.
	testPackages string
}

// Classify says what the file at path is.
func (k Toy) Classify(path string) lang.Kind {
	switch {
	case strings.HasSuffix(path, "_test.toy"):
		return lang.Test
	case strings.HasSuffix(path, ".toy") && slices.Contains(strings.Split(k.testPackages, "\n"), filepath.Dir(path)):
		return lang.Test
	case strings.HasSuffix(path, ".toy"):
		return lang.Production
	}
	return lang.Other
}

// Reclassified reports whether k's testing-helper rule gave path another
// kind than toy's raw one (#1684), as Go's does.
func (k Toy) Reclassified(path string) bool {
	return k.Classify(path) != (Toy{}).Classify(path)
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
// defines, not a tool's messages. A fail is red, no pass or fail record
// (none at all, or package records only) amber zero-tests, a
// "build-failed <file>" record anywhere amber compile-error, as in Go a
// package that does not build wins (#832), and a "panic <test>" record
// anywhere amber panic, before a build failure too, as Go reads a panic
// (#815).
func (Toy) Parse(stdout []byte) (lang.Result, string) {
	ran, failed, unbuilt := false, false, false
	for line := range strings.Lines(string(stdout)) {
		switch {
		case strings.HasPrefix(line, "panic "):
			return lang.Amber, "panic"
		case strings.HasPrefix(line, "build-failed "):
			unbuilt = true
		case strings.HasPrefix(line, "fail "):
			failed = true
		case strings.HasPrefix(line, "pass "):
			ran = true
		}
	}
	switch {
	case unbuilt:
		return lang.Amber, "compile-error"
	case failed:
		return lang.Red, ""
	case ran:
		return lang.Green, ""
	}
	return lang.Amber, "zero-tests"
}
