package cached

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
)

// The proven maps are read newest first, never a kept map; one that cannot
// be read counts as absent, and so do all without a readable index (#1768).
func TestProven(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(root string) error // after the maps of a, b and c are saved
		want  []string
	}{
		{"all", func(string) error { return nil }, []string{"Testc", "Testb", "Testa"}},
		{"one damaged", func(root string) error {
			idx, _ := cachedir.Read[[]entry](root, "proven-maps.json")
			return cachedir.Write(root, idx[1].File, "no map")
		}, []string{"Testc", "Testa"}},
		{"one gone", func(root string) error {
			idx, _ := cachedir.Read[[]entry](root, "proven-maps.json")
			path, err := cachedir.Path(root, idx[0].File)
			if err != nil {
				return err
			}
			return os.Remove(path)
		}, []string{"Testb", "Testa"}},
		{"a damaged index", func(root string) error { return cachedir.Write(root, "proven-maps.json", "no index") }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // macOS: UserCacheDir ignores XDG_CACHE_HOME
			root := t.TempDir()
			if err := (Files{}).Save(root, provenOf("kept")); err != nil {
				t.Fatal(err)
			}
			for _, h := range []string{"a", "b", "c"} {
				if err := (Files{}).SaveProven(root, provenOf(h)); err != nil {
					t.Fatal(err)
				}
			}
			if err := tc.setup(root); err != nil {
				t.Fatal(err)
			}

			var got []string
			for _, c := range (Files{}).Proven(root) {
				got = append(got, c.Map.Units[0].Test)
			}

			if !slices.Equal(got, tc.want) {
				t.Errorf("proven maps %q, want %q", got, tc.want)
			}
		})
	}
}
