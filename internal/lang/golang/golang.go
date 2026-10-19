// Package golang is the Go language adapter.
package golang

import (
	"bufio"
	"bytes"
	"encoding/json"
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

func (Go) TestCommand(timeout string) []string {
	return []string{"go", "test", "-json", "-timeout", timeout, "./..."}
}

// Parse reads `go test -json` events. Only framed events count, so a test
// cannot forge a failure by printing one.
func (Go) Parse(stdout []byte) (lang.Result, string) {
	failed, ran := false, false
	sc := bufio.NewScanner(bytes.NewReader(stdout))
	for sc.Scan() {
		var ev struct{ Action, Test, Output, FailedBuild string }
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		if ev.Action == "output" && strings.HasPrefix(ev.Output, "panic: test timed out") {
			return lang.Amber, "timeout"
		}
		if ev.Action == "output" && strings.HasPrefix(ev.Output, "panic: ") {
			return lang.Amber, "panic"
		}
		if ev.FailedBuild != "" {
			return lang.Amber, "compile error"
		}
		if ev.Action == "run" {
			ran = true
		}
		if ev.Action == "fail" && ev.Test != "" {
			failed = true
		}
	}
	if !ran {
		return lang.Amber, "zero tests"
	}
	if failed {
		return lang.Red, ""
	}
	return lang.Green, ""
}
