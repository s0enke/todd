package base

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The green gate judged every production change since the record: its
// allow moves the record to the tree with the edit, its deny leaves it.
// The verdict passes through.
func TestJudged(t *testing.T) {
	for _, tc := range []struct {
		name  string
		v     judge.Verdict
		moves bool
	}{
		{"an allow", judge.Allowed("red", judge.State{Result: lang.Green}), true},
		{"a deny", judge.Denied("over-implemented", "a mutant survives"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested, "gone.toy": sub})
			if err := os.Remove(filepath.Join(root, "gone.toy")); err != nil {
				t.Fatal(err)
			}

			v := Judged(toy.Toy{}, root, "calc.toy", add+mul, tc.v)

			got, ok := Load(root)
			want, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": add + mul, "calc_test.toy": tested}, Step{Allowed: true, Green: true, Judged: true})
			if v != tc.v || ok != tc.moves || tc.moves && !reflect.DeepEqual(got, want) {
				t.Errorf("got %v, record %v (%v); want %v, record %v: %v", v, got, ok, tc.v, tc.moves, want)
			}
		})
	}
}
