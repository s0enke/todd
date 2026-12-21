package base

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// TestEditMoves judges the tree with the edited file at its new content,
// not as on disk (#1624): an edit that puts the production file back to the
// record's content leaves no production change, so it moves the record.
func TestTestEditMovesTakesTheEditsContent(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
	was, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": add, "calc_test.toy": tested}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, was); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), add+mul)

	if !TestEditMoves(toddignore.VCS, toy.Toy{}, root, "calc.toy", add, judge.Allowed("refactor", judge.State{Result: lang.Green})) {
		t.Error("got no move; want a move: the edit's content is the record's")
	}
}
