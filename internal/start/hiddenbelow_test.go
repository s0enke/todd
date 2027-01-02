package start

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// In a project below the top of the repository, a path in .toddignore is from
// the top, as in the listing. A test that todd saw and that such a path hides
// now causes a start (#1700).
func TestBeforeWhenAPathFromTheTopHidesASeenTest(t *testing.T) {
	c := ownCache(t)
	onDisk := files{"sub/.toddignore": "sub/calc_test.toy\n"}
	for f, content := range calc(add) {
		onDisk["sub/"+f] = content
	}
	top, repo := vcstest.Committed(t, onDisk)
	root := filepath.Join(top, "sub")
	save(t, root, "last-green.json", base.Record{Files: calc(sub).hashes()})
	save(t, root, "seen-tree.json", calc(add).code().hashes())

	_, started, problem := Before(runwire.Broker, runwire.Kept, repo, canned{cov: passes, log: filepath.Join(t.TempDir(), "log")}, c, root)

	if want := (files{"calc.toy": add}).hashes(); !started || problem != "" || !maps.Equal(keptOf(root).seen, want) {
		t.Errorf("started %v, problem %q, seen tree %v; want a start and %v", started, problem, keptOf(root).seen, want)
	}
}
