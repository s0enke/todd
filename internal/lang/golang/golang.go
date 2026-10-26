// Package golang is the Go language adapter.
package golang

import (
	"bufio"
	"bytes"
	_ "embed"
	"encoding/json"
	"iter"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Go is the Go language adapter.
type Go struct{}

func (Go) Classify(path string) lang.Kind {
	switch {
	case strings.HasSuffix(path, "_test.go"):
		return lang.Test
	case strings.HasSuffix(path, ".go"):
		return lang.Production
	}
	return lang.Other
}

func (Go) Manifest() string { return "go.mod" }

// TestCommand: -trimpath keeps Go's build cache valid across shadow copies
// at new paths (#63). -count=1: no cached test results, they go stale when a
// test runs a binary built from the module (#128).
func (Go) TestCommand(timeout string) []string {
	return []string{"go", "test", "-json", "-trimpath", "-count=1", "-timeout", timeout, "./..."}
}

// trimpath runs argv with -trimpath in GOFLAGS, so the go builds it starts,
// child builds included, hit the build cache like TestCommand (#138).
func trimpath(argv ...string) []string {
	return append([]string{"sh", "-c", `GOFLAGS="-trimpath $GOFLAGS" exec "$@"`, "sh"}, argv...)
}

// Parse reads `go test -json` events. Only framed events count, so a test
// cannot forge a failure by printing one.
func (Go) Parse(stdout []byte) (lang.Result, string) {
	r, cause, _ := scan(stdout)
	return r, cause
}

// scan reads `go test -json` events. failedBuilds are the packages whose
// test build failed, set only when that is the only reason for amber.
func scan(stdout []byte) (r lang.Result, cause string, failedBuilds []string) {
	failed, ran := false, false
	for ev := range events(stdout) {
		if ev.Action == "output" && strings.HasPrefix(ev.Output, "panic: test timed out") {
			return lang.Amber, "timeout", nil
		}
		if ev.Action == "output" && strings.HasPrefix(ev.Output, "panic: ") {
			return lang.Amber, "panic", nil
		}
		if ev.FailedBuild != "" {
			failedBuilds = append(failedBuilds, ev.Package)
		}
		if ev.Action == "run" {
			ran = true
		}
		if ev.Action == "fail" && ev.Test != "" {
			failed = true
		}
	}
	switch {
	case len(failedBuilds) > 0:
		return lang.Amber, "compile-error", failedBuilds
	case !ran:
		return lang.Amber, "zero-tests", nil
	case failed:
		return lang.Red, "", nil
	}
	return lang.Green, "", nil
}

// event is one `go test -json` event.
type event struct{ Action, Package, Test, Output, FailedBuild string }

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

//go:embed analyze/main.go
var analyzeSrc []byte

// Analysis runs the embedded analyze helper on the packages whose test build
// failed, or is nil when the tests are not amber from failed builds only.
func (Go) Analysis(stdout []byte) *lang.Analysis {
	_, _, pkgs := scan(stdout)
	if len(pkgs) == 0 {
		return nil
	}
	const file = ".todd-analyze/main.go"
	return &lang.Analysis{
		Files: map[string][]byte{file: analyzeSrc},
		Argv:  append([]string{"go", "run", "./" + file}, pkgs...),
	}
}

// ParseAnalysis reads the helper's JSON: unscaffolded only if every error is
// a missing declaration.
func (Go) ParseAnalysis(stdout []byte) (lang.Result, string, error) {
	var out struct{ Errors []struct{ Kind string } }
	if err := json.Unmarshal(stdout, &out); err != nil {
		return 0, "", err
	}
	for _, e := range out.Errors {
		switch e.Kind {
		case "syntax":
			return lang.Amber, "syntax-error", nil
		case "other":
			return lang.Amber, "type-error", nil
		}
	}
	if len(out.Errors) == 0 {
		return lang.Amber, "compile-error", nil
	}
	return lang.Unscaffolded, "", nil
}
