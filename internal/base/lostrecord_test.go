package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A lost record is a first run (ADR 0011): T0 is the tree before that
// check, the first check's T0 went with the first last green (#560).
func TestOfAfterLostRecordIsNewT0(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add})
	Of(repo, toy.Toy{}, root)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
	repo.OnDisk["calc.toy"] = add + sub
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": add + sub}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, r); err != nil {
		t.Fatal(err)
	}
	if err := covcache.Write(root, recordFile, "lost"); err != nil { // no record parses from it
		t.Fatal(err)
	}

	if got := Of(repo, toy.Toy{}, root).ChangedBy(repo, root); len(got) != 0 {
		t.Errorf("changed %v; want none, T0 is the tree of this check", got)
	}
}
