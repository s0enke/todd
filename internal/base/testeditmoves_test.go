package base

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// TestEditMoves says whether TestEdited would move the record, and writes
// nothing (#1579): an allowed green test edit while no production file
// differs from the record moves it; a red one, a deny, or a production
// change no gate judged does not.
func TestTestEditMoves(t *testing.T) {
	edit := tested + "test_more() {\n\t:\n}\n"
	green := judge.Allowed("refactor", judge.State{Result: lang.Green})
	for _, tc := range []struct {
		name  string
		v     judge.Verdict
		prod  string // calc.toy on disk
		moves bool
	}{
		{"an allowed green test edit", green, add, true},
		{"an allowed red test edit", judge.Allowed("test-fails", judge.State{Result: lang.Red}), add, false},
		{"a deny", judge.Denied("test-passes", "the test passes"), add, false},
		{"a production change no gate judged", green, add + mul, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
			was, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": add, "calc_test.toy": tested}, Step{Allowed: true, Green: true, Judged: true})
			if err := Save(root, was); err != nil {
				t.Fatal(err)
			}
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), tc.prod)

			moves := TestEditMoves(toddignore.VCS, toy.Toy{}, root, "calc_test.toy", edit, tc.v)

			if got, _ := Load(root); moves != tc.moves || !reflect.DeepEqual(got, was) {
				t.Errorf("got %v, record %v; want %v, record %v", moves, got, tc.moves, was)
			}
		})
	}
}
