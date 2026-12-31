package base

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// An allow moves the last green only while the files on disk are the ones
// that the check read at its start, and before the check's deadline: todd
// saves only the tree that it checked (Q157).
func TestRecordedSavesOnlyTheTreeThatTheCheckRead(t *testing.T) {
	read := map[string]string{"calc.toy": add, "calc_test.toy": tested}
	hour := time.Now().Add(time.Hour)
	for _, tc := range []struct {
		name  string
		file  string // changed since the read; "": none
		until time.Time
		moves bool
	}{
		{"no file changed", "", hour, true},
		{"no deadline", "", time.Time{}, true},
		{"another file changed", "calc_test.toy", hour, false},
		{"the edited file changed", "calc.toy", hour, false},
		{"past the deadline", "", time.Now().Add(-time.Second), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			root, repo := vcstest.Committed(t, read)
			if tc.file != "" {
				fixture.WriteFile(t, filepath.Join(root, tc.file), sub)
			}
			c := runner.LoadConfig()
			c.Read, c.Until = read, tc.until

			Recorded(runwire.Kept, repo, toy.Toy{}, c, root, "calc.toy", add+mul, judge.Allowed("red", judge.State{Result: lang.Green}))

			r, ok := Load(root)
			if ok != tc.moves || ok && r.Files["calc.toy"] != covermap.FileHash([]byte(add+mul)) {
				t.Errorf("record %v (%v), want one of the edit: %v", r, ok, tc.moves)
			}
		})
	}
}
