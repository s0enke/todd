package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
)

// A SIGTERM to the hook stops its check (#934): the tool run it hangs in
// is cancelled, and the hook denies, failing closed, within seconds.
func TestHookPreStopsOnSIGTERM(t *testing.T) {
	t.Setenv("TODD_METRICS", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	slow := filepath.Join(t.TempDir(), "slow.sh")
	if err := os.WriteFile(slow, []byte("kill -TERM "+strconv.Itoa(os.Getpid())+"\nexec sleep 60\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODD_EXEC", "sh "+slow)
	dir := fixture.Committed(t, map[string]string{
		"toy.mod":       "",
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	edit := hookPayload(t, "Edit", toolInput{FilePath: filepath.Join(dir, "calc.toy"), OldString: "$1 + $2", NewString: "$1 - $2"})
	start := time.Now()

	out, _, _ := mainRun(t, t.TempDir(), edit, nil, "hook", "pre")

	var got hookDecision
	if out != "" {
		decode(t, out, &got)
	}
	if took := time.Since(start); took > 15*time.Second || got.HookSpecificOutput.PermissionDecision != "deny" {
		t.Errorf("after %v, stdout %q; want a deny within 15 s", took, out)
	}
}
