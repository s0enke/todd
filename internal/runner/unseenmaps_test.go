package runner

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/testrun"
)

// seenOnly is toy whose units command passes test_seen.
type seenOnly struct{ toy.Toy }

func (seenOnly) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"echo", "pass test_seen"}}
}

// tellsUnseen is seenOnly with a command of its own for an unseen tree,
// which does not build. It notes what that command was asked for.
type tellsUnseen struct {
	seenOnly
	limit *time.Duration
	only  *[]lang.Unit
}

func (u tellsUnseen) UnitsOfUnseen(limit time.Duration, only []lang.Unit) *lang.Analysis {
	*u.limit, *u.only = limit, only
	return &lang.Analysis{Argv: []string{"echo", "build-failed unused.toy"}}
}

// Only the question of a tree that todd has not run asks the adapter for the
// command that builds what no test needs: a normal check makes no extra build
// (#2059). An adapter without such a command gets Units for both.
func TestMapsAsksForTheUnseenTreesCommand(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	for name, c := range map[string]struct {
		l      lang.Language
		unseen bool
		cause  string
	}{
		"unseen":                        {tellsUnseen{limit: new(time.Duration), only: new([]lang.Unit)}, true, "compile-error"},
		"a normal check":                {tellsUnseen{limit: new(time.Duration), only: new([]lang.Unit)}, false, ""},
		"unseen, no command of its own": {seenOnly{}, true, ""},
	} {
		t.Run(name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
			conf := LoadConfig()
			conf.Cache = t.TempDir()

			a := Maps(Kept, git.Adapter{}, c.l, conf).Map(testrun.MapQ{Root: root, Unseen: c.unseen})

			if a.Cause != c.cause || (a.Problem != "") != (c.cause != "") {
				t.Errorf("got %+v, want cause %q", a, c.cause)
			}
		})
	}
}

// The command for an unseen tree gets the run's limit and each asked unit once.
func TestUnseenMapsAsksForTheUnitsOnce(t *testing.T) {
	t.Parallel()
	c := LoadConfig()
	c.TestTimeout = 42 * time.Second
	l := tellsUnseen{limit: new(time.Duration), only: new([]lang.Unit)}
	add := lang.Unit{Package: ".", Test: "test_add"}

	UnseenMaps{PlainMaps{l, c, t.TempDir()}, l}.Units("", nil, []lang.Unit{add, add})

	if *l.limit != c.TestTimeout || !slices.Equal(namesOf(*l.only), []string{"test_add"}) {
		t.Errorf("asked with limit %v for %v, want %v and test_add once", *l.limit, *l.only, c.TestTimeout)
	}
}
