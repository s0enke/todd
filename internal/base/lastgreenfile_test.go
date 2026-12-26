package base

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A changed file the record holds no content of is the file at HEAD when
// its hash is the record's (#1589); else the record has no content of it.
func TestLastGreenFileTakesHeadsWhenItsHashIsTheRecords(t *testing.T) {
	for _, tc := range []struct {
		name, recorded, want string
		err                  error
	}{
		{"HEAD has the last green's", "1\n", "1\n", nil},
		{"HEAD has another", "0\n", "", ErrNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			root, repo := vcstest.Committed(t, map[string]string{"a.txt": "1\n"})
			r, _ := Next(toy.Toy{}, Record{}, map[string]string{"a.txt": tc.recorded}, Step{Allowed: true, Green: true, Judged: true})
			fixture.WriteFile(t, filepath.Join(root, "a.txt"), "2\n")

			b, err := LastGreenFile(repo, root, r, "a.txt")

			if string(b) != tc.want || !errors.Is(err, tc.err) {
				t.Errorf("got %q, %v; want %q, %v", b, err, tc.want, tc.err)
			}
		})
	}
}

// A file the record holds the content of is the record's, also when HEAD
// has another.
func TestLastGreenFileTakesTheRecordsContent(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": "head\n"})
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": "green\n"}, Step{Allowed: true, Green: true, Judged: true})

	b, err := LastGreenFile(repo, root, r, "calc.toy")

	if string(b) != "green\n" || err != nil {
		t.Errorf("got %q, %v; want the record's content", b, err)
	}
}
