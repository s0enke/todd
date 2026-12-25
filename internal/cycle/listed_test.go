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

	if names, ok := Rev(git.HeadID).Listed(git, dir); !ok || !slices.Equal(names, []string{"calc.toy"}) {
		t.Errorf("got %v, %v; want [calc.toy], true", names, ok)
	}
	if _, ok := Rev("nope").Listed(git, dir); ok {
		t.Error("a diff that fails: want not ok")
	}
}
