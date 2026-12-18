package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// checkLines counts the metrics file's check lines.
func checkLines(t *testing.T, metrics string) int {
	t.Helper()
	b, _ := os.ReadFile(metrics)
	n := 0
	for line := range strings.Lines(string(b)) {
		var m map[string]any
		decode(t, line, &m)
		if m["msg"] == "check" {
			n++
		}
	}
	return n
}

// A Bash call that changes one code file is judged as a Write of it
// (#1545): a new failing test on a green tree is allowed red and stays,
// with one check line, and the bracket's line names the route.
func TestBashRedTestIsJudgedAsAWrite(t *testing.T) {
	dir, metrics := bashProject(t)
	bashGreen(t, dir, bashFiles)

	red := bashFiles["calc_test.toy"] + "test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n"
	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc_test.toy"), red)
	})

	var got bashPostAnswer
	if out != "" {
		decode(t, out, &got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "calc_test.toy")); got.Decision != "" || string(b) != red {
		t.Errorf("answer %q, calc_test.toy %q; want no block and the change kept", out, b)
	}
	if m := bashMetrics(t, metrics); m["route"] != "write" || m["put_back"] != false || checkLines(t, metrics) != 1 {
		t.Errorf("metrics %v and %d check lines, want route write, put_back false and one check line", m, checkLines(t, metrics))
	}
}

// A one-file Bash call the check denies goes back with the check's own
// cause and reason, naming the file.
func TestBashWriteTheCheckDeniesIsPutBackWithItsCause(t *testing.T) {
	dir, metrics := bashProject(t)
	bashGreen(t, dir, bashFiles)

	out := bashCall(t, dir, "PostToolUse", func() {
		fixture.WriteFile(t, filepath.Join(dir, "calc.toy"), bashFiles["calc.toy"]+"sub() {\n\techo $(($1 - $2))\n}\n")
	})

	var got bashPostAnswer
	decode(t, out, &got)
	code, rest, _ := strings.Cut(got.Reason, ": ")
	why, ok := strings.CutPrefix(rest, "calc.toy put back: ")
	if got.Decision != "block" || code != "untested-change" || !ok || why == "" {
		t.Errorf("answer %q, want a block with the check's cause, naming calc.toy", out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "calc.toy")); string(b) != bashFiles["calc.toy"] {
		t.Errorf("calc.toy = %q, want it put back", b)
	}
	if m := bashMetrics(t, metrics); m["route"] != "write" || m["put_back"] != true {
		t.Errorf("metrics %v, want route write and put_back", m)
	}
}
