package base

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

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

			b := Of(toy.Toy{}, root)

			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
			was, err := b.File(root, "calc.toy")
			_, saved := Load(root)
			if got := b.Changed(root); !slices.Equal(got, []string{"calc.toy"}) || string(was) != add || err != nil || !saved {
				t.Errorf("changed %v, calc.toy was %q (%v), saved %v; want calc.toy changed from add, T0 saved", got, was, err, saved)
			}
		})
	}
}
