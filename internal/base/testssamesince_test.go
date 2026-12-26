package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The tests are the base's when no test file differs from the base Since
// picks (#643): without a record that is HEAD, by the same rule as the
// record's.
func TestTestsSameAtHEAD(t *testing.T) {
	for _, tc := range []struct {
		name, file, content string
		want                bool
	}{
		{"a production file changed", "calc.toy", add + sub, true},
		{"a test file changed", "calc_test.toy", tested + "test_more() {\n\tadd 1 1\n}\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir()) // no record
			root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
			fixture.WriteFile(t, filepath.Join(root, tc.file), tc.content)
			repo.OnDisk[tc.file] = tc.content

			if got := TestsSame(repo, toy.Toy{}, Since(root, "HEAD"), root); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
