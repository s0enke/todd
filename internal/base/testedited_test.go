package base

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// An allowed green test edit moves the record while no production file
// differs from it (Q86, #559); the map beside it stays, of its own tree.
// A deny, or a production change no gate judged, leaves the record. The
// verdict passes through.
func TestTestEdited(t *testing.T) {
	edit := tested + "test_more() {\n\t:\n}\n"
	green := judge.Allowed("refactor", judge.State{Result: lang.Green})
	for _, tc := range []struct {
		name  string
		v     judge.Verdict
		prod  string // calc.toy on disk
		moves bool
	}{
		{"an allowed green test edit", green, add, true},
		{"a deny", judge.Denied("test-passes", "the test passes"), add, false},
		{"a production change no gate judged", green, add + mul, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
			was, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": add, "calc_test.toy": tested}, Step{Allowed: true, Green: true, Judged: true})
			m := covermap.Taken{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add"}}}}
			if err := Save(root, was); err != nil {
				t.Fatal(err)
			}
			if err := cachedir.Write(root, "last-green-map.json", m); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), tc.prod)

			v := TestEdited(repo, toy.Toy{}, runner.Config{}, root, "calc_test.toy", edit, tc.v)

			want := was
			if tc.moves {
				files := map[string]string{"calc.toy": add, "calc_test.toy": edit}
				want, _ = Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})
				want = atHead(repo, root, want, files) // the record names HEAD's commit (#1624)
			}
			got, _ := Load(root)
			kept, _ := cachedir.Read[covermap.Taken](root, "last-green-map.json")
			if v != tc.v || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(kept, m) {
				t.Errorf("got %v, record %v, map %v; want %v, record %v, map %v", v, got, kept, tc.v, want, m)
			}
		})
	}
}
