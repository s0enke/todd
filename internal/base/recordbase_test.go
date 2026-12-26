package base

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A record written in a repo with an upstream carries the merge base of
// HEAD with it (#1254).
func TestRecordCarriesUpstreamBase(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	clone, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	repo.UpstreamID = repo.HeadID // as after a clone: HEAD is upstream's
	was, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": add, "calc_test.toy": tested}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(clone, was); err != nil {
		t.Fatal(err)
	}

	TestEdited(repo, toy.Toy{}, clone, "calc_test.toy", tested+"test_more() {\n\t:\n}\n", judge.Allowed("refactor", judge.State{Result: lang.Green}))

	if r, _ := Load(clone); r.Base != repo.HeadID {
		t.Errorf("record base %q, want HEAD %q", r.Base, repo.HeadID)
	}
}
