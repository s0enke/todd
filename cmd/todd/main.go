package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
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

	var language lang.Language = golang.Go{}
	if language.Classify(in.ToolInput.FilePath) != lang.Production {
		return // test files (rules come later) and non-code files: allowed
	}
	if projectRoot(in.ToolInput.FilePath, language.Manifest()) == "" {
		return // not in any project: allowed
	}

	result, cause, err := runTests(language, loadConfig(), in.Cwd)
	if err != nil {
		deny("todd could not run the tests (" + err.Error() + "): check that the toolchain is installed and on PATH")
		return
	}
	switch result {
	case lang.Red:
		return // allow: empty stdout
	case lang.Amber:
		deny("tests are amber (" + cause + "), not red: make a test fail on an assertion before changing production code")
	default:
		deny("no failing test: write a failing test before changing production code")
	}
}

type config struct {
	testTimeout string
}

// loadConfig is the one place config is read (later also from todd.yaml).
func loadConfig() config {
	c := config{testTimeout: os.Getenv("TODD_TEST_TIMEOUT")}
	if c.testTimeout == "" {
		c.testTimeout = "5m"
	}
	return c
}

// projectRoot is the nearest folder above file holding manifest, or "".
func projectRoot(file, manifest string) string {
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, manifest)); err == nil {
			return dir
		}
		if dir == filepath.Dir(dir) {
			return ""
		}
	}
}

// runTests runs the language's test command in dir and returns its result.
func runTests(l lang.Language, c config, dir string) (lang.Result, string, error) {
	argv := l.TestCommand(c.testTimeout)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	out, err := cmd.Output()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return 0, "", fmt.Errorf("%s: %w", strings.Join(argv, " "), err)
	}
	r, cause := l.Parse(out)
	return r, cause, nil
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
