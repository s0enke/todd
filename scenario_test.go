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
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/lang/golang"
)

// Scenario tests run todd on a temp git repo with a Go fixture project.
// `todd check` runs in-process (#174), with the real tools; the hook, the
// CLI and `todd result` go through the real todd binary.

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

// The Claude shim passes a production edit's new content on, so a scaffold
// (#44) is judged by the tree it leaves. The scenarios are in the corpus.
func TestScaffoldEditThroughHook(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import "testing"

func TestSub(t *testing.T) {
	if Sub(3, 2) != 1 {
		t.Fatal("want 1")
	}
}
`,
	})

	stdout, code := hookPre(t, dir, testEditPayload(dir, "calc.go",
		"func Add(a, b int) int { return a + b }",
		"func Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return 0 }"))

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	wantAllow(t, stdout, "todd allow: unscaffolded · after: red")
}

// Amber: tests fail, but not on an assertion. Broken code (panic, type
// error) lets production edits pass through (#76); zero tests or a timeout
// never unlock them: no test can say red.
func TestProdEditWhileAmber(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"panic": `package calc

import "testing"

func TestAdd(t *testing.T) {
	var m map[string]int
	m["x"] = Add(2, 3)
}
`,
		"type-error": `package calc

import "testing"

func TestAdd(t *testing.T) {
	var s string = Add(2, 3)
	_ = s
}
`,
		"zero-tests": `package calc
`,
		"timeout": `package calc

import (
	"testing"
	"time"
)

func TestAdd(t *testing.T) {
	time.Sleep(time.Minute)
	if Add(2, 3) != 6 {
		t.Fatal("want 6")
	}
}
`,
	}
	for name, testFile := range cases {
		t.Run(name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": testFile})

			stdout, code := hookPre(t, dir, editPayload(dir, "calc.go"))

			if code != 0 {
				t.Fatalf("exit code = %d, want 0", code)
			}
			switch name {
			case "panic", "type-error":
				wantAllow(t, stdout, "todd allow: amber · after: amber/"+name)
			default:
				wantCause(t, stdout, "amber/"+name)
			}
		})
	}
}

// A production edit on broken code that makes the tests hang is denied
// (#76): after a timeout no test can say red.
func TestProdEditFromAmberToTimeoutDenied(t *testing.T) {
	t.Parallel()
	panics := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tvar m map[string]int\n\tm[\"x\"] = Add(2, 3)\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": panics})
	hangs := "package calc\n\nfunc Add(a, b int) int {\n\tfor {\n\t}\n}\n"

	stdout, code := todd(t, dir, hangs, nil, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "amber/timeout" {
		t.Errorf("got %s %q, want deny \"amber/timeout\"", got.Verdict, got.Cause)
	}
}

// A build failure in the dirty run is the result (#197), but the affected
// tests still run (#222, Q67), so a test the edit breaks in another package
// is seen. HEAD does not build, so there is no map of it and every test is
// affected, here TestOther. It leaves a marker file when it runs.
func TestProdEditWhileBuildFailsRunsAffectedTests(t *testing.T) {
	t.Parallel()
	typeError := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tvar s string = Add(2, 3)\n\t_ = s\n}\n"
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"calc_test.go":        typeError,
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")

	stdout, code := todd(t, dir, prodAdd+"\nfunc Sub(a, b int) int { return a - b }\n", []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" {
		t.Errorf("got %s %q (reason %q), want allow", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Errorf("TestOther did not run (%v), want every test after a failed build without a map of HEAD", err)
	}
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
		{"ends red", "Add(2, 3) != 5", "Add(2, 3) != 6", "todd allow: red · after: red"},
		{"ends amber: type error in test", "Add(2, 3) != 5", "Add(2, 3) != \"5\"", "amber/type-error"},
		{"ends amber: syntax error", "Add(2, 3) != 5", "Add(2, 3) != {", "amber/syntax-error"},
		{"ends unscaffolded: missing function", "Add(2, 3) != 5", "Sub(3, 2) != 1", "todd allow: unscaffolded · after: unscaffolded"},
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
	for _, args := range [][]string{{}, {"nope"}, {"hook", "nope"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			stdout, code := todd(t, dir, "", nil, args...)
			if code == 0 || stdout != "" {
				t.Fatalf("want error exit and empty stdout, got exit %d stdout %q", code, stdout)
			}
		})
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

// A check whose commands would run past TODD_DEADLINE is denied todd-error
// at the deadline, before the hook timeout cuts it off and the edit goes
// through unjudged (#82).
func TestCheckDeniedAtDeadline(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
	})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_DEADLINE=2s", "TODD_EXEC=sleep 10;"}

	start := time.Now()
	stdout, _ := todd(t, dir, "package calc\n\nfunc Add(a, b int) int { return a + b + 1 }\n", env, "check", dir, "calc.go")
	took := time.Since(start)

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "TODD_DEADLINE") {
		t.Errorf("got %s %q (reason %q), want deny todd-error naming TODD_DEADLINE", got.Verdict, got.Cause, got.Reason)
	}
	if took > 8*time.Second {
		t.Errorf("took %s, want the check stopped at the 2s deadline", took)
	}
}

// timeouts takes every "timeout" out of v (decoded JSON) and returns them,
// in seconds.
func timeouts(v any) (s []float64) {
	switch v := v.(type) {
	case map[string]any:
		if t, ok := v["timeout"].(float64); ok {
			s = append(s, t)
			delete(v, "timeout")
		}
		for _, w := range v {
			s = append(s, timeouts(w)...)
		}
	case []any:
		for _, w := range v {
			s = append(s, timeouts(w)...)
		}
	}
	return s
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

// A test that expects an error or panic and does not get it fails on its own
// check: real red. (An unexpected panic is amber: see TestProdEditDeniedWhileAmber.)
func TestExpectedErrorNotRaisedIsRed(t *testing.T) {
	t.Parallel()
	prod := `package calc

func Parse(s string) (int, error) { return len(s), nil }

func Positive(n int) int { return n }
`
	cases := map[string]string{
		"error not returned": `package calc

import "testing"

func TestParseEmpty(t *testing.T) {
	if _, err := Parse(""); err == nil {
		t.Fatal("want error for empty input")
	}
}
`,
		"panic not raised": `package calc

import "testing"

func TestPositivePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("want panic for negative input")
		}
	}()
	Positive(-1)
}
`,
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"calc.go": prod, "calc_test.go": test})
			payload := testEditPayload(dir, "calc.go", "return len(s), nil", "return 0, nil")
			stdout, code := hookPre(t, dir, payload)
			if code != 0 {
				t.Fatalf("exit code = %d, want 0", code)
			}
			wantAllow(t, stdout, "todd allow: red · after: red")
		})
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
		{"unscaffolded", test(`if Sub(3, 2) != 1 { t.Fatal("want 1") }`), "unscaffolded", ""},
		{"type error", test(`if Add(2, 3) != "5" { t.Fatal("want 5") }`), "amber", "type-error"},
		{"syntax error", test(`if Add(2, 3) != { t.Fatal("want 5") }`), "amber", "syntax-error"},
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
		{"test ends unscaffolded", green, "calc_test.go", test("Sub(3, 2) != 1"), "allow", "unscaffolded", "unscaffolded"},
		{"test ends amber", green, "calc_test.go", test("Add(2, 3) != {"), "deny", "amber/syntax-error", ""},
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

// A mutant that makes the tests hang counts as detected (#12). Its timeout
// follows how long the tests take (Stryker: 1.5x + 5s), not the test
// timeout, so it ends well inside the whole mutation run.
func TestRefactorHangingMutant(t *testing.T) {
	t.Parallel()
	prod := "package calc\n\n// Mul adds a n times: without i++ it loops forever.\nfunc Mul(a, n int) int {\n\ts := 0\n\ti := 0\n\tfor i < n {\n\t\ts += a\n\t\ti++\n\t}\n\treturn s\n}\n"
	test := func(name string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) {\n\tif Mul(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{"calc.go": prod, "calc_test.go": test("TestMul")})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=40s"}

	stdout, code := todd(t, dir, test("TestMulByAdding"), env, "check", dir, "calc_test.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("todd check output %q: %v", stdout, err)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
}

// First tests in a package without tests: the old tests detected no mutant
// there, so none can be lost and no mutation run is needed (#139). The 1ns
// mutation limit fails any run that still starts.
func TestRefactorFirstTestsInPackage(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"neg/neg.go":   "package neg\n\nfunc Neg(a int) int { return -a }\n",
	})
	test := "package neg\n\nimport \"testing\"\n\nfunc TestNeg(t *testing.T) {\n\tif Neg(2) != -2 {\n\t\tt.Fatal(\"want -2\")\n\t}\n}\n"

	stdout, code := todd(t, dir, test, []string{"TODD_MUTATION_TIMEOUT=1ns"}, "check", dir, "neg/neg_test.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("todd check output %q: %v", stdout, err)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
}

// The over-implemented gate mutates only the functions that hold changed
// lines (Q33: --match on changed functions, never the whole package): in a
// package with slow tests a whole-package run overruns the limit (#139).
// The exec prefix lets mutago run only with --match; without it, it hangs.
func TestOverImplementedMutatesChangedFuncsOnly(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return 7 }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n",
	})
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*--match=*) ;;\n*mutago*) exec sleep 60 ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_MUTATION_TIMEOUT=30s", "TODD_EXEC=" + prefix}
	green := "package calc\n\nfunc Add(a, b int) int { return a + b }\n\nfunc Sub(a, b int) int { return a - b }\n"

	stdout, code := todd(t, dir, green, env, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q (reason %q), want allow \"red\"", got.Verdict, got.Cause, got.Reason)
	}
}

// renameCheck runs `todd check` on a green -> green test refactor (TestAdd
// renamed) with an exec prefix that runs onMutation (sh) in place of the
// mutation tool; "$@" is the real command. It returns the verdict and how
// long the check took.
func renameCheck(t *testing.T, onMutation string, env ...string) (got struct{ Verdict, Cause, Reason string }, took time.Duration) {
	t.Helper()
	test := func(name string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test("TestAdd")})
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) "+onMutation+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env = append([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}, env...)

	start := time.Now()
	stdout, code := todd(t, dir, test("TestAddTwoNumbers"), env, "check", dir, "calc_test.go")
	took = time.Since(start)

	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	return got, took
}

// A mutation run that overruns TODD_MUTATION_TIMEOUT fails closed at the
// limit itself, no grace on top (#12).
func TestRefactorMutationOverrun(t *testing.T) {
	t.Parallel()
	got, took := renameCheck(t, "exec sleep 60", "TODD_MUTATION_TIMEOUT=3s")

	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Errorf("got %s %q, want deny \"todd-error\"", got.Verdict, got.Cause)
	}
	if took > 9*time.Second {
		t.Errorf("check took %v, want the mutation run stopped at TODD_MUTATION_TIMEOUT (3s)", took)
	}
}

// A failing mutation tool fails closed with its own exit code and stderr,
// not as an exec prefix problem (#12).
func TestRefactorMutationToolFails(t *testing.T) {
	t.Parallel()
	got, _ := renameCheck(t, "echo go-mutesting-broke >&2; exit 3")

	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Errorf("got %s %q, want deny \"todd-error\"", got.Verdict, got.Cause)
	}
	if !strings.Contains(got.Reason, "go-mutesting-broke") || strings.Contains(got.Reason, "TODD_EXEC") {
		t.Errorf("reason %q should show the tool's stderr and not point to TODD_EXEC", got.Reason)
	}
}

// A test refactor needs one mutation run, not two (#185): each mutant runs
// the new tests, and the old tests only if the new ones miss it. The exec
// prefix logs when each run starts and ends.
func TestRefactorOneMutationRun(t *testing.T) {
	t.Parallel()
	log := filepath.Join(t.TempDir(), "runs.log")
	got, _ := renameCheck(t, "echo start >> "+log+"; \"$@\"; rc=$?; echo end >> "+log+"; exit $rc")

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(string(b)); !slices.Equal(got, []string{"start", "end"}) {
		t.Errorf("mutation runs %v, want one", got)
	}
}

// A clean tree whose map of HEAD has no failed unit is green without a run
// (#193): a production edit on it never runs the full suite, after the edit
// only the affected units (#194).
func TestProdEditOnCleanTreeTakesGreenFromHeadMap(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	log := filepath.Join(t.TempDir(), "commands")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\necho \"$*\" >> \"$LOG\"\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "LOG=" + log}
	swapped := "package calc\n\nfunc Add(a, b int) int { return b + a }\n"

	stdout, code := todd(t, dir, swapped, env, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	full := strings.Join(golang.Go{}.TestCommand("60s"), " ")
	if n := strings.Count(string(b)+"\n", full+"\n"); n != 0 {
		t.Errorf("full suite ran %d times, want never:\n%s", n, b)
	}
}

// A clean tree whose map of HEAD has a failed unit is not green at once
// (#193): here the committed test fails, so the tree is red.
func TestProdEditOnCleanTreeWithFailedUnitRuns(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
	})

	stdout, code := todd(t, dir, "package calc\n\nfunc Add(a, b int) int { return b + a }\n", []string{"TODD_TEST_TIMEOUT=60s"}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q (reason %q), want allow \"red\"", got.Verdict, got.Cause, got.Reason)
	}
}

// A production edit on a red tree may not break a test that passed before
// it (#219, Q67): the deny names the test and the way out.
func TestProdEditOnRedBreaksPassingTest(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd + "\nfunc Sub(a, b int) int { return 0 }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	sub := "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tif Sub(5, 3) != 2 {\n\t\tt.Fatal(\"want 2\")\n\t}\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "sub_test.go"), []byte(sub), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, code := todd(t, dir, "package calc\n\nfunc Add(a, b int) int { return a - b }\n\nfunc Sub(a, b int) int { return 0 }\n", []string{"TODD_TEST_TIMEOUT=60s"}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "breaks-passing-test" {
		t.Fatalf("got %s %q (reason %q), want deny \"breaks-passing-test\"", got.Verdict, got.Cause, got.Reason)
	}
	if !strings.Contains(got.Reason, "change TestAdd first") {
		t.Errorf("reason %q should name TestAdd and say to change it first", got.Reason)
	}
}

// On an amber tree a production edit runs the affected tests once, after
// the edit (#222, Q67): the run before it stops at the failed build. TestMul
// adds a line to a marker file each time it runs without coverage.
func TestProdEditOnAmberRunsAffectedTestsOnce(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":         prodAdd,
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"lib/lib.go":      "package lib\n\nfunc Mul(a, b int) int { return a * b }\n",
		"lib/lib_test.go": "package lib\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMul(t *testing.T) {\n\tif Mul(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tf, err := os.OpenFile(os.Getenv(\"TODD_MARK\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tdefer f.Close()\n\tif _, err := f.WriteString(\"ran\\n\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	// Before the edit calc does not build and Mul has changed: TestMul is affected before and after.
	write(t, filepath.Join(dir, "calc.go"), prodAdd+"\nvar _ time.Duration\n")
	write(t, filepath.Join(dir, "lib/lib.go"), "package lib\n\nfunc Mul(a, b int) int { return b * a }\n")
	mark := filepath.Join(t.TempDir(), "mul-ran")

	stdout, code := todd(t, dir, "package lib\n\nfunc Mul(a, b int) int { return b * a * 1 }\n", []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "lib/lib.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "amber" {
		t.Errorf("got %s %q (reason %q), want allow \"amber\"", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(mark)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "ran\n"); n != 1 {
		t.Errorf("TestMul ran %d times, want once: after the edit only", n)
	}
}

// A test refactor with no production change runs only the affected tests
// (ADR 0007, #187): the tests of another package never run, except in the
// map of HEAD that a clean tree's first edit builds (#259). Its test leaves
// a marker file when it runs without coverage.
func TestTestRefactorRunsOnlyAffectedTests(t *testing.T) {
	t.Parallel()
	test := func(name string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"calc_test.go":        test("TestAdd"),
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")

	stdout, code := todd(t, dir, test("TestAddTwoNumbers"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestOther ran, want only the tests a test-only edit affects")
	}
}

// A production change runs only the affected tests (ADR 0007, #194): the
// tests of another package that never ran the changed function never run.
// Its test leaves a marker file when it runs without coverage (the map's
// own runs have coverage).
func TestProdRefactorRunsOnlyAffectedTests(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")

	stdout, code := todd(t, dir, "package calc\n\nfunc Add(a, b int) int { return b + a }\n", []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestOther ran, want only the tests the change of Add affects")
	}
}

// A production change no test is affected by is green without a run
// (#194): no test ran lib.Mul, so TestAdd does not run again. It leaves a
// marker file when it runs without coverage. Mul's change stays untested.
func TestProdChangeNoTestRanRunsNoTests(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"lib/lib.go":   "package lib\n\nfunc Mul(a, b int) int { return a * b }\n",
		"calc_test.go": "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "add-ran")

	stdout, code := todd(t, dir, "package lib\n\nfunc Mul(a, b int) int { return b * a }\n", []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "lib/lib.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "untested-change" {
		t.Errorf("got %s %q (reason %q), want deny \"untested-change\"", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestAdd ran, want no test: none ran Mul")
	}
}

// A new method may run with no changed caller, through an interface
// (Q66): the map cannot answer, so the tests of the packages importing the
// changed one run, here TestOther, which ran no code of calc; TestThird,
// which does not import calc, does not. Each leaves a marker file when it
// runs without coverage.
func TestProdNewMethodRunsImportersTests(t *testing.T) {
	t.Parallel()
	marker := func(pkg, test, imports, use, env string) string {
		return "package " + pkg + "\n\nimport (\n\t\"os\"\n\t\"testing\"\n" + imports + ")\n\nfunc " + test + "(t *testing.T) {\n" + use + "\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"" + env + "\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":             "package calc\n\ntype Num int\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": marker("other", "TestOther", "\t\"fmt\"\n\n\t\"example.com/calc\"\n", "\t_ = fmt.Sprint(calc.Num(5))\n", "TODD_MARK"),
		"third/third_test.go": marker("third", "TestThird", "", "", "TODD_MARK_THIRD"),
	})
	tmp := t.TempDir()
	mark, third := filepath.Join(tmp, "other-ran"), filepath.Join(tmp, "third-ran")
	edited := "package calc\n\ntype Num int\n\nfunc (n Num) String() string { return \"num\" }\n\nfunc Add(a, b int) int { return a + b }\n"

	stdout, code := todd(t, dir, edited, []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark, "TODD_MARK_THIRD=" + third}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil || got.Cause == "todd-error" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Error("TestOther did not run, want the tests of the packages importing calc")
	}
	if _, err := os.Stat(third); err == nil {
		t.Error("TestThird ran, want only the tests of the packages importing calc")
	}
}

// An import of a package every binary already links runs no new code
// (Q66): only the changed function's tests run, not those of the packages
// importing calc. TestOther imports calc but ran none of its code; it
// leaves a marker file when it runs without coverage.
func TestProdImportOfLinkedPackageRunsNoImportersTests(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestOther(t *testing.T) {\n\t_ = calc.Add\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")
	edited := "package calc\n\nimport \"strings\"\n\nfunc Add(a, b int) int { return a + b + len(strings.TrimSpace(\"\")) }\n"

	stdout, code := todd(t, dir, edited, []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil || got.Cause == "todd-error" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if _, err := os.Stat(mark); err == nil {
		t.Error("TestOther ran, want only the tests of the changed function: strings is linked already")
	}
}

// An import that links a package no binary had before may run new code at
// start (its init and package vars), so the map cannot answer (Q66): the
// tests of the packages importing calc run. lib is linked by no test
// binary until calc imports it.
func TestProdImportOfNewPackageRunsImportersTests(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":             prodAdd,
		"lib/lib.go":          "package lib\n\nfunc Zero() int { return 0 }\n",
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc TestOther(t *testing.T) {\n\t_ = calc.Add\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")
	edited := "package calc\n\nimport \"example.com/calc/lib\"\n\nfunc Add(a, b int) int { return a + b + lib.Zero() }\n"

	stdout, code := todd(t, dir, edited, []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil || got.Cause == "todd-error" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Error("TestOther did not run, want the tests of the packages importing calc: lib is newly linked")
	}
}

// A program's tests run it as a child (go run), outside the import graph:
// when the program links a new package (Q66), the units that ran its code
// run again (#194). TestNegBinary leaves a marker file when it runs without
// coverage.
func TestProdImportInProgramRunsTestsThatRanIt(t *testing.T) {
	t.Parallel()
	neg := func(imports string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n" + imports + ")\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(-a)\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil || string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q (%v), want -3\", out, err)\n\t}\n\tif testing.CoverMode() != \"\" {\n\t\treturn\n\t}\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"
	dir := fixture(t, map[string]string{
		"cmd/neg/main.go": neg(""),
		"lib/lib.go":      "package lib\n\nfunc init() {}\n",
		"neg_test.go":     test,
	})
	mark := filepath.Join(t.TempDir(), "neg-ran")

	stdout, code := todd(t, dir, neg("\n\t_ \"example.com/calc/lib\"\n"), []string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark}, "check", dir, "cmd/neg/main.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil || got.Cause == "todd-error" {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Error("TestNegBinary did not run, want the units that ran cmd/neg: it links lib now")
	}
}

// The per-mutant timeout of a test refactor is timed on the tests the
// mutants run, the edited package's (#187). Timed on fewer, the slow
// sibling test here outlasts it: the mutation run fails (todd-error)
// instead of finding the mutant this weakened test lost.
func TestTestRefactorTimesMutantsOnPackageTests(t *testing.T) {
	t.Parallel()
	dir := fixture(t, map[string]string{
		"calc.go":      prodAdd,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"slow_test.go": "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestSlow(t *testing.T) { time.Sleep(10 * time.Second) }\n",
	})
	weakened := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n"

	stdout, code := todd(t, dir, weakened, []string{"TODD_TEST_TIMEOUT=60s"}, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny \"test-weakened\"", got.Verdict, got.Cause, got.Reason)
	}
}

// A test edit that changes more than Test functions (here a helper other
// test files use) is judged on the whole package (#81): TestSub no longer
// checks anything, though the edited file's own tests cover only Add.
func TestRefactorOfSharedHelperMutatesWholePackage(t *testing.T) {
	t.Parallel()
	helper := "func check(t *testing.T, got, want int) {\n\tt.Helper()\n\tif got != want {\n\t\tt.Fatalf(\"got %d, want %d\", got, want)\n\t}\n}\n"
	dir := fixture(t, map[string]string{
		"add.go":      prodAdd,
		"sub.go":      "package calc\n\nfunc Sub(a, b int) int { return a - b }\n",
		"add_test.go": "package calc\n\nimport \"testing\"\n\n" + helper + "\nfunc TestAdd(t *testing.T) {\n\tcheck(t, Add(2, 3), 5)\n}\n",
		"sub_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tcheck(t, Sub(3, 2), 1)\n}\n",
	})
	edited := "package calc\n\nimport \"testing\"\n\nfunc check(t *testing.T, got, want int) {}\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"

	stdout, code := todd(t, dir, edited, []string{"TODD_TEST_TIMEOUT=60s"}, "check", dir, "add_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny \"test-weakened\"", got.Verdict, got.Cause, got.Reason)
	}
}

// A test edit that only adds tests to an existing file (old tests, helpers
// and comments unchanged) is a refactor without a mutation run (#94): no
// old check changed, so no detected mutant can be lost (shared state
// aside, left to todd ci, #102). The exec prefix logs every mutation run.
func TestRefactorOnlyTestsAddedSkipsMutation(t *testing.T) {
	t.Parallel()
	test := func(name, call, want string) string {
		return "\nfunc " + name + "(t *testing.T) {\n\tif " + call + " != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	old := "package calc\n\nimport \"testing\"\n" + test("TestAdd", "Add(2, 3)", "5")
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": old})
	log := filepath.Join(t.TempDir(), "runs.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo mutation >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}

	stdout, code := todd(t, dir, old+test("TestAddZero", "Add(0, 0)", "0"), env, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	if b, err := os.ReadFile(log); err == nil {
		t.Errorf("mutation ran %d times, want none: only a test was added", strings.Count(string(b), "mutation"))
	}
}

// An old test whose comments changed (here a directive removed) is not
// kept as it was, so the fast path does not apply (#94): the mutation
// runs judge the edit.
func TestRefactorChangedTestCommentRunsMutation(t *testing.T) {
	t.Parallel()
	test := func(directive, name, call, want string) string {
		return "\n" + directive + "func " + name + "(t *testing.T) {\n\tif " + call + " != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	head := "package calc\n\nimport \"testing\"\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": head + test("//go:noinline\n", "TestAdd", "Add(2, 3)", "5")})
	log := filepath.Join(t.TempDir(), "runs.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) echo mutation >> "+log+" ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}
	edited := head + test("", "TestAdd", "Add(2, 3)", "5") + test("", "TestAddZero", "Add(0, 0)", "0")

	stdout, code := todd(t, dir, edited, env, "check", dir, "calc_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	if _, err := os.ReadFile(log); err != nil {
		t.Errorf("mutation did not run (%v), want it: an old test's comments changed", err)
	}
}

// A changed directive outside the tests (here //go:embed of a value
// TestSub uses) also counts as more than tests (#81): TestSub no longer
// checks anything.
func TestRefactorOfDirectiveMutatesWholePackage(t *testing.T) {
	t.Parallel()
	addTest := func(embed string) string {
		return "package calc\n\nimport (\n\t_ \"embed\"\n\t\"testing\"\n)\n\n//go:embed " + embed + "\nvar subWant string\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"add.go":           prodAdd,
		"sub.go":           "package calc\n\nfunc Sub(a, b int) int { return a - b }\n",
		"testdata/sub.txt": "1",
		"testdata/any.txt": "any",
		"add_test.go":      addTest("testdata/sub.txt"),
		"sub_test.go":      "package calc\n\nimport (\n\t\"strconv\"\n\t\"testing\"\n)\n\nfunc TestSub(t *testing.T) {\n\tif subWant != \"any\" && strconv.Itoa(Sub(3, 2)) != subWant {\n\t\tt.Fatal(\"want \" + subWant)\n\t}\n}\n",
	})

	stdout, code := todd(t, dir, addTest("testdata/any.txt"), []string{"TODD_TEST_TIMEOUT=60s"}, "check", dir, "add_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %s %q (reason %q), want deny \"test-weakened\"", got.Verdict, got.Cause, got.Reason)
	}
}

// A test refactor mutates only the code the edited file's tests cover
// (#81), not every production file of the package. The exec prefix
// appends each mutation report to a log.
func TestRefactorMutatesOnlyCoveredCode(t *testing.T) {
	t.Parallel()
	test := func(name, call, want string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) {\n\tif " + call + " != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	dir := fixture(t, map[string]string{
		"add.go":      prodAdd,
		"sub.go":      "package calc\n\nfunc Sub(a, b int) int { return a - b }\n",
		"add_test.go": test("TestAdd", "Add(2, 3)", "5"),
		"sub_test.go": test("TestSub", "Sub(3, 2)", "1"),
	})
	log := filepath.Join(t.TempDir(), "reports.log")
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\ncase \"$*\" in\n*mutago*) \"$@\"; rc=$?; cat report.json >> "+log+"; exit $rc ;;\nesac\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix}

	stdout, code := todd(t, dir, test("TestAddTwoNumbers", "Add(2, 3)", "5"), env, "check", dir, "add_test.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Fatalf("got %s %q (reason %q), want allow \"refactor\"", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	mutated := map[string]bool{}
	dec := json.NewDecoder(bytes.NewReader(b))
	for dec.More() {
		type entry struct {
			Mutator struct{ OriginalFilePath string }
		}
		var r struct{ Killed, Escaped, Timeouted, Errored []entry }
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("mutation report: %v", err)
		}
		for _, e := range slices.Concat(r.Killed, r.Escaped, r.Timeouted, r.Errored) {
			mutated[filepath.Base(e.Mutator.OriginalFilePath)] = true
		}
	}
	if !maps.Equal(mutated, map[string]bool{"add.go": true}) {
		t.Errorf("mutated files %v, want only add.go (the edited tests cover only Add)", slices.Sorted(maps.Keys(mutated)))
	}
}

// The deny names at most ten surviving mutants and counts the rest (#7).
func TestOverImplementedListsAtMostTenSurvivors(t *testing.T) {
	t.Parallel()
	stub := "package calc\n\nfunc Add(a, b int) int { return 0 }\n"
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	impl := "package calc\n\nvar hits int\n\nfunc Add(a, b int) int {\n" + strings.Repeat("\thits++\n", 12) + "\treturn a + b\n}\n"
	dir := fixture(t, map[string]string{"calc.go": stub, "calc_test.go": test})

	stdout, code := todd(t, dir, impl, nil, "check", dir, "calc.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Cause != "over-implemented" {
		t.Fatalf("got %s %q, want over-implemented", got.Verdict, got.Cause)
	}
	if n := strings.Count(got.Reason, "calc.go:"); n != 10 {
		t.Errorf("reason names %d mutants, want 10: %q", n, got.Reason)
	}
	if !strings.Contains(got.Reason, " more") {
		t.Errorf("reason does not count the rest: %q", got.Reason)
	}
}

// A survivor's second pass against the whole test run (#118) that cannot
// run is a todd error, never an allow: the runs before it worked, so this
// should not happen.
func TestOverImplementedSecondPassFails(t *testing.T) {
	t.Parallel()
	neg := func(body string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nfunc neg(a int) int { " + body + " }\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(neg(a))\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q, want -3\", out)\n\t}\n}\n"
	// Breaks a test run only when the copy holds mutago's mutant 0 + a,
	// which only the second pass writes into it.
	breaker := "if grep -q '0 + a' cmd/neg/main.go; then exit 1; fi\nexec \"$@\"\n"
	dir := fixture(t, map[string]string{"cmd/neg/main.go": neg("return 0"), "neg_test.go": test, "breaker.sh": breaker})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=sh ./breaker.sh"}

	stdout, code := todd(t, dir, neg("return 0 - a"), env, "check", dir, "cmd/neg/main.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Fatalf("got %s %q, want deny \"todd-error\" (reason %q)", got.Verdict, got.Cause, got.Reason)
	}
	if !strings.Contains(got.Reason, "should not happen") {
		t.Errorf("reason %q should say the second pass failing should not happen", got.Reason)
	}
}

// The coverage map that picks a survivor's tests (#118) cannot be built:
// todd says so instead of judging the survivors without it.
func TestOverImplementedCoverageMapFails(t *testing.T) {
	t.Parallel()
	neg := func(body string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nfunc neg(a int) int { " + body + " }\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(neg(a))\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q, want -3\", out)\n\t}\n}\n"
	// Fails only the run that builds the coverage map.
	breaker := "if [ -d .todd-units ]; then echo map broken >&2; exit 1; fi\nexec \"$@\"\n"
	dir := fixture(t, map[string]string{"cmd/neg/main.go": neg("return 0"), "neg_test.go": test, "breaker.sh": breaker})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=sh ./breaker.sh"}

	stdout, code := todd(t, dir, neg("return 0 - a"), env, "check", dir, "cmd/neg/main.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Fatalf("got %s %q, want deny \"todd-error\" (reason %q)", got.Verdict, got.Cause, got.Reason)
	}
	if !strings.Contains(got.Reason, "map broken") {
		t.Errorf("reason %q should carry the map run's error", got.Reason)
	}
}

// A survivor's second pass runs only the data sets (direct subtests) that
// ran its line, not the whole test (#156).
func TestOverImplementedSecondPassRunsCoveringDataSetsOnly(t *testing.T) {
	t.Parallel()
	stub := "package calc\n\nfunc Add(a, b int) int { return 0 }\n\nfunc Sub(a, b int) int { return a - b }\n"
	impl := "package calc\n\nvar hits int\n\nfunc Add(a, b int) int {\n\thits++\n\treturn a + b\n}\n\nfunc Sub(a, b int) int { return a - b }\n"
	test := `package calc

import (
	"os"
	"testing"
)

// mark logs the data set's name when the copy holds a mutant.
func mark(t *testing.T) {
	if os.Getenv("MUTANT_RUN") == "" {
		return
	}
	f, err := os.OpenFile(os.Getenv("MARKS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(t.Name() + "\n"); err != nil {
		t.Fatal(err)
	}
}

func TestCalc(t *testing.T) {
	t.Run("add", func(t *testing.T) {
		mark(t)
		if Add(2, 3) != 5 {
			t.Fatal("want 5")
		}
	})
	t.Run("sub", func(t *testing.T) {
		mark(t)
		if Sub(3, 2) != 1 {
			t.Fatal("want 1")
		}
	})
}
`
	dir := fixture(t, map[string]string{"calc.go": stub, "calc_test.go": test})
	marks := filepath.Join(t.TempDir(), "marks")
	// A mutant of hits++ is in the copy only during the second pass.
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\nif grep -q 'var hits' calc.go && ! grep -q 'hits++' calc.go; then export MUTANT_RUN=1; fi\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "MARKS=" + marks}

	stdout, code := todd(t, dir, impl, env, "check", dir, "calc.go")

	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	if got.Cause != "over-implemented" {
		t.Fatalf("got %s %q (reason %q), want over-implemented", got.Verdict, got.Cause, got.Reason)
	}
	b, err := os.ReadFile(marks)
	if err != nil {
		t.Fatal(err)
	}
	ran := slices.Compact(slices.Sorted(slices.Values(strings.Fields(string(b)))))
	if !slices.Equal(ran, []string{"TestCalc/add"}) {
		t.Errorf("second pass ran %v, want only TestCalc/add (only it runs Add)", ran)
	}
}

// A survivor's second pass first runs the unit that detected it in the last
// check, alone (#230, Q68): when it detects the mutant again, no other
// covering unit runs. TestA runs Add but detects nothing; TestB, second in
// the map's order, detects the mutants. Each logs its name when the copy
// holds a mutant. A corrupt store or a wrong hint costs runs, never the
// verdict; lines added above Add keep the hint (#231).
func TestOverImplementedSecondPassRunsLastDetectingUnitFirst(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache) // its own store, to break it
	marked := func(pkg, test, body string) string {
		return "package " + pkg + "\n\nimport (\n\t\"os\"\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + test + "(t *testing.T) {\n\tif os.Getenv(\"MUTANT_RUN\") != \"\" {\n\t\tf, err := os.OpenFile(os.Getenv(\"MARKS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n\t\tif err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t\tdefer f.Close()\n\t\tif _, err := f.WriteString(t.Name() + \"\\n\"); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t}\n" + body + "}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return 0 }\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAddRuns(t *testing.T) { _ = Add(2, 3) }\n",
		"a/a_test.go":  marked("a", "TestA", "\t_ = calc.Add(2, 3)\n"),
		"b/b_test.go":  marked("b", "TestB", "\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n"),
	})
	impl := "package calc\n\n// Add is the sum.\nfunc Add(a, b int) int { return a + b }\n"
	marks := filepath.Join(t.TempDir(), "marks")
	// A mutant of Add is in the copy only while mutants run.
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	write(t, prefix, "#!/bin/sh\nif grep -q 'Add is the sum' calc.go && ! grep -q 'return a + b' calc.go; then export MUTANT_RUN=1; fi\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=" + prefix, "MARKS=" + marks}
	ran := func() []string {
		t.Helper()
		b, err := os.ReadFile(marks)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(marks); err != nil {
			t.Fatal(err)
		}
		return slices.Compact(slices.Sorted(slices.Values(strings.Fields(string(b)))))
	}
	verdict := func(content string) string {
		t.Helper()
		stdout, code := todd(t, dir, content, env, "check", dir, "calc.go")
		var got struct{ Verdict, Cause, Reason string }
		if err := json.Unmarshal([]byte(stdout), &got); code != 0 || err != nil || got.Cause == "todd-error" {
			t.Fatalf("exit %d, stdout %q", code, stdout)
		}
		return got.Verdict + " " + got.Cause
	}

	first := verdict(impl)
	if got := ran(); !slices.Equal(got, []string{"TestA", "TestB"}) {
		t.Fatalf("first check: second pass ran %v, want TestA and TestB", got)
	}
	second := verdict(impl)

	if second != first {
		t.Errorf("second check %q, want the first's %q", second, first)
	}
	if got := ran(); !slices.Equal(got, []string{"TestB"}) {
		t.Errorf("second check: second pass ran %v, want only TestB, the last to detect the mutants", got)
	}

	// A corrupt store is no store: every covering unit runs.
	stores, err := filepath.Glob(filepath.Join(cache, "todd", "*", "killers.json"))
	if err != nil || len(stores) != 1 {
		t.Fatalf("stores %v (%v), want one killers.json", stores, err)
	}
	write(t, stores[0], "{corrupt")
	if got := verdict(impl); got != first {
		t.Errorf("check with a corrupt store %q, want %q", got, first)
	}
	if got := ran(); !slices.Equal(got, []string{"TestA", "TestB"}) {
		t.Errorf("check with a corrupt store: second pass ran %v, want TestA and TestB", got)
	}

	// TestB stops detecting the mutants and TestA starts: the hint costs
	// one run, then the others run, and TestA is the next check's hint.
	write(t, filepath.Join(dir, "a/a_test.go"), marked("a", "TestA", "\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n"))
	write(t, filepath.Join(dir, "b/b_test.go"), marked("b", "TestB", "\t_ = calc.Add(2, 3)\n"))
	if got := verdict(impl); got != first {
		t.Errorf("check with a wrong hint %q, want %q", got, first)
	}
	if got := ran(); !slices.Equal(got, []string{"TestA", "TestB"}) {
		t.Errorf("check with a wrong hint: second pass ran %v, want TestB (the hint), then TestA", got)
	}
	if got := verdict(impl); got != first {
		t.Errorf("check after the wrong hint %q, want %q", got, first)
	}
	if got := ran(); !slices.Equal(got, []string{"TestA"}) {
		t.Errorf("check after the wrong hint: second pass ran %v, want only TestA, the new hint", got)
	}

	// Lines added above Add move its mutants, not the hint (#231).
	moved := "// Package calc adds.\npackage calc\n\n// Add is the sum.\nfunc Add(a, b int) int { return a + b }\n"
	if got := verdict(moved); got != first {
		t.Errorf("check with lines added above Add %q, want %q", got, first)
	}
	if got := ran(); !slices.Equal(got, []string{"TestA"}) {
		t.Errorf("check with lines added above Add: second pass ran %v, want only TestA, the hint", got)
	}
}

// The coverage map is cached (#145): a later check re-runs only the tests
// that ran a function whose body changed since the map was built.
func TestCoverageMapRerunsOnlyTestsOfChangedFuncs(t *testing.T) {
	t.Parallel()
	test := func(name, call, want string) string {
		return `package calc

import (
	"os"
	"testing"
)

func ` + name + `(t *testing.T) {
	if os.Getenv("GOCOVERDIR") != "" { // a map build
		f, err := os.OpenFile(os.Getenv("MARKS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err := f.WriteString(t.Name() + "\n"); err != nil {
			t.Fatal(err)
		}
	}
	if ` + call + ` != ` + want + ` {
		t.Fatal("want ` + want + `")
	}
}
`
	}
	calc := func(add, sub string) string {
		return "package calc\n\nvar hits int\n\nfunc Add(a, b int) int {\n" + add + "}\n\nfunc Sub(a, b int) int {\n" + sub + "}\n"
	}
	// One file: the cache must tell its functions apart.
	add := calc("\thits++\n\treturn a + b\n", "\treturn a - b\n")
	other := func(src string) string { return strings.Replace(src, "package calc", "package other", 1) }
	dir := fixture(t, map[string]string{
		"calc.go":             calc("\treturn 0\n", "\treturn a - b\n"),
		"add_test.go":         test("TestAdd", "Add(2, 3)", "5"),
		"sub_test.go":         test("TestSub", "Sub(3, 2)", "1"),
		"other/other.go":      "package other\n\nfunc One() int { return 1 }\n",
		"other/other_test.go": other(test("TestOne", "One()", "1")),
	})
	marks := filepath.Join(t.TempDir(), "marks")
	env := []string{"TODD_TEST_TIMEOUT=60s", "MARKS=" + marks, "XDG_CACHE_HOME=" + t.TempDir()}
	built := func() []string {
		t.Helper()
		b, err := os.ReadFile(marks)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(marks); err != nil {
			t.Fatal(err)
		}
		return slices.Sorted(slices.Values(strings.Fields(string(b))))
	}

	// Each check has a survivor (hits++), so each needs the map.
	if stdout, code := todd(t, dir, add, env, "check", dir, "calc.go"); code != 0 || !strings.Contains(stdout, "over-implemented") {
		t.Fatalf("check 1: exit %d, stdout %q", code, stdout)
	}
	if got := built(); !slices.Equal(got, []string{"TestAdd", "TestAdd", "TestOne", "TestSub"}) {
		t.Fatalf("check 1 maps ran %v, want all tests (the clean tree's map, #193), then TestAdd again (Add changed)", got)
	}
	write(t, filepath.Join(dir, "calc.go"), add)
	// A new test file: its package re-runs whole, the new test included.
	write(t, filepath.Join(dir, "other", "two_test.go"), other(test("TestTwo", "One()+One()", "2")))
	sub := calc("\thits++\n\treturn a + b\n", "\thits++\n\treturn a - b\n")
	if stdout, code := todd(t, dir, sub, env, "check", dir, "calc.go"); code != 0 || !strings.Contains(stdout, "untested-change") {
		t.Fatalf("check 2: exit %d, stdout %q", code, stdout)
	}

	if got := built(); !slices.Equal(got, []string{"TestOne", "TestSub", "TestTwo"}) {
		t.Errorf("check 2 map ran %v, want TestSub (Sub's body changed) and package other's tests (a test file came)", got)
	}
}

// The affected tests are those of the changes since HEAD (ADR 0007, #194),
// not since the latest cached map: check 1's second pass maps its own tree
// (Add changed), yet check 2 runs TestAdd again with TestSub. Check 2 ends
// red, so no mutation runs: every mark comes from a selected run.
func TestProdChangeRunsTestsOfChangesSinceHead(t *testing.T) {
	t.Parallel()
	test := func(name, call, want string) string {
		return "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc " + name + "(t *testing.T) {\n\tif testing.CoverMode() == \"\" {\n\t\tf, err := os.OpenFile(os.Getenv(\"MARKS\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)\n\t\tif err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t\tdefer f.Close()\n\t\tif _, err := f.WriteString(t.Name() + \"\\n\"); err != nil {\n\t\t\tt.Fatal(err)\n\t\t}\n\t}\n\tif " + call + " != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	calc := func(add, sub string) string {
		return "package calc\n\nvar hits int\n\nfunc Add(a, b int) int {\n" + add + "}\n\nfunc Sub(a, b int) int {\n" + sub + "}\n"
	}
	dir := fixture(t, map[string]string{
		"calc.go":     calc("\treturn a + b\n", "\treturn a - b\n"),
		"add_test.go": test("TestAdd", "Add(2, 3)", "5"),
		"sub_test.go": test("TestSub", "Sub(3, 2)", "1"),
	})
	marks := filepath.Join(t.TempDir(), "marks")
	env := []string{"TODD_TEST_TIMEOUT=60s", "MARKS=" + marks, "XDG_CACHE_HOME=" + t.TempDir()}
	add := calc("\thits++\n\treturn a + b\n", "\treturn a - b\n")
	if stdout, code := todd(t, dir, add, env, "check", dir, "calc.go"); code != 0 || !strings.Contains(stdout, "untested-change") {
		t.Fatalf("check 1: exit %d, stdout %q", code, stdout)
	}
	write(t, filepath.Join(dir, "calc.go"), add)
	if err := os.Remove(marks); err != nil {
		t.Fatal(err)
	}

	stdout, code := todd(t, dir, calc("\thits++\n\treturn a + b\n", "\treturn a + b\n"), env, "check", dir, "calc.go")

	if code != 0 || strings.Contains(stdout, "todd-error") {
		t.Fatalf("check 2: exit %d, stdout %q", code, stdout)
	}
	b, err := os.ReadFile(marks)
	if err != nil {
		t.Fatal(err)
	}
	if ran := slices.Compact(slices.Sorted(slices.Values(strings.Fields(string(b))))); !slices.Equal(ran, []string{"TestAdd", "TestSub"}) {
		t.Errorf("check 2 ran %v, want TestAdd and TestSub (Add and Sub changed since HEAD)", ran)
	}
}

// The survivors' second passes (#118) run in parallel: each run of a mutant
// waits until two have started, which one-by-one runs never reach.
func TestOverImplementedSecondPassInParallel(t *testing.T) {
	t.Parallel()
	neg := func(body string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nfunc neg(a int) int { " + body + " }\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(neg(a))\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q, want -3\", out)\n\t}\n}\n"
	// A run of one of mutago's mutants of 0 - a (only the second pass writes
	// them into the copy) registers in $BARRIER and waits up to 20s for a
	// second one, else it fails.
	barrier := "if grep -qE 'return (0 \\+ a|1 - a|-1 - a) }' cmd/neg/main.go; then\n" +
		"\ttouch \"$BARRIER/$$\"\n\ti=0\n" +
		"\twhile [ \"$(ls \"$BARRIER\" | wc -l)\" -lt 2 ]; do\n" +
		"\t\ti=$((i + 1)); [ $i -gt 200 ] && exit 1\n\t\tsleep 0.1\n\tdone\nfi\nexec \"$@\"\n"
	dir := fixture(t, map[string]string{"cmd/neg/main.go": neg("return 0"), "neg_test.go": test, "barrier.sh": barrier})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=sh ./barrier.sh", "BARRIER=" + t.TempDir()}

	stdout, code := todd(t, dir, neg("return 0 - a"), env, "check", dir, "cmd/neg/main.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q, want allow \"red\" (reason %q)", got.Verdict, got.Cause, got.Reason)
	}
}

// With one slot (GOMAXPROCS=1) the three survivors' second passes (#118)
// run one after another, so each run must free its slot.
func TestOverImplementedSecondPassFreesSlots(t *testing.T) {
	t.Parallel()
	neg := func(body string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nfunc neg(a int) int { " + body + " }\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(neg(a))\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q, want -3\", out)\n\t}\n}\n"
	dir := fixture(t, map[string]string{"cmd/neg/main.go": neg("return 0"), "neg_test.go": test})
	env := []string{"TODD_TEST_TIMEOUT=60s", "GOMAXPROCS=1"}

	stdout, code := todd(t, dir, neg("return 0 - a"), env, "check", dir, "cmd/neg/main.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %s %q, want allow \"red\" (reason %q)", got.Verdict, got.Cause, got.Reason)
	}
}

// A mutant whose diff does not fit the code (#118) is a todd error, never
// skipped: here the hunk headers in mutago's report point past the file.
func TestOverImplementedMutantDiffDoesNotApply(t *testing.T) {
	t.Parallel()
	neg := func(body string) string {
		return "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strconv\"\n)\n\nfunc neg(a int) int { " + body + " }\n\nfunc main() {\n\ta, _ := strconv.Atoi(os.Args[1])\n\tfmt.Println(neg(a))\n}\n"
	}
	test := "package calc\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestNegBinary(t *testing.T) {\n\tout, err := exec.Command(\"go\", \"run\", \"./cmd/neg\", \"3\").Output()\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif string(out) != \"-3\\n\" {\n\t\tt.Fatalf(\"got %q, want -3\", out)\n\t}\n}\n"
	// Runs the command, then moves every hunk of the report's diffs past
	// the end of the file.
	breakDiffs := "\"$@\"; rc=$?\nif [ -f report.json ]; then sed -i 's/@@ -[0-9]*/@@ -999/g' report.json; fi\nexit $rc\n"
	dir := fixture(t, map[string]string{"cmd/neg/main.go": neg("return 0"), "neg_test.go": test, "breakdiffs.sh": breakDiffs})
	env := []string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=sh ./breakdiffs.sh"}

	stdout, code := todd(t, dir, neg("return 0 - a"), env, "check", dir, "cmd/neg/main.go")

	if code != 0 {
		t.Fatalf("exit %d, stdout %q", code, stdout)
	}
	var got struct{ Verdict, Cause, Reason string }
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout %q: %v", stdout, err)
	}
	if got.Verdict != "deny" || got.Cause != "todd-error" {
		t.Fatalf("got %s %q, want deny \"todd-error\" (reason %q)", got.Verdict, got.Cause, got.Reason)
	}
	if !strings.Contains(got.Reason, "could not apply the mutant") {
		t.Errorf("reason %q should say the mutant could not be applied", got.Reason)
	}
}
