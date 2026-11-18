package todd_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// End-to-end tests run todd on a temp git repo with a fixture project,
// through the real todd binary: the hook, the CLI and `todd result`. Tests
// of `todd check` in-process are in plumbing_test.go (#139, #174); the
// helpers here serve both.

var toddBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "todd-bin")
	if err != nil {
		panic(err)
	}
	toddBin = filepath.Join(dir, "todd")
	if out, err := exec.Command("go", "build", "-buildvcs=false", "-o", toddBin, "./cmd/todd").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build todd: %v\n%s", err, out)
		os.Exit(1)
	}
	// The corpus runs the check in-process (#174), in parallel: its env is
	// set once here. GOFLAGS is cleared only now, so the coverage map's
	// -cover still reaches the binary built above, never the tools the
	// check runs on a fixture (#166).
	for k, v := range map[string]string{"TODD_TEST_TIMEOUT": "60s", "GOFLAGS": ""} {
		if err := os.Setenv(k, v); err != nil {
			panic(err)
		}
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

const fixtureGoMod = "module example.com/calc\n\ngo 1.24\n"

const prodAdd = `package calc

func Add(a, b int) int { return a + b }
`

// fixture creates a committed git repo with go.mod plus the given files.
func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = fixtureGoMod
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "fixture"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

// hookPre runs `todd hook pre` with the given stdin and returns stdout and exit code.
func hookPre(t *testing.T, dir, stdin string, env ...string) (string, int) {
	t.Helper()
	return todd(t, dir, stdin, env, "hook", "pre")
}

// todd runs todd with args in dir and returns stdout and exit code: `check`
// in-process, with its own config from env (#174), the rest via the binary.
func todd(t *testing.T, dir, stdin string, env []string, args ...string) (string, int) {
	t.Helper()
	if len(args) == 3 && args[0] == "check" {
		c := runner.ConfigFrom(append([]string{"TODD_TEST_TIMEOUT=2s"}, env...))
		b, err := json.Marshal(check.Check(golang.Go{}, c, args[1], args[2], stdin))
		if err != nil {
			t.Fatal(err)
		}
		return string(b) + "\n", 0
	}
	return toddExec(t, dir, stdin, env, args...)
}

// toddExec runs the todd binary with args in dir and returns stdout and exit
// code.
func toddExec(t *testing.T, dir, stdin string, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(toddBin, args...)
	cmd.Dir = dir
	// GOFLAGS cleared: the coverage map sets -cover for binaries tests build
	// (toddBin is one), never for the tools todd runs on a fixture (#166).
	cmd.Env = append(append(os.Environ(), "TODD_TEST_TIMEOUT=2s", "GOFLAGS="), env...)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("run todd: %v", err)
	}
	return stdout.String(), cmd.ProcessState.ExitCode()
}

// editPayload is a Claude PreToolUse payload for an Edit of file (relative to dir).
func editPayload(dir, file string) string {
	b, _ := json.Marshal(map[string]any{
		"session_id":      "s",
		"cwd":             dir,
		"hook_event_name": "PreToolUse",
		"tool_name":       "Edit",
		"tool_input": map[string]any{
			"file_path":  filepath.Join(dir, file),
			"old_string": "a + b",
			"new_string": "a - b",
		},
	})
	return string(b)
}

// testEditPayload is a Claude PreToolUse payload for an Edit of file (relative to dir).
func testEditPayload(dir, file, old, new string) string {
	b, _ := json.Marshal(map[string]any{
		"session_id":      "s",
		"cwd":             dir,
		"hook_event_name": "PreToolUse",
		"tool_name":       "Edit",
		"tool_input": map[string]any{
			"file_path":  filepath.Join(dir, file),
			"old_string": old,
			"new_string": new,
		},
	})
	return string(b)
}

// denyReason parses a deny decision from stdout; fails the test if stdout is not a deny.
func denyReason(t *testing.T, stdout string) string {
	t.Helper()
	var out struct {
		HookSpecificOutput struct {
			HookEventName            string `json:"hookEventName"`
			PermissionDecision       string `json:"permissionDecision"`
			PermissionDecisionReason string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("stdout is not deny JSON: %v\n%q", err, stdout)
	}
	h := out.HookSpecificOutput
	if h.HookEventName != "PreToolUse" || h.PermissionDecision != "deny" || h.PermissionDecisionReason == "" {
		t.Fatalf("not a deny decision: %q", stdout)
	}
	return h.PermissionDecisionReason
}

// wantCause fails the test unless stdout is a deny whose reason starts with
// the cause code. It returns the reason.
func wantCause(t *testing.T, stdout, code string) string {
	t.Helper()
	reason := denyReason(t, stdout)
	if !strings.HasPrefix(reason, code+": ") {
		t.Errorf("reason %q should start with cause %q", reason, code)
	}
	return reason
}

// wantAllow fails the test unless stdout is an allow that only adds the hint
// to the agent's context (#173): no permissionDecision, which would skip the
// user's permission prompt.
func wantAllow(t *testing.T, stdout, hint string) {
	t.Helper()
	var out struct {
		HookSpecificOutput map[string]string `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("stdout is not hook JSON: %v\n%q", err, stdout)
	}
	want := map[string]string{"hookEventName": "PreToolUse", "additionalContext": hint}
	if !maps.Equal(out.HookSpecificOutput, want) {
		t.Errorf("hook output %v, want %v", out.HookSpecificOutput, want)
	}
}

// Fail closed: with a red test in place, broken input or a broken `go` must deny, not allow.
func TestFailsClosed(t *testing.T) {
	t.Parallel()
	redTest := `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 6 {
		t.Fatal("want 6")
	}
}
`
	t.Run("go test cannot run", func(t *testing.T) {
		dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": redTest})

		stdout, code := hookPre(t, dir, editPayload(dir, "calc.go"), "PATH=")

		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		if reason := wantCause(t, stdout, "todd-error"); !strings.Contains(reason, "go: not found") {
			t.Errorf("reason %q should say go was not found", reason)
		}
	})
}

// The todd repo turns todd on with project hooks (live development, no
// marketplace copy). They must stay identical to the plugin's hooks, except
// for the timeouts: each pre hook outlasts the deadline its check runs with
// (TODD_DEADLINE in the file's env, else the default 9m, see TestConfigFrom),
// so a slow check is denied, never cut off (#82). The todd repo sets its
// own: checks of its own check.go take longer than the plugin's 600 s (#237).
func TestProjectHooksMatchPluginHooks(t *testing.T) {
	t.Parallel()
	read := func(path string) (hooks any, env map[string]string) {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var v struct {
			Env   map[string]string
			Hooks map[string]any
		}
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if v.Hooks == nil {
			t.Fatalf("%s has no hooks", path)
		}
		c := runner.ConfigFrom([]string{"TODD_DEADLINE=" + v.Env["TODD_DEADLINE"]})
		if c.Bad != nil {
			t.Fatalf("%s: %v", path, c.Bad)
		}
		deadline := c.Deadline
		for _, s := range timeouts(v.Hooks["PreToolUse"]) {
			if time.Duration(s)*time.Second <= deadline {
				t.Errorf("%s: pre hook timeout %vs, want above the deadline %s", path, s, deadline)
			}
		}
		timeouts(v.Hooks) // the rest must match
		return v.Hooks, v.Env
	}
	plugin, _ := read("hooks/hooks.json")
	project, env := read(".claude/settings.json")
	if env["TODD_DEADLINE"] == "" {
		t.Error(".claude/settings.json: want its own TODD_DEADLINE for the todd repo")
	}
	p, _ := json.Marshal(plugin)
	q, _ := json.Marshal(project)
	if string(p) != string(q) {
		t.Errorf("hooks differ:\nplugin:  %s\nproject: %s", p, q)
	}
}

// A pre hook that fails or times out blocks the edit: Claude Code drops a
// timed-out hook's output, so `|| exit 2` never runs, and the edit would go
// ahead unjudged (#317).
func TestPreHookBlocksOnFailure(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"hooks/hooks.json", ".claude/settings.json"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var v struct {
			Hooks struct {
				PreToolUse []struct{ Hooks []struct{ OnFailure string } }
			}
		}
		if err := json.Unmarshal(b, &v); err != nil || len(v.Hooks.PreToolUse) == 0 {
			t.Fatalf("%s: no pre hook (%v)", path, err)
		}
		for _, m := range v.Hooks.PreToolUse {
			for _, h := range m.Hooks {
				if h.OnFailure != "block" {
					t.Errorf("%s: pre hook onFailure %q, want \"block\"", path, h.OnFailure)
				}
			}
		}
	}
}

// toddResult runs `todd result <dir>` and returns stdout, stderr and exit code.
func toddResult(t *testing.T, dir string, env ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(toddBin, "result", dir)
	// GOFLAGS cleared: the coverage map sets -cover for binaries tests build
	// (toddBin is one), never for the tools todd runs on a fixture (#166).
	cmd.Env = append(append(os.Environ(), "TODD_TEST_TIMEOUT=2s", "GOFLAGS="), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("run todd: %v", err)
	}
	return stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()
}

// wantResult fails the test unless stdout is exactly one JSON object with
// the given result and cause.
func wantResult(t *testing.T, stdout, result, cause string) {
	t.Helper()
	var got struct{ Result, Cause string }
	dec := json.NewDecoder(strings.NewReader(stdout))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&got); err != nil || dec.More() {
		t.Fatalf("stdout is not one result object (%v): %q", err, stdout)
	}
	if got.Result != result || got.Cause != cause {
		t.Errorf("got result %q cause %q, want %q %q", got.Result, got.Cause, result, cause)
	}
}
