package base

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The record names HEAD's commit at the green and keeps the content of a
// file it lists only the hash of when HEAD's blob is another, up to 1 MiB
// (#1624).
func TestAtHeadKeepsTheContentHeadDoesNotHave(t *testing.T) {
	root := t.TempDir()
	m, revs := vcstest.State{Tracked: []string{"same.txt", "data.txt"}, Content: map[string]string{"same.txt": "s\n", "data.txt": "1\n"}}.Memory(t, root)
	files := map[string]string{
		"same.txt": "s\n",
		"data.txt": "2\n",
		"new.txt":  "n\n",
		"max.txt":  strings.Repeat("x", 1<<20),
		"big.txt":  strings.Repeat("y", 1<<20+1),
	}
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})

	r = atHead(m, root, r, files)

	for _, tc := range []struct {
		file string
		err  error
	}{{"data.txt", nil}, {"new.txt", nil}, {"max.txt", nil}, {"same.txt", ErrNoContent}, {"big.txt", ErrNoContent}} {
		b, err := r.FileBy(cycle.VCS, root, tc.file)
		if !errors.Is(err, tc.err) || err == nil && string(b) != files[tc.file] {
			t.Errorf("%s: got %d bytes, %v; want its content kept: %v", tc.file, len(b), err, tc.err == nil)
		}
	}
	if r.Head != revs.Head {
		t.Errorf("got Head %q, want %q", r.Head, revs.Head)
	}
}

// The copy of the last green sets back a file that is no code from the
// record's content when HEAD never had it (#1624).
func TestTreeSetsBackTheContentTheRecordKeeps(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"data.txt": "1\n"})
	files := map[string]string{"data.txt": "2\n"}
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})
	r = atHead(git.Adapter{}, root, r, files)
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "3\n")

	dir, problem := Tree(git.Adapter{}, root, r)

	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	b, err := os.ReadFile(filepath.Join(dir, "data.txt"))
	if problem != "" || err != nil || string(b) != "2\n" {
		t.Errorf("got %q (%v), problem %q; want the last green's 2", b, err, problem)
	}
}

// A file the record holds only the hash of is the blob at the record's
// HEAD commit, else at its upstream base, when its hash is the record's;
// the HEAD of now does not count once the record names a commit (#1624).
func TestLastGreenFileLooksInTheRecordsCommits(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"data.txt": "A\n"})
	a := fixture.Git(t, root, "rev-parse", "HEAD")
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "B\n")
	fixture.Git(t, root, "commit", "-q", "-am", "B")
	b := fixture.Git(t, root, "rev-parse", "HEAD")
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "C\n")
	fixture.Git(t, root, "commit", "-q", "-am", "C")
	fixture.WriteFile(t, filepath.Join(root, "data.txt"), "D\n")
	for _, tc := range []struct {
		name, green, head, base, want string
		err                           error
	}{
		{"at the record's HEAD", "A\n", a, "", "A\n", nil},
		{"at its HEAD before its base", "B\n", b, a, "B\n", nil},
		{"at its base", "A\n", b, a, "A\n", nil},
		{"at neither", "A\n", b, "", "", ErrNoContent},
		{"only at the HEAD of now", "C\n", b, a, "", ErrNoContent},
		{"its HEAD gone", "C\n", strings.Repeat("0", len(a)), "", "", ErrNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := Record{Files: map[string]string{"data.txt": hash(tc.green)}, Head: tc.head, Base: tc.base}

			got, err := LastGreenFile(cycle.VCS, root, r, "data.txt")

			if string(got) != tc.want || !errors.Is(err, tc.err) {
				t.Errorf("got %q, %v; want %q, %v", got, err, tc.want, tc.err)
			}
		})
	}
}
