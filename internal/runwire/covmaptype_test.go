package runwire

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// typed is consts whose other lines are types, which no line uses, with a
// conversion answer (#1443): every type becomes an interface on line 3 of
// calc.toy.
type typed struct{ consts }

func (typed) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return map[lang.Line]lang.Stand{}, nil
}

func (typed) Decls(src []byte) ([]lang.Decl, error) {
	ds, err := consts{}.Decls(src)
	for i := range ds {
		if ds[i].Kind == "const" {
			ds[i].Kind = "type"
		}
	}
	return ds, err
}

func (typed) ConversionsCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (typed) ParseConversions([]byte) ([]lang.Line, error) {
	return []lang.Line{{File: "calc.toy", Line: 3}}, nil
}

// A changed type's conversions count under ByConv of the map run (#1443).
func TestCoverageMapLineCountsConversions(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "limit=1\nadd() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	l, c := typed{}, runner.LoadConfig()
	_, _, _ = CoverageMap(git.Adapter{}, l, c, root, nil)
	var heard domaineventtest.Memory
	c.Events = &heard

	_, _, _ = CoverageMap(git.Adapter{}, l, c, root, map[string]string{"calc.toy": "limit=2\nadd() {\n\techo $(($1 + $2))\n}\n"})

	if runs := eventsOf[domainevent.CoverageMapRan](&heard); len(runs) != 1 || runs[0].ByConv != 1 || runs[0].ByDir != 0 {
		t.Errorf("map runs %+v; want one with ByConv 1, ByDir 0", runs)
	}
}
