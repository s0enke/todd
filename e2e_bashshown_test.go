package todd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The message of the post hook through the todd binary (#1887): a Bash call
// that writes one code file on a green tree is judged as a write, and the
// answer shows the line of its check to the user.
// Not parallel: the last green is saved in the test's cache dir.
func TestBashWriteShowsTheLineOfItsCheck(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	files := map[string]string{"toy.mod": "", "calc.toy": toyAdd, "calc_test.toy": toyAddTest(`[ "$(add 2 3)" = 5 ]`)}
	dir := toyFixture(t, files)
	rec, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(dir, rec); err != nil {
		t.Fatal(err)
	}
	payload := func(event string) string {
		b, _ := json.Marshal(map[string]any{"cwd": dir, "hook_event_name": event, "tool_name": "Bash", "tool_use_id": "toolu_shown", "tool_input": map[string]any{"command": "perl …"}})
		return string(b)
	}

	if out, code := todd(t, dir, payload("PreToolUse"), nil, "hook", "pre"); out != "" || code != 0 {
		t.Fatalf("pre: %q, exit %d; want silence", out, code)
	}
	added := files["calc_test.toy"] + "test_sub() {\n\t[ \"$(add 5 -3)\" = 2 ]\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "calc_test.toy"), []byte(added), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := todd(t, dir, payload("PostToolUse"), nil, "hook", "post")

	var answer struct{ Decision, SystemMessage string }
	if err := json.Unmarshal([]byte(out), &answer); err != nil || code != 0 {
		t.Fatalf("post: %q, exit %d (%v); want a JSON answer", out, code, err)
	}
	type shown struct{ Msg, File, Verdict string }
	var check shown
	for line := range strings.Lines(answer.SystemMessage) {
		var l shown
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatalf("shown line %q: %v", line, err)
		}
		if l.Msg == "check" {
			check = l
		}
	}
	if want := (shown{"check", "calc_test.toy", "allow"}); answer.Decision != "" || check != want {
		t.Errorf("post answer %+v, want no block and the line %+v", answer, want)
	}
}
