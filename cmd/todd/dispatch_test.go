package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/php"
)

// exited is what the swapped exit panics with: the code main ends with.
type exited int

// mainRun runs main as todd with args, in dir, with stdin on os.Stdin and
// os.Stdout set to stdout (a temp file if nil). code is exit's code, or -1
// when main returned. exit and the process state come back in Cleanup.
func mainRun(t *testing.T, dir string, stdin, stdout *os.File, args ...string) (out, errOut string, code int) {
	t.Helper()
	t.Chdir(dir)
	if stdout == nil {
		stdout = tempFile(t, "")
	}
	stderr := tempFile(t, "")
	was, wasIn, wasOut, wasErr, wasExit := os.Args, os.Stdin, os.Stdout, os.Stderr, exit
	t.Cleanup(func() { os.Args, os.Stdin, os.Stdout, os.Stderr, exit = was, wasIn, wasOut, wasErr, wasExit })
	os.Args, os.Stdin, os.Stdout, os.Stderr = append([]string{"todd"}, args...), stdin, stdout, stderr
	exit = func(c int) { panic(exited(c)) }
	code = -1
	func() {
		defer func() {
			if r := recover(); r != nil {
				c, ok := r.(exited)
				if !ok {
					panic(r)
				}
				code = int(c)
			}
		}()
		main()
	}()
	os.Stdout, os.Stderr = wasOut, wasErr
	o, _ := os.ReadFile(stdout.Name())
	e, _ := os.ReadFile(stderr.Name())
	return string(o), string(e), code
}

// tempFile is a file with content, open for reading and writing.
func tempFile(t *testing.T, content string) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "f")
	if err == nil {
		_, err = f.WriteString(content)
	}
	if err == nil {
		_, err = f.Seek(0, 0)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

const (
	dispatchMod  = "module example.com/calc\n\ngo 1.24\n"
	dispatchCalc = "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
)

func dispatchTest(want string) string {
	return "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
}

// dispatchProject is a committed calc project whose test wants Add(2, 3)
// to be want.
func dispatchProject(t *testing.T, want string) string {
	t.Helper()
	t.Setenv("TODD_METRICS", "")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	return fixture.Committed(t, map[string]string{"go.mod": dispatchMod, "calc.go": dispatchCalc, "calc_test.go": dispatchTest(want)})
}

// decode reads one JSON object from s into v.
func decode(t *testing.T, s string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(s), v); err != nil {
		t.Fatalf("stdout %q is no JSON object: %v", s, err)
	}
}

// todd result <dir> prints the result of the project at dir, wherever it
// runs: here from a dir that is no project.
func TestMainResult(t *testing.T) {
	dir := dispatchProject(t, "5")

	out, errOut, code := mainRun(t, t.TempDir(), tempFile(t, ""), nil, "result", dir)

	var got map[string]string
	decode(t, out, &got)
	if code != -1 || got["result"] != "green" || errOut != "" {
		t.Errorf("exit %d, stdout %q, stderr %q; want green, no exit", code, out, errOut)
	}
}

// todd check <dir> <file> judges stdin as file's new content in the
// project at dir, wherever it runs. Unchanged content is allowed before any
// tool runs; stdin that cannot be read is todd's error.
func TestMainCheck(t *testing.T) {
	dir := dispatchProject(t, "5")
	unreadable, err := os.Open(t.TempDir()) // a dir: reading it fails
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = unreadable.Close() })
	for _, c := range []struct {
		name         string
		stdin        *os.File
		verdict, why string
	}{
		{"unchanged", tempFile(t, dispatchCalc), "allow", "code-unchanged"},
		{"stdin unreadable", unreadable, "deny", "todd-error"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, _, code := mainRun(t, t.TempDir(), c.stdin, nil, "check", dir, "calc.go")

			var got struct{ Verdict, Cause string }
			decode(t, out, &got)
			if code != -1 || got.Verdict != c.verdict || got.Cause != c.why {
				t.Errorf("exit %d, stdout %q; want %s %s, no exit", code, out, c.verdict, c.why)
			}
		})
	}
}

// todd check-tree <base> [<tree-ish>] judges the tree in the cwd (or that
// tree-ish) against base: exit 0 on an allow, 1 on a deny, 2 on todd's
// error.
func TestMainCheckTree(t *testing.T) {
	for _, c := range []struct {
		name, want, prefix string
		staged, edited     bool
		args               []string
		verdict, cause     string
		code               int
	}{
		{"green", "5", "", false, false, []string{"HEAD"}, "allow", "green", -1},
		{"red", "5", "", false, true, []string{"HEAD"}, "deny", "red", 1},
		{"tests cannot run", "5", "false", false, false, []string{"HEAD"}, "deny", "todd-error", 2},
		{"a staged red tree", "5", "", true, false, []string{"HEAD"}, "deny", "red", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := dispatchProject(t, c.want)
			t.Setenv("TODD_EXEC", c.prefix)
			args := append([]string{"check-tree"}, c.args...)
			if c.edited { // red in the working tree: a committed failure is pre-existing (#561)
				fixture.WriteFile(t, filepath.Join(dir, "calc_test.go"), dispatchTest("6"))
			}
			if c.staged {
				fixture.WriteFile(t, filepath.Join(dir, "calc_test.go"), dispatchTest("6"))
				if out, err := exec.Command("git", "-C", dir, "add", "calc_test.go").CombinedOutput(); err != nil {
					t.Fatalf("git add: %v %s", err, out)
				}
				fixture.WriteFile(t, filepath.Join(dir, "calc_test.go"), dispatchTest("5")) // unstaged: green
				tree, err := exec.Command("git", "-C", dir, "write-tree").Output()
				if err != nil {
					t.Fatal(err)
				}
				args = append(args, strings.TrimSpace(string(tree)))
			}

			out, _, code := mainRun(t, dir, tempFile(t, ""), nil, args...)

			var got struct{ Verdict, Cause string }
			decode(t, out, &got)
			if code != c.code || got.Verdict != c.verdict || got.Cause != c.cause {
				t.Errorf("exit %d, stdout %q; want %s %s, exit %d", code, out, c.verdict, c.cause, c.code)
			}
		})
	}
}

// Any other arguments print the usage and exit 2; hook post and stop allow
// with no output.
func TestMainUsage(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"result"},
		{"result", "a", "b"},
		{"check", "a"},
		{"check", "a", "b", "c"},
		{"check-tree"},
		{"check-tree", "a", "b", "c"},
		{"hook"},
		{"hook", "pre", "x"},
	} {
		out, errOut, code := mainRun(t, t.TempDir(), tempFile(t, ""), nil, args...)

		if code != 2 || out != "" || !strings.HasPrefix(errOut, "usage: todd hook") {
			t.Errorf("todd %q: exit %d, stdout %q, stderr %q; want the usage, exit 2", args, code, out, errOut)
		}
	}
	for _, args := range [][]string{{"hook", "post"}, {"hook", "stop"}} {
		out, errOut, code := mainRun(t, t.TempDir(), tempFile(t, "not json"), nil, args...)

		if code != -1 || out != "" || errOut != "" {
			t.Errorf("todd %q: exit %d, stdout %q, stderr %q; want nothing", args, code, out, errOut)
		}
	}
}

// hookDecision is the part of a PreToolUse answer the tests read.
type hookDecision struct {
	HookSpecificOutput struct {
		PermissionDecision       string
		PermissionDecisionReason string
		AdditionalContext        string
	}
}

// hookPayload is a Claude PreToolUse payload for tool on file.
func hookPayload(t *testing.T, tool string, in toolInput) *os.File {
	t.Helper()
	b, err := json.Marshal(map[string]any{"tool_name": tool, "tool_input": in})
	if err != nil {
		t.Fatal(err)
	}
	return tempFile(t, string(b))
}

// todd hook pre denies an edit todd cannot judge, with a cause; an
// allowed one gets todd's hint; what is no edit of Go code gets no answer.
func TestHookPre(t *testing.T) {
	dir := dispatchProject(t, "5")
	fixture.WriteFile(t, filepath.Join(dir, "README.md"), "calc\n")
	if err := os.Mkdir(filepath.Join(dir, "dir.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	noProject := t.TempDir()
	fixture.WriteFile(t, filepath.Join(noProject, "x.go"), "package x\n")
	calc := filepath.Join(dir, "calc.go")
	for _, c := range []struct {
		name     string
		stdin    *os.File
		deadline string // TODD_DEADLINE
		reason   string // the deny's reason starts so; "" for no deny
		hint     bool   // an allow's answer
	}{
		{"malformed input", tempFile(t, "not json"), "", "todd-error: todd could not parse the hook input", false},
		{"no file edit", hookPayload(t, "Bash", toolInput{FilePath: calc}), "", "", false},
		{"no project", hookPayload(t, "Edit", toolInput{FilePath: filepath.Join(noProject, "x.go"), OldString: "x", NewString: "y"}), "", "", false},
		{"no code", hookPayload(t, "Edit", toolInput{FilePath: filepath.Join(dir, "README.md"), OldString: "calc", NewString: "sum"}), "", "", false},
		{"a missing file", hookPayload(t, "Edit", toolInput{FilePath: filepath.Join(dir, "gone.go"), OldString: "a", NewString: "b"}), "", "todd-error: todd could not read the edited file", false},
		{"a dir written", hookPayload(t, "Write", toolInput{FilePath: filepath.Join(dir, "dir.go"), Content: "package calc\n"}), "", "todd-error: todd could not read the edited file", false},
		{"old string missing", hookPayload(t, "Edit", toolInput{FilePath: calc, OldString: "a * b", NewString: "b * a"}), "", "edit-not-applicable: todd could not apply the edit", false},
		{"the check denies", hookPayload(t, "Edit", toolInput{FilePath: calc, OldString: "a + b", NewString: "b + a"}), "soon", "todd-error: ", false},
		{"the check allows", hookPayload(t, "Edit", toolInput{FilePath: calc, OldString: "\n}\n", NewString: "\n}\n\n"}), "", "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("TODD_DEADLINE", c.deadline)

			out, _, code := mainRun(t, t.TempDir(), c.stdin, nil, "hook", "pre")

			var got hookDecision
			if out != "" {
				decode(t, out, &got)
			}
			d := got.HookSpecificOutput
			denied := d.PermissionDecision == "deny" && strings.HasPrefix(d.PermissionDecisionReason, c.reason)
			if code != -1 || (c.reason != "") != denied || c.reason == "" && !c.hint && out != "" || c.hint && (d.AdditionalContext == "" || d.PermissionDecision != "") {
				t.Errorf("exit %d, stdout %q; want deny %q, hint %v", code, out, c.reason, c.hint)
			}
		})
	}
}

// A deny that cannot reach stdout goes to stderr and exits 2, so the edit
// is still blocked.
func TestDenyWithoutStdout(t *testing.T) {
	readOnly, err := os.Open(tempFile(t, "").Name())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = readOnly.Close() })

	_, errOut, code := mainRun(t, t.TempDir(), tempFile(t, "not json"), readOnly, "hook", "pre")

	if code != 2 || !strings.HasPrefix(errOut, "todd-error: todd could not parse the hook input") {
		t.Errorf("exit %d, stderr %q; want the reason, exit 2", code, errOut)
	}
}

// languageAt finds the nearest project root at or above dir: a nested
// module wins; none is no language. A PHP project's suites come from
// TODD_PHP_SUITES.
func TestLanguageAt(t *testing.T) {
	t.Setenv("TODD_PHP_SUITES", "unit")
	dir := t.TempDir()
	fixture.WriteFile(t, filepath.Join(dir, "go.mod"), dispatchMod)
	fixture.WriteFile(t, filepath.Join(dir, "sub", "go.mod"), "module example.com/sub\n")
	fixture.WriteFile(t, filepath.Join(dir, "sub", "pkg", "x.go"), "package pkg\n")
	fixture.WriteFile(t, filepath.Join(dir, "web", "composer.json"), "{}\n")
	for _, c := range []struct{ from, root string }{
		{dir, dir},
		{filepath.Join(dir, "sub", "pkg"), filepath.Join(dir, "sub")},
		{filepath.Join(dir, "web"), filepath.Join(dir, "web")},
	} {
		if l, root := languageAt(c.from); l == nil || root != c.root {
			t.Errorf("languageAt(%s) = %v, %s; want %s", c.from, l, root, c.root)
		}
	}
	if l, _ := languageAt(filepath.Join(dir, "web")); l.(php.PHP).Suites != "unit" {
		t.Errorf("PHP suites %q, want unit", l.(php.PHP).Suites)
	}
	if l, root := languageAt(t.TempDir()); l != nil || root != "" {
		t.Errorf("languageAt(no project) = %v, %q; want none", l, root)
	}
}

// applyTool: a Write is its content, a MultiEdit applies its edits in
// order and fails on the first that does not apply, other tools fail.
func TestApplyTool(t *testing.T) {
	var multi, failing toolInput
	_ = json.Unmarshal([]byte(`{"file_path":"calc.go","edits":[{"old_string":"a","new_string":"b"},{"old_string":"b","new_string":"c"}]}`), &multi)
	_ = json.Unmarshal([]byte(`{"file_path":"calc.go","edits":[{"old_string":"a","new_string":"b"},{"old_string":"x","new_string":"y"}]}`), &failing)
	for _, c := range []struct {
		name, tool string
		in         toolInput
		want       string
		fails      bool
	}{
		{"write", "Write", toolInput{Content: "new"}, "new", false},
		{"multi edit", "MultiEdit", multi, "c", false},
		{"multi edit failing", "MultiEdit", failing, "", true},
		{"notebook", "NotebookEdit", toolInput{}, "", true},
	} {
		got, err := applyTool(c.tool, "a", c.in)

		if got != c.want || (err != nil) != c.fails {
			t.Errorf("%s: got %q, error %v; want %q, failing %v", c.name, got, err, c.want, c.fails)
		}
	}
}
