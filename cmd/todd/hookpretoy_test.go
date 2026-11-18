package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// todd hook pre judges an edit in a toy project (#770), as in a Go one: a
// production edit on a green tree that breaks its test is denied.
func TestHookPreToy(t *testing.T) {
	t.Setenv("TODD_METRICS", "")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := fixture.Committed(t, map[string]string{
		"toy.mod":       "",
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	edit := hookPayload(t, "Edit", toolInput{FilePath: filepath.Join(dir, "calc.toy"), OldString: "$1 + $2", NewString: "$1 - $2"})

	out, _, code := mainRun(t, t.TempDir(), edit, nil, "hook", "pre")

	var got hookDecision
	if out != "" {
		decode(t, out, &got)
	}
	if d := got.HookSpecificOutput; code != -1 || d.PermissionDecision != "deny" || !strings.HasPrefix(d.PermissionDecisionReason, "refactor-breaks-tests: ") {
		t.Errorf("exit %d, stdout %q; want deny refactor-breaks-tests", code, out)
	}
}
