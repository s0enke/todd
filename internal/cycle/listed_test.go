package cycle

import (
	"slices"
	"testing"
)

// Listed is ChangedBy that says whether git could list them (#562, roborev
// 466): a diff that fails, here against a commit the repo lacks, is no
// empty change.
func TestRevListed(t *testing.T) {
	dir, git := inMemory(t, map[string]string{"calc.toy": "a\n"}, map[string]string{"calc.toy": "b\n"})

	if names, err := Rev(git.HeadID).Listed(git, dir); err != nil || !slices.Equal(names, []string{"calc.toy"}) {
		t.Errorf("got %v, %v; want [calc.toy]", names, err)
	}
	if _, err := Rev("nope").Listed(git, dir); err == nil {
		t.Error("a diff that fails: want an error")
	}
}
