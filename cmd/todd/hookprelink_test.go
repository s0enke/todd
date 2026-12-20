package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// An edit by a path through a directory link that is there at the last
// green is judged as an edit of the file the link leads to (roborev 2140
// #3): a production edit that breaks its test is denied, and no todd-error.
func TestHookPreJudgesAnEditThroughADirectoryLink(t *testing.T) {
	t.Setenv("TODD_METRICS", "")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := fixture.Committed(t, map[string]string{
		"toy.mod":           "",
		"lib/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"lib/calc_test.toy": ". ./lib/calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	if err := os.Symlink("lib", filepath.Join(dir, "d")); err != nil {
		t.Fatal(err)
	}
	edit := hookPayload(t, "Edit", toolInput{FilePath: filepath.Join(dir, "d", "calc.toy"), OldString: "$1 + $2", NewString: "$1 - $2"})

	out, _, code := mainRun(t, t.TempDir(), edit, nil, "hook", "pre")

	var got hookDecision
	if out != "" {
		decode(t, out, &got)
	}
	if d := got.HookSpecificOutput; code != -1 || d.PermissionDecision != "deny" || !strings.HasPrefix(d.PermissionDecisionReason, "refactor-breaks-tests: ") {
		t.Errorf("exit %d, stdout %q; want deny refactor-breaks-tests", code, out)
	}
}
