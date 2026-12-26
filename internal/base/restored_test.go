package base

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// An edit restores the record when no file of the tree after it differs
// from the record's, the edited one with its new content (#957): files
// git lists and the record's alike, as Changed counts them.
func TestRecordRestored(t *testing.T) {
	committed := map[string]string{"calc.toy": add, "calc_test.toy": tested}
	amber := ". ./calc.toy\ntest_add() {\n\tmissing 2 3\n}\n"
	for _, tc := range []struct {
		name    string
		content string
		disk    func(t *testing.T, root string, repo *vcstest.Memory)
		want    bool
	}{
		{"restores the record", tested, func(*testing.T, string, *vcstest.Memory) {}, true},
		{"the edit differs", tested + "test_more() {\n\tadd 1 1\n}\n", func(*testing.T, string, *vcstest.Memory) {}, false},
		{"another file differs", tested, func(t *testing.T, root string, _ *vcstest.Memory) {
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
		}, false},
		{"a new file", tested, func(t *testing.T, root string, repo *vcstest.Memory) {
			fixture.WriteFile(t, filepath.Join(root, "new.toy"), mul)
			repo.Paths = append(repo.Paths, "new.toy")
		}, false},
		{"a recorded file is gone", tested, func(t *testing.T, root string, _ *vcstest.Memory) {
			if err := os.Remove(filepath.Join(root, "calc.toy")); err != nil {
				t.Fatal(err)
			}
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, repo := vcstest.Committed(t, committed)
			r, _ := Next(toy.Toy{}, Record{}, committed, Step{Allowed: true, Green: true, Judged: true})
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), amber)
			tc.disk(t, root, &repo)

			if got := r.Restored(repo, root, "calc_test.toy", tc.content); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
