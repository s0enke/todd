package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// changesAfterList is a repository in which calc_test.toy changes after the
// first listing of the files.
type changesAfterList struct {
	vcstest.Memory
	lists *int
}

func (v changesAfterList) Files(root string) ([]string, bool) {
	if *v.lists++; *v.lists == 2 {
		fixture.WriteFile(v.T, filepath.Join(root, "calc_test.toy"), sub)
	}
	return v.Memory.Files(root)
}

// The record is of the files that the check read: a file that changes after
// they were compared with the disk does not go into it (Q157).
func TestRecordedIsOfTheFilesThatTheCheckRead(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	read := map[string]string{"calc.toy": add, "calc_test.toy": tested}
	root, repo := vcstest.Committed(t, read)
	c := runner.LoadConfig()
	c.Read = read

	Recorded(runwire.Kept, changesAfterList{repo, new(int)}, toy.Toy{}, c, root, "calc.toy", add+mul, judge.Allowed("red", judge.State{Result: lang.Green}))

	r, _ := Load(root)
	if r.Files["calc_test.toy"] != covermap.FileHash([]byte(tested)) || r.Files["calc.toy"] != covermap.FileHash([]byte(add+mul)) || read["calc.toy"] != add {
		t.Errorf("record %v, read %v; want the record of the read files with the edit, and the read files as they were", r.Files, read)
	}
}
