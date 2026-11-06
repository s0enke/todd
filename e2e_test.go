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
)

// End-to-end tests run todd on a temp git repo with a Go fixture project,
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
		c := check.ConfigFrom(append([]string{"TODD_TEST_TIMEOUT=2s"}, env...))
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

func TestProdEditDeniedWhileAllTestsPass(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Fatal("want 5")
	}
}
`,
	})

	stdout, code := hookPre(t, dir, editPayload(dir, "calc.go"))

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	wantCause(t, stdout, "refactor-breaks-tests")
}

func TestProdEditAllowedWhenTestFailsOnAssertion(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 6 {
		t.Fatal("want 6")
	}
}
`,
	})

	stdout, code := hookPre(t, dir, editPayload(dir, "calc.go"))

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	wantAllow(t, stdout, "todd allow: red · after: red")
}

// A production edit on red that adds code no test demands is denied through
// the hook (#139). The scenarios are in the corpus (over-implemented/*).
func TestOverImplementedEditThroughHook(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go": "package calc\n\nfunc Sub(a, b int) int { return 7 }\n",
		"calc_test.go": `package calc

import "testing"

func TestSub(t *testing.T) {
	if Sub(5, 3) != 2 {
		t.Fatal("want 2")
	}
}
`,
	})

	stdout, code := hookPre(t, dir, testEditPayload(dir, "calc.go",
		"func Sub(a, b int) int { return 7 }",
		"func Sub(a, b int) int {\n\tif a < 0 || b < 0 {\n\t\treturn 0\n\t}\n\treturn a - b\n}"),
		"TODD_TEST_TIMEOUT=60s")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	wantCause(t, stdout, "over-implemented")
}

// The hook shows the user what the check logged, as the metrics file has it
// (#75): its tool runs and the verdict line, in systemMessage (ctrl+o).
func TestHookShowsCheckLog(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})

	stdout, _ := hookPre(t, dir, testEditPayload(dir, "calc_test.go", "Add(2, 3) != 5", "Add(2, 3) != 6"), "TODD_TEST_TIMEOUT=60s")

	var got struct{ SystemMessage string }
	_ = json.Unmarshal([]byte(stdout), &got)
	for _, want := range []string{`"msg":"tool run"`, `"msg":"check","file":"calc_test.go","verdict":"allow","cause":"red"`} {
		if !strings.Contains(got.SystemMessage, want) {
			t.Errorf("systemMessage has no %s: %q", want, got.SystemMessage)
		}
	}
}

// Amber: tests fail, but not on an assertion. A panic lets a production
// edit pass through (#76). The other amber cases are unit tests: judge
// TestTransition, golang TestParseGoTestJSON (#139).
func TestProdEditWhileAmber(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import "testing"

func TestAdd(t *testing.T) {
	var m map[string]int
	m["x"] = Add(2, 3)
}
`,
	})

	stdout, code := hookPre(t, dir, editPayload(dir, "calc.go"))

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	wantAllow(t, stdout, "todd allow: amber · after: amber/panic")
}

// A test edit is checked in a shadow copy: it must lead to red.
func TestTestEdit(t *testing.T) {
	t.Parallel()
	green := `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Fatal("want 5")
	}
}
`
	cases := []struct {
		name, old, new, want string // want "todd allow: ..." = allow hint, else deny cause
	}{
		{"ends green, no mutant lost", `t.Fatal("want 5")`, `t.Fatal("want five")`, "todd allow: refactor · after: green"},
		{"ends green, a mutant lost", "if Add(2, 3) != 5 {", "t.Skip(\"later\")\n\tif Add(2, 3) != 5 {", "test-weakened"},
		{"ends red", "Add(2, 3) != 5", "Add(2, 3) != 6", "todd allow: red · after: red"},
		{"ends amber: missing function", "Add(2, 3) != 5", "Sub(3, 2) != 1", "todd allow: amber · after: amber/compile-error"},
		{"old string missing", "Add(9, 9)", "Add(1, 1)", "edit-not-applicable"},
		{"old string not unique", "5", "6", "edit-not-applicable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": green})

			stdout, code := hookPre(t, dir, testEditPayload(dir, "calc_test.go", c.old, c.new))

			if strings.HasPrefix(c.want, "todd allow: ") {
				if code != 0 {
					t.Fatalf("exit code = %d, want 0", code)
				}
				wantAllow(t, stdout, c.want)
			} else {
				wantCause(t, stdout, c.want)
			}
			if b, _ := os.ReadFile(filepath.Join(dir, "calc_test.go")); string(b) != green {
				t.Errorf("the check changed the working tree:\n%s", b)
			}
		})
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
	t.Run("malformed hook input", func(t *testing.T) {
		dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": redTest})

		stdout, code := hookPre(t, dir, "{not json")

		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		wantCause(t, stdout, "todd-error")
	})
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

// post and stop have no rules yet: they must allow (empty stdout), even
// on a green tree where pre would deny.
func TestPostAndStopAllow(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Fatal("want 5")
	}
}
`,
	})
	for _, event := range []string{"post", "stop"} {
		t.Run(event, func(t *testing.T) {
			stdout, code := todd(t, dir, editPayload(dir, "calc.go"), nil, "hook", event)
			if code != 0 || stdout != "" {
				t.Fatalf("want allow (exit 0, empty stdout), got exit %d stdout %q", code, stdout)
			}
		})
	}
}

// pre only gates file edits; other tools (Read, Bash, ...) pass through,
// so a too-broad hook matcher cannot block Claude.
func TestNonEditToolAllowed(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Fatal("want 5")
	}
}
`,
	})
	payload := strings.Replace(editPayload(dir, "calc.go"), `"tool_name":"Edit"`, `"tool_name":"Read"`, 1)

	stdout, code := hookPre(t, dir, payload)

	if code != 0 || stdout != "" {
		t.Fatalf("want allow (exit 0, empty stdout), got exit %d stdout %q", code, stdout)
	}
}

func TestUnknownCommandFails(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{"calc.go": prodAdd})
	for _, args := range [][]string{{}, {"nope"}, {"hook", "nope"}, {"check-tree", "HEAD", "HEAD", "x"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			stdout, code := todd(t, dir, "", nil, args...)
			if code == 0 || stdout != "" {
				t.Fatalf("want error exit and empty stdout, got exit %d stdout %q", code, stdout)
			}
		})
	}
}

// A dir in no project root (no manifest at or above it) is todd's own error
// (#278): no adapter knows its language. Each command reports it its way.
func TestNoProjectRootFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, code := toddExec(t, dir, "", nil, "result", dir); code != 1 {
		t.Errorf("result: exit %d, want 1", code)
	}
	stdout, _ := toddExec(t, dir, "package calc\n", nil, "check", dir, "calc.go")
	if !strings.Contains(stdout, `"cause":"todd-error"`) || !strings.Contains(stdout, "no project root") {
		t.Errorf("check: got %s, want todd-error: no project root", stdout)
	}
}

// A passing test that prints fake fail lines and fake JSON events must not
// count as red: only framed go test events count.
func TestForgedFailOutputIsNotRed(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import (
	"fmt"
	"testing"
)

func TestAdd(t *testing.T) {
	fmt.Println("--- FAIL: TestAdd (0.00s)")
	fmt.Println(` + "`" + `{"Action":"fail","Package":"example.com/calc","Test":"TestGhost"}` + "`" + `)
	if Add(2, 3) != 5 {
		t.Fatal("want 5")
	}
}
`,
	})

	stdout, _ := hookPre(t, dir, editPayload(dir, "calc.go"))

	wantCause(t, stdout, "refactor-breaks-tests")
}

// Only production code needs red: docs/config edits and files outside any
// project root pass through on a green tree.
func TestNonCodeEditAllowed(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Fatal("want 5")
	}
}
`,
	})
	outside := t.TempDir() // no go.mod above it
	for name, file := range map[string]string{
		"markdown":        filepath.Join(dir, "README.md"),
		"yaml":            filepath.Join(dir, "config.yaml"),
		"outside project": filepath.Join(outside, "notes.go"),
	} {
		t.Run(name, func(t *testing.T) {
			payload := strings.Replace(editPayload(dir, "calc.go"), filepath.Join(dir, "calc.go"), file, 1)
			stdout, code := hookPre(t, dir, payload)
			if code != 0 || stdout != "" {
				t.Fatalf("want allow (exit 0, empty stdout), got exit %d stdout %q", code, stdout)
			}
		})
	}
}

// todd judges the project root of the edited file, never the session cwd
// (e.g. Claude runs in the main checkout, the edit is in a worktree).
func TestJudgesProjectOfEditedFile(t *testing.T) {
	t.Parallel()
	green := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Fatal("want 5")
	}
}
`,
	})
	red := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 6 {
		t.Fatal("want 6")
	}
}
`,
		"nested/go.mod": "module example.com/nested\n\ngo 1.24\n",
		"nested/n.go":   "package nested\n\nfunc N(a, b int) int { return a + b }\n",
		"nested/n_test.go": `package nested

import "testing"

func TestN(t *testing.T) {
	if N(1, 0) != 1 {
		t.Fatal("want 1")
	}
}
`,
	})
	// payload with session cwd and an edited file that may live elsewhere
	payload := func(cwd, file string) string {
		return strings.Replace(editPayload(cwd, "calc.go"), filepath.Join(cwd, "calc.go"), file, 1)
	}

	t.Run("cwd green, edited project red: allow", func(t *testing.T) {
		stdout, code := hookPre(t, green, payload(green, filepath.Join(red, "calc.go")))
		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		wantAllow(t, stdout, "todd allow: red · after: red")
	})
	t.Run("cwd red, edited project green: deny", func(t *testing.T) {
		stdout, _ := hookPre(t, red, payload(red, filepath.Join(green, "calc.go")))
		wantCause(t, stdout, "refactor-breaks-tests")
	})
	t.Run("nested green module inside red project: deny", func(t *testing.T) {
		stdout, _ := hookPre(t, red, payload(red, filepath.Join(red, "nested", "n.go")))
		wantCause(t, stdout, "untested-change")
	})
}

// TODD_EXEC is put in front of the test command (e.g. docker compose run).
func TestExecPrefix(t *testing.T) {
	t.Parallel()
	// Fails on an assertion only when the prefix set the env var.
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import (
	"os"
	"testing"
)

func TestAdd(t *testing.T) {
	if got := Add(2, 3); os.Getenv("VIA_PREFIX") == "1" && got != 6 {
		t.Fatal("want 6")
	}
}
`,
	})

	t.Run("prefix is used", func(t *testing.T) {
		stdout, code := hookPre(t, dir, editPayload(dir, "calc.go"), "TODD_EXEC=env VIA_PREFIX=1")
		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		wantAllow(t, stdout, "todd allow: red · after: red") // the prefix made the test red
	})
	t.Run("no prefix: host", func(t *testing.T) {
		stdout, _ := hookPre(t, dir, editPayload(dir, "calc.go"))
		wantCause(t, stdout, "untested-change")
	})
	for name, prefix := range map[string]string{
		"failing prefix": "false",
		"unknown prefix": "no-such-todd-command",
	} {
		t.Run(name, func(t *testing.T) {
			stdout, _ := hookPre(t, dir, editPayload(dir, "calc.go"), "TODD_EXEC="+prefix)
			if reason := wantCause(t, stdout, "todd-error"); !strings.Contains(reason, "TODD_EXEC") {
				t.Errorf("reason %q should point to TODD_EXEC", reason)
			}
		})
	}
	t.Run("stderr tail in reason", func(t *testing.T) {
		stdout, _ := hookPre(t, dir, editPayload(dir, "calc.go"), "TODD_EXEC=no-such-todd-command")
		if reason := wantCause(t, stdout, "todd-error"); !strings.Contains(reason, "not found") {
			t.Errorf("reason %q should show the shell's 'not found'", reason)
		}
	})
}

// TODD_METRICS reaches the binary: a hook call appends a line for each of
// its tool runs to the file (#75).
func TestMetricsFile(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{"calc.go": prodAdd})
	path := filepath.Join(t.TempDir(), "metrics.jsonl")

	hookPre(t, dir, editPayload(dir, "calc.go"), "TODD_METRICS="+path)

	data, _ := os.ReadFile(path)
	var rec struct{ Msg string }
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&rec); err != nil || rec.Msg != "tool run" {
		t.Errorf("got %q (%v), want a tool run line first", data, err)
	}
}

// A test command that hangs outside go test (image pull, stuck docker) is
// killed by todd and denied as amber timeout, before the hook timeout.
func TestHungTestCommandKilled(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 6 {
		t.Fatal("want 6")
	}
}
`,
	})
	pidFile := filepath.Join(t.TempDir(), "pid")
	hang := "TODD_EXEC=sleep 60 & echo $! > " + pidFile + "; wait;"

	start := time.Now()
	stdout, _ := hookPre(t, dir, editPayload(dir, "calc.go"), hang)

	if took := time.Since(start); took > 30*time.Second {
		t.Errorf("took %s, want todd to give up well before the hook timeout", took)
	}
	wantCause(t, stdout, "amber/timeout")
	pid, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	// Alive = /proc entry exists and is not a zombie (state Z): in a container
	// the orphaned child may wait for a reaper that never comes.
	if stat, err := os.ReadFile("/proc/" + strings.TrimSpace(string(pid)) + "/stat"); err == nil {
		if f := strings.Fields(string(stat)); len(f) > 2 && f[2] != "Z" {
			t.Errorf("child process %s still running (state %s)", f[0], f[2])
		}
	}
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
		d := v.Env["TODD_DEADLINE"]
		if d == "" {
			d = "9m"
		}
		deadline, err := time.ParseDuration(d)
		if err != nil {
			t.Fatalf("%s: TODD_DEADLINE: %v", path, err)
		}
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

// Write and MultiEdit on a test file are checked like Edit.
func TestTestWriteAndMultiEdit(t *testing.T) {
	t.Parallel()
	green := `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Fatal("want 5")
	}
}
`
	payload := func(dir, tool string, input map[string]any) string {
		input["file_path"] = filepath.Join(dir, "calc_test.go")
		b, _ := json.Marshal(map[string]any{"cwd": dir, "hook_event_name": "PreToolUse", "tool_name": tool, "tool_input": input})
		return string(b)
	}
	cases := []struct {
		name, tool string
		input      map[string]any
		want       string // "todd allow: ..." = allow hint, else deny cause
	}{
		{"write red", "Write", map[string]any{"content": strings.Replace(green, "!= 5", "!= 6", 1)}, "todd allow: red · after: red"},
		{"write green", "Write", map[string]any{"content": green + "\n"}, "todd allow: refactor · after: green"},
		{"multiedit red", "MultiEdit", map[string]any{"edits": []map[string]any{
			{"old_string": "!= 5", "new_string": "!= 7"},
			{"old_string": "want 5", "new_string": "want 7"},
		}}, "todd allow: red · after: red"},
		{"multiedit green", "MultiEdit", map[string]any{"edits": []map[string]any{
			{"old_string": "want 5", "new_string": "want five"},
		}}, "todd allow: refactor · after: green"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": green})
			stdout, code := hookPre(t, dir, payload(dir, c.tool, c.input))
			if strings.HasPrefix(c.want, "todd allow: ") {
				if code != 0 {
					t.Fatalf("exit code = %d, want 0", code)
				}
				wantAllow(t, stdout, c.want)
			} else {
				wantCause(t, stdout, c.want)
			}
		})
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

// todd result prints the test result of a project, classified as the hooks
// do, without touching the project.
func TestResult(t *testing.T) {
	t.Parallel()
	test := func(body string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n" + body + "\n}\n"
	}
	for _, c := range []struct{ name, testFile, result, cause string }{
		{"green", test(`if Add(2, 3) != 5 { t.Fatal("want 5") }`), "green", ""},
		{"red", test(`if Add(2, 3) != 6 { t.Fatal("want 6") }`), "red", ""},
		{"compile error", test(`if Sub(3, 2) != 1 { t.Fatal("want 1") }`), "amber", "compile-error"},
		{"panic", test(`var m map[string]int; m["x"] = Add(2, 3)`), "amber", "panic"},
		{"zero tests", "package calc\n", "amber", "zero-tests"},
		{"timeout", "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestAdd(t *testing.T) { time.Sleep(time.Minute) }\n", "amber", "timeout"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": c.testFile})

			stdout, stderr, code := toddResult(t, dir)

			if code != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			wantResult(t, stdout, c.result, c.cause)
			status := exec.Command("git", "status", "--porcelain", "--ignored")
			status.Dir = dir
			if out, err := status.Output(); err != nil || len(out) != 0 {
				t.Errorf("project changed (%v):\n%s", err, out)
			}
		})
	}

	// Red only when the prefix set the env var.
	viaPrefix := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": `package calc

import (
	"os"
	"testing"
)

func TestAdd(t *testing.T) {
	if os.Getenv("VIA_PREFIX") == "1" && Add(2, 3) != 6 {
		t.Fatal("want 6")
	}
}
`})
	t.Run("through the exec prefix", func(t *testing.T) {
		stdout, stderr, code := toddResult(t, viaPrefix, "TODD_EXEC=env VIA_PREFIX=1")
		if code != 0 {
			t.Fatalf("exit %d, stderr %q", code, stderr)
		}
		wantResult(t, stdout, "red", "")
	})
	t.Run("exec prefix fails", func(t *testing.T) {
		stdout, stderr, code := toddResult(t, viaPrefix, "TODD_EXEC=false")
		if code == 0 || stdout != "" {
			t.Fatalf("want error exit and empty stdout, got exit %d stdout %q", code, stdout)
		}
		if !strings.HasPrefix(stderr, "todd-error: ") || !strings.Contains(stderr, "TODD_EXEC") {
			t.Errorf("stderr %q should be the hook's todd-error reason", stderr)
		}
	})
}

// composer.json marks a PHP project (#282). The prefix stands in for
// Codeception: it prints a real JUnit report, so no PHP runs here; the PHP
// corpus runs the real one (make corpus-php).
func TestResultPHP(t *testing.T) {
	t.Parallel()
	junit, err := os.ReadFile("internal/lang/php/testdata/failure.xml")
	if err != nil {
		t.Fatal(err)
	}
	dir := gitRepo(t, map[string]string{
		"composer.json":      "{}\n",
		"src/Calc.php":       "<?php\n",
		"tests/CalcTest.php": "<?php\n",
		"junit.xml":          string(junit),
	})
	prefix := "TODD_EXEC=cat junit.xml; true"

	t.Run("result", func(t *testing.T) {
		stdout, stderr, code := toddResult(t, dir, prefix)
		if code != 0 {
			t.Fatalf("exit %d, stderr %q", code, stderr)
		}
		wantResult(t, stdout, "red", "")
	})
	// Per-edit PHP is out of scope (#276): the hook lets a PHP edit pass.
	t.Run("hook", func(t *testing.T) {
		payload := strings.Replace(editPayload(dir, "calc.go"), filepath.Join(dir, "calc.go"), filepath.Join(dir, "src/Calc.php"), 1)
		stdout, code := hookPre(t, dir, payload, prefix)
		if code != 0 || stdout != "" {
			t.Fatalf("want allow (exit 0, empty stdout), got exit %d stdout %q", code, stdout)
		}
	})
}

// The tools todd runs do not get the GOCOVERDIR of todd's caller, e.g. the
// coverage map of todd's own suite (#171).
func TestToolsRunWithoutCallersGOCOVERDIR(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": `package calc

import (
	"os"
	"testing"
)

func TestAdd(t *testing.T) {
	if os.Getenv("GOCOVERDIR") != "" {
		t.Fatal("GOCOVERDIR reached the tests")
	}
}
`})

	stdout, stderr, code := toddResult(t, dir, "TODD_EXEC=", "GOCOVERDIR="+t.TempDir())

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	wantResult(t, stdout, "green", "")
}

// todd result gives the exec prefix the project root as TODD_ROOT, e.g. to
// mount vendor/ (#287): only the root, not the shadow copy, has .git.
func TestResultGivesPrefixTheRoot(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"})

	stdout, stderr, code := toddResult(t, dir, `TODD_EXEC=test -d "$TODD_ROOT/.git" &&`)

	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	wantResult(t, stdout, "green", "")
}

// todd check judges one proposed file change, harness-free: the new content
// comes on stdin, the verdict goes to stdout as JSON.
func TestCheck(t *testing.T) {
	t.Parallel()
	test := func(cond string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif " + cond + " {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	green, red := test("Add(2, 3) != 5"), test("Add(2, 3) != 6")
	for _, c := range []struct {
		name, testFile, file, content, verdict, cause, after string // after: the tests' result after an allow (#173)
	}{
		{"production unchanged, tests green", green, "calc.go", prodAdd, "allow", "refactor", "green"},
		{"production, tests red", red, "calc.go", prodAdd, "allow", "red", "red"},
		{"test ends red", green, "calc_test.go", red, "allow", "red", "red"},
		{"test ends green, no mutant lost", green, "calc_test.go", test("Add(3, 2) != 5"), "allow", "refactor", "green"},
		{"test ends green from red", red, "calc_test.go", green, "deny", "test-passes", ""},
		{"test ends amber", green, "calc_test.go", test("Sub(3, 2) != 1"), "allow", "amber", "amber/compile-error"},
		{"other file", green, "README.md", "# calc\n", "allow", "other", ""}, // no test runs
		{"file outside the project", green, "../x.go", prodAdd, "deny", "todd-error", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": c.testFile})

			stdout, code := toddExec(t, dir, c.content, nil, "check", dir, c.file)

			if code != 0 {
				t.Fatalf("exit %d, stdout %q", code, stdout)
			}
			var got struct{ Verdict, Cause, Reason, After string }
			dec := json.NewDecoder(strings.NewReader(stdout))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&got); err != nil || dec.More() {
				t.Fatalf("stdout is not one verdict object (%v): %q", err, stdout)
			}
			if got.Verdict != c.verdict || got.Cause != c.cause || got.After != c.after {
				t.Errorf("got %s %q after %q, want %s %q after %q", got.Verdict, got.Cause, got.After, c.verdict, c.cause, c.after)
			}
			if got.Verdict == "deny" && got.Reason == "" {
				t.Error("deny without reason")
			}
			status := exec.Command("git", "status", "--porcelain", "--ignored")
			status.Dir = dir
			if out, err := status.Output(); err != nil || len(out) != 0 {
				t.Errorf("project changed (%v):\n%s", err, out)
			}
		})
	}
}

// todd check-tree judges a checkpoint (#276): the working tree against a
// base tree-ish. The verdict goes to stdout as JSON, the exit code says
// allow (0), deny (1) or todd's own error (2).
func TestCheckTree(t *testing.T) {
	t.Parallel()
	test := func(cond string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif " + cond + " {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	for _, c := range []struct {
		name, testFile, base, verdict, cause string
		code                                 int
		env                                  []string
	}{
		{"tree green, nothing changed", test("Add(2, 3) != 5"), "HEAD", "allow", "green", 0, nil},
		{"tree red", test("Add(2, 3) != 6"), "HEAD", "deny", "red", 1, nil},
		{"base not a commit", test("Add(2, 3) != 5"), "nope", "deny", "todd-error", 2, nil},
		// A broken exec prefix is todd's error, not a tree that fails (#276).
		{"tests cannot run", test("Add(2, 3) != 5"), "HEAD", "deny", "todd-error", 2, []string{"TODD_EXEC=false"}},
		// The exec prefix knows the project root, e.g. to mount vendor/ (#287).
		{"prefix sees the root", test("Add(2, 3) != 5"), "HEAD", "allow", "green", 0, []string{`TODD_EXEC=test -d "$TODD_ROOT/.git" &&`}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": c.testFile})

			stdout, code := toddExec(t, dir, "", c.env, "check-tree", c.base)

			var got struct{ Verdict, Cause, Reason, After string }
			dec := json.NewDecoder(strings.NewReader(stdout))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&got); err != nil || dec.More() {
				t.Fatalf("exit %d, stdout is not one verdict object (%v): %q", code, err, stdout)
			}
			if code != c.code || got.Verdict != c.verdict || got.Cause != c.cause {
				t.Errorf("got exit %d %s %q, want exit %d %s %q", code, got.Verdict, got.Cause, c.code, c.verdict, c.cause)
			}
		})
	}
}

// todd check-tree <base> <tree-ish> judges that tree, e.g. the staged one for
// a pre-commit hook (#280): not the unstaged edits. The exec prefix still
// sees the project root, and the project stays as it was.
func TestCheckTreeStaged(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})
	write(t, filepath.Join(dir, "calc_test.go"), strings.Replace(test, "!= 5", "!= 6", 1))
	git(t, dir, "add", "calc_test.go")                 // staged: red
	write(t, filepath.Join(dir, "calc_test.go"), test) // unstaged: green again
	writeTree := exec.Command("git", "write-tree")
	writeTree.Dir = dir
	tree, err := writeTree.Output()
	if err != nil {
		t.Fatal(err)
	}

	stdout, code := toddExec(t, dir, "", []string{`TODD_EXEC=test -d "$TODD_ROOT/.git" &&`}, "check-tree", "HEAD", strings.TrimSpace(string(tree)))

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || code != 1 || got.Verdict != "deny" || got.Cause != "red" {
		t.Errorf("got exit %d %s %q (%s, %v), want exit 1 deny red", code, got.Verdict, got.Cause, got.Reason, err)
	}
	status := exec.Command("git", "status", "--porcelain")
	status.Dir = dir
	if out, err := status.Output(); err != nil || string(out) != "MM calc_test.go\n" {
		t.Errorf("project changed (%v):\n%s", err, out)
	}
}

// todd check-tree HEAD^ HEAD judges the last commit (#280), e.g. in CI: not
// the edits made since.
func TestCheckTreeLastCommit(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})
	write(t, filepath.Join(dir, "calc_test.go"), strings.Replace(test, "!= 5", "!= 6", 1))
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "red") // committed: red
	write(t, filepath.Join(dir, "calc_test.go"), test)                                     // edited since: green

	stdout, code := toddExec(t, dir, "", nil, "check-tree", "HEAD^", "HEAD")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || code != 1 || got.Verdict != "deny" || got.Cause != "red" {
		t.Errorf("got exit %d %s %q (%s, %v), want exit 1 deny red", code, got.Verdict, got.Cause, got.Reason, err)
	}
	status := exec.Command("git", "status", "--porcelain")
	status.Dir = dir
	if out, err := status.Output(); err != nil || string(out) != " M calc_test.go\n" {
		t.Errorf("project changed (%v):\n%s", err, out)
	}
}

// A checkpoint judges a change to tests only on a git worktree of the base
// (Q75). When git cannot add one, the checkpoint fails closed.
func TestCheckTreeBaseCheckoutFails(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})
	write(t, filepath.Join(dir, "calc_test.go"), strings.Replace(test, "want 5", "Add(2, 3) should be 5", 1))
	write(t, filepath.Join(dir, ".git", "worktrees"), "a file: git cannot add a worktree")

	stdout, code := toddExec(t, dir, "", nil, "check-tree", "HEAD")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || code != 2 || got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Errorf("got exit %d %s %q (reason %q, %v), want exit 2 deny \"todd-error\"", code, got.Verdict, got.Cause, got.Reason, err)
	}
}

// The worktree of the base is gone after the checkpoint: the project's git
// lists only its own.
func TestCheckTreeLeavesNoWorktree(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})
	write(t, filepath.Join(dir, "calc_test.go"), strings.Replace(test, "want 5", "Add(2, 3) should be 5", 1))

	toddExec(t, dir, "", []string{"TODD_TEST_TIMEOUT=2m"}, "check-tree", "HEAD")

	list := exec.Command("git", "worktree", "list", "--porcelain")
	list.Dir = dir
	out, err := list.Output()
	if n := strings.Count(string(out), "worktree "); err != nil || n != 1 {
		t.Errorf("git lists %d worktrees (%v), want 1:\n%s", n, err, out)
	}
}

// The cache of the base's worktree goes with it: checkpoint after
// checkpoint, the cache holds no more projects.
func TestCheckTreeLeavesNoCache(t *testing.T) {
	t.Parallel()
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})
	write(t, filepath.Join(dir, "calc_test.go"), strings.Replace(test, "want 5", "Add(2, 3) should be 5", 1))
	cache := t.TempDir()
	env := []string{"TODD_TEST_TIMEOUT=2m", "XDG_CACHE_HOME=" + cache}

	toddExec(t, dir, "", env, "check-tree", "HEAD")
	first, _ := os.ReadDir(filepath.Join(cache, "todd"))
	toddExec(t, dir, "", env, "check-tree", "HEAD")
	second, _ := os.ReadDir(filepath.Join(cache, "todd"))

	if len(second) != len(first) {
		t.Errorf("the cache holds %d projects after the second checkpoint, %d after the first", len(second), len(first))
	}
}
