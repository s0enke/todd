package base

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The tests are the last green's when no test file differs from the
// record's (#643): changed, new or gone, as Changed counts them. A changed
// production file doesn't count.
func TestRecordTestsSame(t *testing.T) {
	committed := map[string]string{"calc.toy": add, "calc_test.toy": tested}
	for _, tc := range []struct {
		name string
		disk func(t *testing.T, root string)
		want bool
	}{
		{"the record's tree", func(*testing.T, string) {}, true},
		{"a production file changed", func(t *testing.T, root string) {
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
		}, true},
		{"a test file changed", func(t *testing.T, root string) {
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tested+"test_more() {\n\tadd 1 1\n}\n")
		}, false},
		{"a new test file", func(t *testing.T, root string) {
			fixture.WriteFile(t, filepath.Join(root, "more_test.toy"), tested)
		}, false},
		{"a recorded test file is gone", func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, "calc_test.toy")); err != nil {
				t.Fatal(err)
			}
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, committed)
			r, _ := Next(toy.Toy{}, Record{}, committed, Step{Allowed: true, Green: true, Judged: true})
			tc.disk(t, root)

			if got := TestsSame(git.Adapter{}, toy.Toy{}, r, root); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// The production is the last green's when no production file differs from the
// record's (#1104): changed, new or gone, as Changed counts them. A changed
// test file doesn't count. It is the production side of TestsSame.
func TestRecordProdSame(t *testing.T) {
	committed := map[string]string{"calc.toy": add, "calc_test.toy": tested}
	for _, tc := range []struct {
		name string
		disk func(t *testing.T, root string)
		want bool
	}{
		{"the record's tree", func(*testing.T, string) {}, true},
		{"a test file changed", func(t *testing.T, root string) {
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tested+"test_more() {\n\tadd 1 1\n}\n")
		}, true},
		{"a production file changed", func(t *testing.T, root string) {
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+sub)
		}, false},
		{"a new production file", func(t *testing.T, root string) {
			fixture.WriteFile(t, filepath.Join(root, "more.toy"), add)
		}, false},
		{"a recorded production file is gone", func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, "calc.toy")); err != nil {
				t.Fatal(err)
			}
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, committed)
			r, _ := Next(toy.Toy{}, Record{}, committed, Step{Allowed: true, Green: true, Judged: true})
			tc.disk(t, root)

			if got := ProdSame(git.Adapter{}, toy.Toy{}, r, root); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
