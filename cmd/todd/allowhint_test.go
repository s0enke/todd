package main

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
)

// An allow's hint carries the wide rerun's line at each wide check of a red
// phase, not only at the first (#1771).
func TestAllowHint(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	v := judge.Verdict{Verdict: "allow", Cause: "test-fails", After: "red"}
	log := []byte(mapLine)
	want := "todd allow: test-fails · after: red\ntodd: this check reran 3239 tests: declarations changed (by_dir: 3227 tests)."

	first, next := allowHint(v, log, root), allowHint(v, log, root)

	if first != want || next != want {
		t.Errorf("first %q\nnext %q\nwant %q at both", first, next, want)
	}
}
