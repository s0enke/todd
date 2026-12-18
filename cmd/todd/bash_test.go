package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

var bashFiles = map[string]string{
	"toy.mod":       "",
	"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
	"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
}

// bashProject is a committed toy project, with todd's cache and metrics in
// temp dirs; metrics is the metrics file.
func bashProject(t *testing.T) (dir, metrics string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	metrics = filepath.Join(t.TempDir(), "metrics")
	t.Setenv("TODD_METRICS", metrics)
	return fixture.Committed(t, bashFiles), metrics
}

// bashGreen saves files as the project's last green.
func bashGreen(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	rec, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(dir, rec); err != nil {
		t.Fatal(err)
	}
}

// bashHook is a Claude hook payload for Bash call id in cwd.
func bashHook(t *testing.T, event, tool, id, cwd string) *os.File {
	t.Helper()
	b, err := json.Marshal(map[string]any{"hook_event_name": event, "tool_name": tool, "tool_use_id": id, "cwd": cwd, "tool_input": map[string]string{"command": "perl -0pi …"}})
	if err != nil {
		t.Fatal(err)
	}
	return tempFile(t, string(b))
}

// bashPostAnswer is what todd answers a PostToolUse or PostToolUseFailure hook.
type bashPostAnswer struct {
	Decision, Reason   string
	HookSpecificOutput struct {
		HookEventName, AdditionalContext string
	}
}

// bashCall runs a bracketed Bash call in dir: pre, change, then post as
// event. It returns post's answer, "" when silent.
func bashCall(t *testing.T, dir, event string, change func()) string {
	t.Helper()
	if out, _, code := mainRun(t, dir, bashHook(t, "PreToolUse", "Bash", "toolu_1", dir), nil, "hook", "pre"); out != "" || code != -1 {
		t.Fatalf("pre: exit %d, stdout %q; want silence", code, out)
	}
	change()
	out, _, code := mainRun(t, dir, bashHook(t, event, "Bash", "toolu_1", dir), nil, "hook", "post")
	if code != -1 {
		t.Fatalf("post: exit %d, stdout %q", code, out)
	}
	return out
}

// bashMetrics is the bracket's metrics line, nil when there is none.
func bashMetrics(t *testing.T, metrics string) map[string]any {
	t.Helper()
	b, _ := os.ReadFile(metrics)
	for line := range strings.Lines(string(b)) {
		var m map[string]any
		decode(t, line, &m)
		if m["msg"] == "bash bracket" {
			return m
		}
	}
	return nil
}

// On a tree that isn't green, a Bash call's code changes go back: the
// answer blocks, naming them, and the metrics line says so.
func TestBashChangeOnATreeThatIsntGreenIsPutBack(t *testing.T) {
	dir, metrics := bashProject(t)
	bashGreen(t, dir, map[string]string{"calc.toy": "add() {\n\techo 5\n}\n", "calc_test.toy": bashFiles["calc_test.toy"]})

	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), "broken\n")
		fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), "broken\n")
	})

	var got bashPostAnswer
	decode(t, out, &got)
	if got.Decision != "block" || !strings.Contains(got.Reason, "calc_test.toy") {
		t.Errorf("answer %q, want a block naming calc_test.toy", out)
	}
	for _, name := range []string{"calc.toy", "calc_test.toy"} {
		if b, _ := os.ReadFile(filepath.Join(dir, name)); string(b) != bashFiles[name] {
			t.Errorf("%s = %q, want it put back", name, b)
		}
	}
	m := bashMetrics(t, metrics)
	want := map[string]any{"production": 1.0, "test": 1.0, "green_before": false, "put_back": true}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("metrics %s = %v, want %v (line %v)", k, m[k], v, m)
		}
	}
}

// A Bash call that failed has nothing left to block: the put-back's reason
// comes as context.
func TestBashFailedCallGetsTheReasonAsContext(t *testing.T) {
	dir, _ := bashProject(t)

	out := bashCall(t, dir, "PostToolUseFailure", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), "broken\n")
		fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), "broken\n")
	})

	var got bashPostAnswer
	decode(t, out, &got)
	if h := got.HookSpecificOutput; got.Decision != "" || h.HookEventName != "PostToolUseFailure" || !strings.Contains(h.AdditionalContext, "calc_test.toy") {
		t.Errorf("answer %q, want context naming calc_test.toy and no decision", out)
	}
}

// On a green tree a Bash code change stays, unblocked, and the metrics line
// says the tree was green.
func TestBashChangeOnAGreenTreeIsKept(t *testing.T) {
	dir, metrics := bashProject(t)
	bashGreen(t, dir, bashFiles)

	changed := bashFiles["calc_test.toy"] + "# a note\n"
	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), changed)
		fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), bashFiles["calc.toy"]+"# a note\n")
	})

	var got bashPostAnswer
	if out != "" {
		decode(t, out, &got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "calc_test.toy")); got.Decision != "" || string(b) != changed {
		t.Errorf("answer %q, calc_test.toy %q; want no block and the change kept", out, b)
	}
	m := bashMetrics(t, metrics)
	want := map[string]any{"production": 1.0, "test": 1.0, "green_before": true, "put_back": false}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("metrics %s = %v, want %v (line %v)", k, m[k], v, m)
		}
	}
}

// A Bash call that moved a ref (here a commit) stays, also on a tree that
// isn't green: a put-back of files would undo half of git's change. Its
// tree before goes unjudged.
func TestBashCallThatCommitsIsKept(t *testing.T) {
	dir, metrics := bashProject(t)

	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), "committed\n")
		cmd := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "by bash")
		cmd.Dir = dir
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git commit: %v\n%s", err, b)
		}
	})

	if b, _ := os.ReadFile(filepath.Join(dir, "calc_test.toy")); out != "" || string(b) != "committed\n" {
		t.Errorf("answer %q, calc_test.toy %q; want silence and the commit kept", out, b)
	}
	m := bashMetrics(t, metrics)
	want := map[string]any{"refs_moved": true, "green_before": false, "put_back": false}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("metrics %s = %v, want %v (line %v)", k, m[k], v, m)
		}
	}
}

// A Bash call that changes no code is silent, with no metrics line.
func TestBashDocsChangeIsSilent(t *testing.T) {
	dir, metrics := bashProject(t)

	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "README.md"), "docs\n")
	})

	if m := bashMetrics(t, metrics); out != "" || m != nil {
		t.Errorf("answer %q, metrics %v; want silence", out, m)
	}
}

// A put-back that fails is a todd-error; one that worked keeps its reason.
func TestBashPutBackFailureIsAToddError(t *testing.T) {
	if got := putBackReason("a_test.go put back: why", errors.New("git restore failed")); !strings.HasPrefix(got, "todd-error: ") || !strings.Contains(got, "git restore failed") {
		t.Errorf("reason %q, want a todd-error with git's error", got)
	}
	if got := putBackReason("a_test.go put back: why", nil); got != "a_test.go put back: why" {
		t.Errorf("reason %q, want the put-back's", got)
	}
}

// A post with no snapshot before the call is a todd-error: todd can't say
// what the call changed.
func TestBashPostWithoutASnapshotIsAToddError(t *testing.T) {
	dir, _ := bashProject(t)

	out, _, _ := mainRun(t, dir, bashHook(t, "PostToolUse", "Bash", "toolu_never", dir), nil, "hook", "post")

	var got bashPostAnswer
	decode(t, out, &got)
	if got.Decision != "block" || !strings.HasPrefix(got.Reason, "todd-error: ") {
		t.Errorf("answer %q, want a todd-error block", out)
	}
}

// The post hook of an edit tool is no Bash call: silent.
func TestPostOfAnEditIsSilent(t *testing.T) {
	dir, _ := bashProject(t)

	out, _, code := mainRun(t, dir, bashHook(t, "PostToolUse", "Edit", "toolu_never", dir), nil, "hook", "post")

	if out != "" || code != -1 {
		t.Errorf("exit %d, answer %q; want silence", code, out)
	}
}

// Outside a Go or toy project the bracket stays out: pre and post silent.
func TestBashOutsideAProjectIsSilent(t *testing.T) {
	dir, _ := bashProject(t)
	if err := os.Remove(filepath.Join(dir, "toy.mod")); err != nil {
		t.Fatal(err)
	}

	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), "broken\n")
	})

	if out != "" {
		t.Errorf("answer %q, want silence", out)
	}
}

// A snapshot that fails denies the Bash call: todd could not bracket it.
func TestBashPreSnapshotFailureDenies(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir() // no git repo
	fixture.WriteFile(t, filepath.Join(dir, "toy.mod"), "")

	out, _, _ := mainRun(t, dir, bashHook(t, "PreToolUse", "Bash", "toolu_1", dir), nil, "hook", "pre")

	var got hookDecision
	decode(t, out, &got)
	if d := got.HookSpecificOutput; d.PermissionDecision != "deny" || !strings.HasPrefix(d.PermissionDecisionReason, "todd-error: ") {
		t.Errorf("answer %q, want a todd-error deny", out)
	}
}
