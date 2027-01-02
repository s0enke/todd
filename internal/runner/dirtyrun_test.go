package runner

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
)

// The dirty run asks the test run port for its names on the tree with files
// set (#1594): the names stored for that tree are taken, the others run in the
// shadow copy it is given, and the question emits one event under its own store
// name. The same names on another tree run.
func TestDirtyRunAsksThePort(t *testing.T) {
	t.Setenv("TODD_EXEC", "") // the tests run on the host
	root := fixture.Committed(t, map[string]string{"calc.toy": "of the root\n"})
	shadow := fixture.Committed(t, map[string]string{"calc.toy": "of the copy\n"})
	l := storedScript{scriptedNames{log: filepath.Join(t.TempDir(), "log"), script: `echo pass a; echo fail b`}}
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: l, Root: root}
	edit := map[string]string{"calc.toy": "of the edit\n"}
	DirtyRun(git.Adapter{}, l, c, edit, shadow, []string{"a", "b"})
	var heard domaineventtest.Memory
	c.Events, c.Metrics = &heard, "" // no file that TODD_METRICS names

	r, cause, units := DirtyRun(git.Adapter{}, l, c, edit, shadow, []string{"b"})

	if want := map[lang.UnitID]bool{{".", "b"}: false}; r != lang.Red || cause != "" || !maps.Equal(units, want) {
		t.Errorf("got %v %q %v, want red and %v", r, cause, units, want)
	}
	DirtyRun(git.Adapter{}, l, c, nil, shadow, []string{"b"})
	ran := toytest.AskedLines(t, l.log)
	if len(ran) != 6 || !slices.Equal(ran[1:3], []string{"of the copy", "a b"}) || !slices.Equal(ran[4:], []string{"of the copy", "b"}) {
		t.Errorf("ran %q; want a and b on the edit's tree, then b on the root's, in the copy", ran)
	}
	var answers []string
	for _, e := range heard.Events() {
		switch e := e.(type) {
		case domainevent.StoreHits:
			answers = append(answers, "store hit "+e.Store)
		case domainevent.StoreMissOfTests:
			answers = append(answers, "store miss "+e.Store)
		}
	}
	if want := []string{"store hit named tests", "store miss named tests"}; !slices.Equal(answers, want) {
		t.Errorf("store answers %q, want %q", answers, want)
	}
}

// storedScript is scriptedNames with a fingerprint, so a check stores its runs.
type storedScript struct{ scriptedNames }

func (storedScript) Fingerprint() []string { return []string{"echo", "stored script"} }
