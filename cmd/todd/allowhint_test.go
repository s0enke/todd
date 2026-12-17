package main

import (
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/judge"
)

// An allow's hint carries the wide rerun's line at the first wide check of
// a red phase, not at the next one, and again after a new last green
// (#1447): the project's own last-green record ends the phase.
func TestAllowHint(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	v := judge.Verdict{Verdict: "allow", Cause: "test-fails", After: "red"}
	log := []byte(mapLine)
	head := "todd allow: test-fails · after: red"
	hinted := head + "\ntodd: this check reran 3239 tests: declarations changed since the last green (by_dir: 3227 tests), and every check reruns them until the tree is green again. Reach green next to stop it."

	first, next := allowHint(v, log, root), allowHint(v, log, root)
	if err := base.Save(root, base.Record{}); err != nil {
		t.Fatal(err)
	}
	after := allowHint(v, log, root)

	if first != hinted || next != head || after != hinted {
		t.Errorf("first %q\nnext %q\nafter a green %q\nwant %q, %q, %q", first, next, after, hinted, head, hinted)
	}
}
