package todd_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The Bash bracket through the todd binary (#1468): pre snapshots the
// tree, a perl edit changes a test file, post with the same tool_use_id
// puts it back on a tree that isn't green (here: no last green yet) and
// blocks, naming it.
func TestBashChangeOnATreeThatIsntGreenIsPutBack(t *testing.T) {
	t.Parallel()
	const test = "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal(\"Add\")\n\t}\n}\n"
	dir := fixture(t, map[string]string{"calc.go": prodAdd, "calc_test.go": test})
	cache := t.TempDir()
	env := []string{"XDG_CACHE_HOME=" + cache, "HOME=" + cache}
	payload := func(event string) string {
		b, _ := json.Marshal(map[string]any{
			"session_id":      "s",
			"cwd":             dir,
			"hook_event_name": event,
			"tool_name":       "Bash",
			"tool_use_id":     "toolu_e2e",
			"tool_input":      map[string]any{"command": "perl -0pi -e 's/!= 3/!= 4/' calc_test.go"},
		})
		return string(b)
	}

	if out, code := todd(t, dir, payload("PreToolUse"), env, "hook", "pre"); out != "" || code != 0 {
		t.Fatalf("pre: %q, exit %d; want silence", out, code)
	}
	perl := exec.Command("perl", "-0pi", "-e", "s/!= 3/!= 4/", "calc_test.go")
	perl.Dir = dir
	if b, err := perl.CombinedOutput(); err != nil {
		t.Fatalf("perl: %v\n%s", err, b)
	}
	// A second code file keeps the call on the tree route (#1545).
	if err := os.WriteFile(filepath.Join(dir, "calc.go"), []byte(prodAdd+"\n// by bash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := todd(t, dir, payload("PostToolUse"), env, "hook", "post")

	if b, _ := os.ReadFile(filepath.Join(dir, "calc_test.go")); string(b) != test {
		t.Errorf("calc_test.go after post:\n%s\nwant it put back", b)
	}
	var answer struct{ Decision, Reason string }
	if err := json.Unmarshal([]byte(out), &answer); err != nil || code != 0 {
		t.Fatalf("post: %q, exit %d (%v); want a block", out, code, err)
	}
	if answer.Decision != "block" || !strings.Contains(answer.Reason, "calc_test.go") {
		t.Errorf("post answer %+v, want a block naming calc_test.go", answer)
	}
}
