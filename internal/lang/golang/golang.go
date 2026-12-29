// Package golang is the Go language adapter.
package golang

import (
	"bufio"
	"bytes"
	"encoding/json"
	"iter"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// Go is the Go language adapter.
type Go struct {
	testPackages []string // dirs whose .go files are test code (#629)
}

func (g Go) Classify(path string) lang.Kind {
	switch {
	case strings.HasSuffix(path, "_test.go"):
		return lang.Test
	case strings.HasSuffix(path, ".go") && slices.Contains(g.testPackages, filepath.Dir(path)):
		return lang.Test
	case strings.HasSuffix(path, ".go"):
		return lang.Production
	}
	return lang.Other
}

// WithTestPackages is g with the .go files in these dirs, relative to the
// module's, as test code (#629).
func (g Go) WithTestPackages(dirs []string) lang.Language {
	g.testPackages = dirs
	return g
}

// TestPackages are the dirs WithTestPackages set (#1684).
func (g Go) TestPackages() []string { return g.testPackages }

// Reclassified reports whether #629 reclassified path from Production to
// Test: a .go file, not a _test.go, in a test package (#1053). Its types are
// used by tests in importing packages that a one-dir search misses (#1070).
func (g Go) Reclassified(path string) bool {
	return strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") &&
		slices.Contains(g.testPackages, filepath.Dir(path))
}

func (Go) Manifest() string { return "go.mod" }

// Fingerprint fingerprints the toolchain and its settings for the outcome
// cache (#348): the version, OS and arch, and every setting off its
// default. Not the whole go env: GOGCCFLAGS holds a new temp dir each call.
func (Go) Fingerprint() []string {
	return []string{"sh", "-c", "go version && go env -json -changed"}
}

// TestCommand: -trimpath keeps Go's build cache valid across shadow copies
// at new paths (#63). -count=1: no cached test results, they go stale when a
// test runs a binary built from the module (#128).
func (Go) TestCommand(limit time.Duration) []string {
	return []string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", limit.String(), "./..."}
}

// trimpath runs argv with -trimpath in GOFLAGS, so the go builds it starts,
// child builds included, hit the build cache like TestCommand (#138).
func trimpath(argv ...string) []string {
	return append([]string{"sh", "-c", `GOFLAGS="-trimpath $GOFLAGS" exec "$@"`, "sh"}, argv...)
}

// Parse reads `go test -json` events. Only framed events count, so a test
// cannot forge a failure by printing one.
func (Go) Parse(stdout []byte) (lang.Result, string) {
	failed, ran, failedBuild, outside := false, false, false, false
	failedTest := map[string]bool{} // packages with a failed test
	for ev := range events(stdout) {
		if cause := crashOf(ev.Output); ev.Action == "output" && cause != "" {
			return lang.Amber, cause
		}
		if ev.FailedBuild != "" {
			failedBuild = true
		}
		if ev.Action == "run" {
			ran = true
		}
		if ev.Action == "fail" {
			failed = true
			if ev.Test != "" {
				failedTest[ev.Package] = true
			}
			// A package's fail follows its tests': without a failed test, it
			// failed outside them (TestMain after m.Run, #1214).
			outside = outside || !failedTest[ev.Package]
		}
	}
	switch {
	case failedBuild:
		return lang.Amber, "compile-error"
	case !ran:
		return lang.Amber, "zero-tests"
	case outside:
		return lang.Red, "package-failed"
	case failed:
		return lang.Red, ""
	}
	return lang.Green, ""
}

// crashOf is the crash that a line of a test's output tells of, panic or
// timeout; "": none. Go has no field for it, only this text (Q49).
func crashOf(line string) string {
	switch {
	case strings.HasPrefix(line, "panic: test timed out"):
		return "timeout"
	case strings.HasPrefix(line, "panic: "):
		return "panic"
	}
	return ""
}

// event is one `go test -json` event.
type event struct {
	Action, Package, Test, Output, FailedBuild string
	ImportPath                                 string  // a build-output event's build, as FailedBuild names it
	Elapsed                                    float64 // seconds, on pass and fail
}

// events are the events in stdout; a line that is no event is skipped.
func events(stdout []byte) iter.Seq[event] {
	return func(yield func(event) bool) {
		sc := bufio.NewScanner(bytes.NewReader(stdout))
		for sc.Scan() {
			var ev event
			if json.Unmarshal(sc.Bytes(), &ev) == nil && !yield(ev) {
				return
			}
		}
	}
}
