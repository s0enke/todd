package base

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A file .toddignore lists is no change, even when it is tracked and arrives
// after the record, by a pull (#1082): it is out of the guard's scope (Q78).
// The record knew git's ignores, not .toddignore's, so such a file counted as
// changed production and blocked every edit, the fix for it included. A
// non-ignored new file still counts.
func TestRecordChangedSkipsToddignored(t *testing.T) {
	inRecord := map[string]string{".toddignore": "notes/old.toy\n", "calc.toy": add}
	tree := map[string]string{".toddignore": "notes/old.toy\n", "calc.toy": add, "notes/old.toy": sub, "new.toy": mul}
	root, repo := vcstest.Committed(t, tree)
	r, _ := Next(toy.Toy{}, Record{}, inRecord, Step{Allowed: true, Green: true, Judged: true})

	got := r.ChangedBy(repo, root)

	slices.Sort(got)
	if want := []string{"new.toy"}; !slices.Equal(got, want) {
		t.Errorf("Changed = %v, want %v (notes/old.toy is .toddignored)", got, want)
	}
}

// The record a green step writes leaves out the files .toddignore lists
// (#1082): moved builds it from the same tree listing, so a toddignored file
// is not recorded and does not later read back as a change.
func TestRecordWriteSkipsToddignored(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{".toddignore": "notes/old.toy\n", "calc.toy": add, "notes/old.toy": sub})

	moved(repo, toy.Toy{}, runner.Config{}, root, "calc.toy", add, judge.Verdict{Verdict: "allow", After: lang.Green.String()}, true)

	r, ok := Load(root)
	if _, recorded := r.Files["notes/old.toy"]; !ok || recorded {
		t.Errorf("record loaded %v, holds notes/old.toy %v; want the record written without the .toddignored file", ok, recorded)
	}
}
