package base

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// A record written in a repo with an upstream carries the merge base of
// HEAD with it (#1254).
func TestRecordCarriesUpstreamBase(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	origin := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.Command("git", "clone", "-q", origin, clone).CombinedOutput(); err != nil {
		t.Fatalf("git clone: %v\n%s", err, out)
	}
	head, err := exec.Command("git", "-C", clone, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	was, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": add, "calc_test.toy": tested}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(clone, was); err != nil {
		t.Fatal(err)
	}

	TestEdited(toddignore.VCS, toy.Toy{}, clone, "calc_test.toy", tested+"test_more() {\n\t:\n}\n", judge.Allowed("refactor", judge.State{Result: lang.Green}))

	if r, _ := Load(clone); r.Base != strings.TrimSpace(string(head)) {
		t.Errorf("record base %q, want HEAD %q", r.Base, strings.TrimSpace(string(head)))
	}
}
