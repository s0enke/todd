package todd_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang/toy"
)

// On a green tree, a Bash call's code change meets the tree check through
// the todd binary (#1469), on a toy project: a comment-only change is
// code-unchanged and stays, silent; a change that drops the test's
// assertion loses its detected mutants and goes back, test-weakened.
// Not parallel: the last green is saved in the test's cache dir.
func TestBashChangeOnAGreenTreeMeetsTheTreeCheck(t *testing.T) {
	files := map[string]string{"toy.mod": "", "calc.toy": toyAdd, "calc_test.toy": toyAddTest(`[ "$(add 2 3)" = 5 ]`)}
	for _, tc := range []struct {
		name, test, cause string
	}{
		{name: "comment", test: files["calc_test.toy"] + "# a note\n"},
		{name: "dropped assertion", test: toyAddTest(":"), cause: "test-weakened"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := t.TempDir()
			t.Setenv("XDG_CACHE_HOME", cache)
			t.Setenv("HOME", cache)
			dir := toyFixture(t, files)
			rec, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(dir, rec); err != nil {
				t.Fatal(err)
			}
			payload := func(event string) string {
				b, _ := json.Marshal(map[string]any{"cwd": dir, "hook_event_name": event, "tool_name": "Bash", "tool_use_id": "toolu_green", "tool_input": map[string]any{"command": "perl …"}})
				return string(b)
			}

			if out, code := todd(t, dir, payload("PreToolUse"), nil, "hook", "pre"); out != "" || code != 0 {
				t.Fatalf("pre: %q, exit %d; want silence", out, code)
			}
			if err := os.WriteFile(filepath.Join(dir, "calc_test.toy"), []byte(tc.test), 0o644); err != nil {
				t.Fatal(err)
			}
			out, code := todd(t, dir, payload("PostToolUse"), nil, "hook", "post")

			b, _ := os.ReadFile(filepath.Join(dir, "calc_test.toy"))
			if tc.cause == "" {
				if out != "" || code != 0 || string(b) != tc.test {
					t.Errorf("post: %q, exit %d, calc_test.toy %q; want silence and the change kept", out, code, b)
				}
				return
			}
			var answer struct{ Decision, Reason string }
			if err := json.Unmarshal([]byte(out), &answer); err != nil || code != 0 {
				t.Fatalf("post: %q, exit %d (%v); want a block", out, code, err)
			}
			if answer.Decision != "block" || !strings.HasPrefix(answer.Reason, "bash-put-back: ") || !strings.Contains(answer.Reason, tc.cause) {
				t.Errorf("post answer %+v, want a bash-put-back block naming %s", answer, tc.cause)
			}
			if string(b) != files["calc_test.toy"] {
				t.Errorf("calc_test.toy %q, want it put back", b)
			}
			// No ref or worktree of the check is left in the repo pointing
			// at the bracket's objects, which the repo doesn't hold.
			if out, err := exec.Command("git", "-C", dir, "fsck", "--no-dangling").CombinedOutput(); err != nil {
				t.Errorf("git fsck: %v\n%s", err, out)
			}
		})
	}
}

// bashOnGreenToy makes a toy project of files, green as the last green,
// and runs a Bash call that writes test to calc_test.toy through the todd
// binary's pre and post hooks: the project's dir and the post answer.
func bashOnGreenToy(t *testing.T, files map[string]string, test string) (string, string, int) {
	t.Helper()
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	dir := toyFixture(t, files)
	rec, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(dir, rec); err != nil {
		t.Fatal(err)
	}
	payload := func(event string) string {
		b, _ := json.Marshal(map[string]any{"cwd": dir, "hook_event_name": event, "tool_name": "Bash", "tool_use_id": "toolu_green", "tool_input": map[string]any{"command": "perl …"}})
		return string(b)
	}

	if out, code := todd(t, dir, payload("PreToolUse"), nil, "hook", "pre"); out != "" || code != 0 {
		t.Fatalf("pre: %q, exit %d; want silence", out, code)
	}
	if err := os.WriteFile(filepath.Join(dir, "calc_test.toy"), []byte(test), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := todd(t, dir, payload("PostToolUse"), nil, "hook", "post")
	return dir, out, code
}
