package todd_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Scenario tests drive the real todd binary: a temp git repo with a Go
// fixture project, Claude hook JSON on stdin, assertions on stdout + exit code.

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

// todd runs the todd binary with args in dir and returns stdout and exit code.
func todd(t *testing.T, dir, stdin string, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(toddBin, args...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), "TODD_TEST_TIMEOUT=2s"), env...)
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

func TestProdEditDeniedWhileAllTestsPass(t *testing.T) {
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
	if reason := denyReason(t, stdout); !strings.Contains(reason, "no failing test") {
		t.Errorf("reason %q should say there is no failing test", reason)
	}
}

func TestProdEditAllowedWhenTestFailsOnAssertion(t *testing.T) {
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

	if code != 0 || stdout != "" {
		t.Fatalf("want allow (exit 0, empty stdout), got exit %d stdout %q", code, stdout)
	}
}

// Amber: tests fail, but not on an assertion. Never unlocks production edits.
func TestProdEditDeniedWhileAmber(t *testing.T) {
	cases := map[string]string{
		"panic": `package calc

import "testing"

func TestAdd(t *testing.T) {
	var m map[string]int
	m["x"] = Add(2, 3)
}
`,
		"compile": `package calc

import "testing"

func TestSub(t *testing.T) {
	if Sub(3, 2) != 1 {
		t.Fatal("want 1")
	}
}
`,
		"zero tests": `package calc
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
			if reason := denyReason(t, stdout); !strings.Contains(reason, name) {
				t.Errorf("reason %q should name the cause %q", reason, name)
			}
		})
	}
}

// A test edit is checked in a shadow copy: it must lead to red.
func TestTestEdit(t *testing.T) {
	green := `package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Fatal("want 5")
	}
}
`
	cases := []struct {
		name, old, new, want string // want "" = allow, else deny reason part
	}{
		{"ends green", `t.Fatal("want 5")`, `t.Fatal("want five")`, "passes without new code"},
		{"ends red", "Add(2, 3) != 5", "Add(2, 3) != 6", ""},
		{"ends amber: type error in test", "Add(2, 3) != 5", "Add(2, 3) != \"5\"", "amber (type error)"},
		{"ends amber: syntax error", "Add(2, 3) != 5", "Add(2, 3) != {", "amber (syntax error)"},
		{"ends unscaffolded: missing function", "Add(2, 3) != 5", "Sub(3, 2) != 1", ""},
		{"old string missing", "Add(9, 9)", "Add(1, 1)", "old_string not found"},
		{"old string not unique", "5", "6", "not unique"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": green})

			stdout, code := hookPre(t, dir, testEditPayload(dir, "calc_test.go", c.old, c.new))

			if c.want == "" {
				if code != 0 || stdout != "" {
					t.Fatalf("want allow, got exit %d stdout %q", code, stdout)
				}
			} else if reason := denyReason(t, stdout); !strings.Contains(reason, c.want) {
				t.Errorf("reason %q should contain %q", reason, c.want)
			}
			if b, _ := os.ReadFile(filepath.Join(dir, "calc_test.go")); string(b) != green {
				t.Errorf("the check changed the working tree:\n%s", b)
			}
		})
	}
}

// Fail closed: with a red test in place, broken input or a broken `go` must deny, not allow.
func TestFailsClosed(t *testing.T) {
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
		if reason := denyReason(t, stdout); !strings.Contains(reason, "hook input") {
			t.Errorf("reason %q should say the hook input is invalid", reason)
		}
	})
	t.Run("go test cannot run", func(t *testing.T) {
		dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": redTest})

		stdout, code := hookPre(t, dir, editPayload(dir, "calc.go"), "PATH=")

		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		if reason := denyReason(t, stdout); !strings.Contains(reason, "go: not found") {
			t.Errorf("reason %q should say go was not found", reason)
		}
	})
}

// post and stop have no rules yet: they must allow (empty stdout), even
// on a green tree where pre would deny.
func TestPostAndStopAllow(t *testing.T) {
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

	if reason := denyReason(t, stdout); !strings.Contains(reason, "no failing test") {
		t.Errorf("reason %q should say there is no failing test", reason)
	}
}

// Only production code needs red: docs/config edits and files outside any
// project root pass through on a green tree.
func TestNonCodeEditAllowed(t *testing.T) {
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
		"nested/n.go":   "package nested\n\nfunc N() int { return 1 }\n",
		"nested/n_test.go": `package nested

import "testing"

func TestN(t *testing.T) {
	if N() != 1 {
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
		if code != 0 || stdout != "" {
			t.Fatalf("want allow, got exit %d stdout %q", code, stdout)
		}
	})
	t.Run("cwd red, edited project green: deny", func(t *testing.T) {
		stdout, _ := hookPre(t, red, payload(red, filepath.Join(green, "calc.go")))
		denyReason(t, stdout)
	})
	t.Run("nested green module inside red project: deny", func(t *testing.T) {
		stdout, _ := hookPre(t, red, payload(red, filepath.Join(red, "nested", "n.go")))
		denyReason(t, stdout)
	})
}

// TODD_EXEC is put in front of the test command (e.g. docker compose run).
func TestExecPrefix(t *testing.T) {
	// Fails on an assertion only when the prefix set the env var.
	dir := fixture(t, map[string]string{
		"calc.go": prodAdd,
		"calc_test.go": `package calc

import (
	"os"
	"testing"
)

func TestAdd(t *testing.T) {
	if os.Getenv("VIA_PREFIX") == "1" && Add(2, 3) != 6 {
		t.Fatal("want 6")
	}
}
`,
	})

	t.Run("prefix is used", func(t *testing.T) {
		stdout, code := hookPre(t, dir, editPayload(dir, "calc.go"), "TODD_EXEC=env VIA_PREFIX=1")
		if code != 0 || stdout != "" {
			t.Fatalf("want allow (prefix made the test red), got exit %d stdout %q", code, stdout)
		}
	})
	t.Run("no prefix: host", func(t *testing.T) {
		stdout, _ := hookPre(t, dir, editPayload(dir, "calc.go"))
		if reason := denyReason(t, stdout); !strings.Contains(reason, "no failing test") {
			t.Errorf("reason %q should say there is no failing test", reason)
		}
	})
	for name, prefix := range map[string]string{
		"failing prefix": "false",
		"unknown prefix": "no-such-todd-command",
	} {
		t.Run(name, func(t *testing.T) {
			stdout, _ := hookPre(t, dir, editPayload(dir, "calc.go"), "TODD_EXEC="+prefix)
			reason := denyReason(t, stdout)
			for _, want := range []string{"test command failed", "exit ", "TODD_EXEC"} {
				if !strings.Contains(reason, want) {
					t.Errorf("reason %q should contain %q", reason, want)
				}
			}
		})
	}
	t.Run("stderr tail in reason", func(t *testing.T) {
		stdout, _ := hookPre(t, dir, editPayload(dir, "calc.go"), "TODD_EXEC=no-such-todd-command")
		if reason := denyReason(t, stdout); !strings.Contains(reason, "not found") {
			t.Errorf("reason %q should show the shell's 'not found'", reason)
		}
	})
}

// A test command that hangs outside go test (image pull, stuck docker) is
// killed by todd and denied as amber timeout, before the hook timeout.
func TestHungTestCommandKilled(t *testing.T) {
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
	if reason := denyReason(t, stdout); !strings.Contains(reason, "timeout") {
		t.Errorf("reason %q should say timeout", reason)
	}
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
// marketplace copy). They must stay identical to the plugin's hooks.
func TestProjectHooksMatchPluginHooks(t *testing.T) {
	read := func(path string) any {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var v struct{ Hooks any }
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if v.Hooks == nil {
			t.Fatalf("%s has no hooks", path)
		}
		return v.Hooks
	}
	plugin, project := read("hooks/hooks.json"), read(".claude/settings.json")
	p, _ := json.Marshal(plugin)
	q, _ := json.Marshal(project)
	if string(p) != string(q) {
		t.Errorf("hooks differ:\nplugin:  %s\nproject: %s", p, q)
	}
}

// A test that expects an error or panic and does not get it fails on its own
// check: real red. (An unexpected panic is amber: see TestProdEditDeniedWhileAmber.)
func TestExpectedErrorNotRaisedIsRed(t *testing.T) {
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
			if code != 0 || stdout != "" {
				t.Fatalf("want allow (red), got exit %d stdout %q", code, stdout)
			}
		})
	}
}

// Write and MultiEdit on a test file are checked like Edit.
func TestTestWriteAndMultiEdit(t *testing.T) {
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
		want       string // "" = allow
	}{
		{"write red", "Write", map[string]any{"content": strings.Replace(green, "!= 5", "!= 6", 1)}, ""},
		{"write green", "Write", map[string]any{"content": green + "\n"}, "passes without new code"},
		{"multiedit red", "MultiEdit", map[string]any{"edits": []map[string]any{
			{"old_string": "!= 5", "new_string": "!= 7"},
			{"old_string": "want 5", "new_string": "want 7"},
		}}, ""},
		{"multiedit green", "MultiEdit", map[string]any{"edits": []map[string]any{
			{"old_string": "want 5", "new_string": "want five"},
		}}, "passes without new code"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": green})
			stdout, code := hookPre(t, dir, payload(dir, c.tool, c.input))
			if c.want == "" {
				if code != 0 || stdout != "" {
					t.Fatalf("want allow, got exit %d stdout %q", code, stdout)
				}
			} else if reason := denyReason(t, stdout); !strings.Contains(reason, c.want) {
				t.Errorf("reason %q should contain %q", reason, c.want)
			}
		})
	}
}
