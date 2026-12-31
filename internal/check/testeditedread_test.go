package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A green test edit moves the last green only while the files on disk are
// the ones that the check read at its start (Q157).
func TestTestEditedSavesOnlyTheTreeThatTheCheckRead(t *testing.T) {
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	edit := tests + "# more\n"
	for _, tc := range []struct {
		name  string
		notes string // notes.md after the read
		moves bool
	}{
		{"no file changed", "notes\n", true},
		{"another file changed", "other notes\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			files := map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": tests, "notes.md": "notes\n"}
			root := fixture.Committed(t, files)
			r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
			if err := base.Save(root, r); err != nil {
				t.Fatal(err)
			}
			c := runner.LoadConfig()
			c.Read = files
			fixture.WriteFile(t, filepath.Join(root, "notes.md"), tc.notes)
			v := judge.Allowed("refactor", judge.State{Result: lang.Green})

			got := testEdited(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", edit, v)

			now, _ := base.Load(root)
			if moved := now.Files["calc_test.toy"] != r.Files["calc_test.toy"]; got != v || moved != tc.moves {
				t.Errorf("got %+v, the last green moved: %v; want %+v, %v", got, moved, v, tc.moves)
			}
		})
	}
}
