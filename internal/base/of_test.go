package base

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// With a record, the base is the record, whatever the tree holds now.
func TestOfRecord(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": add + sub})
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": add}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, r); err != nil {
		t.Fatal(err)
	}

	if got := Of(git.Adapter{}, toy.Toy{}, root).ChangedBy(git.Adapter{}, root); !slices.Equal(got, []string{"calc.toy"}) {
		t.Errorf("changed %v; want calc.toy, changed since the record", got)
	}
}

// Without a repository, T0 is the tree on disk, and a file written after it
// is a change (#560).
func TestOfWithoutRepository(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add)

	b := Of(git.Adapter{}, toy.Toy{}, root)

	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
	fixture.WriteFile(t, filepath.Join(root, "lib", "new.toy"), mul)
	was, err := b.FileBy(cycle.VCS, root, "calc.toy")
	if got := b.ChangedBy(git.Adapter{}, root); !slices.Equal(got, []string{"calc.toy", "lib/new.toy"}) || string(was) != add || err != nil {
		t.Errorf("changed %v, calc.toy was %q (%v); want calc.toy and lib/new.toy changed, calc.toy from add", got, was, err)
	}
}

// Without a record, the base is T0, the tree of the first check, never HEAD
// (Q86, #560): code from before T0 is not judged, whether committed or not,
// and T0 is saved as the record.
func TestOfWithoutRecordIsT0(t *testing.T) {
	for name, start := range map[string]func(t *testing.T) string{
		"committed": func(t *testing.T) string {
			return fixture.Committed(t, map[string]string{"calc.toy": add})
		},
		"uncommitted": func(t *testing.T) string {
			root := fixture.Committed(t, map[string]string{"calc.toy": ""})
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add)
			return root
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := start(t)

			Of(git.Adapter{}, toy.Toy{}, root)

			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
			b := Of(git.Adapter{}, toy.Toy{}, root) // the next check: T0 is kept
			was, err := b.FileBy(cycle.VCS, root, "calc.toy")
			_, green := Load(root)
			if got := b.ChangedBy(git.Adapter{}, root); !slices.Equal(got, []string{"calc.toy"}) || string(was) != add || err != nil || green {
				t.Errorf("changed %v, calc.toy was %q (%v), a last green %v; want calc.toy changed from add, T0 kept, no last green", got, was, err, green)
			}
		})
	}
}
