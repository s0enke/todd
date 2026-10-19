package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	switch strings.Join(os.Args[1:], " ") {
	case "hook pre":
	case "hook post", "hook stop":
		return // no rules yet: allow
	default:
		fmt.Fprintln(os.Stderr, "usage: todd hook pre|post|stop  (Claude hook JSON on stdin)")
		os.Exit(2)
	}

	var in struct {
		Cwd       string `json:"cwd"`
		ToolName  string `json:"tool_name"`
		ToolInput struct {
			FilePath string `json:"file_path"`
		} `json:"tool_input"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		deny("todd could not parse the hook input (" + err.Error() + "): check the todd hook configuration")
		return
	}

	switch in.ToolName {
	case "Edit", "Write", "MultiEdit", "NotebookEdit":
	default:
		return // not a file edit: allowed
	}

	if strings.HasSuffix(in.ToolInput.FilePath, "_test.go") {
		return // test files: allowed (rules come later)
	}

	result, cause, err := classify(in.Cwd)
	if err != nil {
		deny("todd could not run go test (" + err.Error() + "): check that Go is installed and on PATH")
		return
	}
	switch result {
	case red:
		return // allow: empty stdout
	case amber:
		deny("tests are amber (" + cause + "), not red: make a test fail on an assertion before changing production code")
	default:
		deny("no failing test: write a failing test before changing production code")
	}
}

type result int

const (
	pass result = iota + 1
	red
	amber
)

// classify runs `go test -json ./...` in dir. Red = a test failed on an
// assertion; amber = tests broke some other way (cause says how).
func classify(dir string) (result, string, error) {
	timeout := os.Getenv("TODD_TEST_TIMEOUT")
	if timeout == "" {
		timeout = "5m"
	}
	cmd := exec.Command("go", "test", "-json", "-timeout", timeout, "./...")
	cmd.Dir = dir
	out, err := cmd.Output()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return 0, "", err
	}
	failed, ran := false, false
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var ev struct{ Action, Test, Output, FailedBuild string }
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		if ev.Action == "output" && strings.HasPrefix(ev.Output, "panic: test timed out") {
			return amber, "timeout", nil
		}
		if ev.Action == "output" && strings.HasPrefix(ev.Output, "panic: ") {
			return amber, "panic", nil
		}
		if ev.FailedBuild != "" {
			return amber, "compile error", nil
		}
		if ev.Action == "run" {
			ran = true
		}
		if ev.Action == "fail" && ev.Test != "" {
			failed = true
		}
	}
	if !ran {
		return amber, "zero tests", nil
	}
	if failed {
		return red, "", nil
	}
	return pass, "", nil
}

// deny writes a Claude PreToolUse deny decision. Exit code stays 0.
// If stdout fails, exit 2 (blocking error) so the edit is still denied.
func deny(reason string) {
	err := json.NewEncoder(os.Stdout).Encode(map[string]any{
		"hookSpecificOutput": map[string]string{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       "deny",
			"permissionDecisionReason": reason,
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, reason)
		os.Exit(2)
	}
}
