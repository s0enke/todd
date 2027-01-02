package runwire

import (
	"strconv"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// consts is toy with declarations and a standing answer (#1442): each
// function is a func declaration, each other line a const; each asked line
// stands for line 3 of its file.
type consts struct{ toy.Toy }

func (consts) Decls(src []byte) ([]lang.Decl, error) {
	shape, err := toy.Toy{}.Shape(src)
	var ds []lang.Decl
	for name, f := range shape.Funcs {
		ds = append(ds, lang.Decl{Kind: "func", Func: name, Source: f.Body, Lines: [2]int{f.From, f.To}})
	}
	n := 0
	for line := range strings.Lines(string(src)) {
		n++
		if in := func() bool {
			for _, f := range shape.Funcs {
				if f.From <= n && n <= f.To {
					return true
				}
			}
			return false
		}(); !in {
			ds = append(ds, lang.Decl{Kind: "const", Source: line, Lines: [2]int{n, n}})
		}
	}
	return ds, err
}

func (consts) StandingCommand(lines []lang.Line) *lang.Analysis {
	var asked []string
	for _, l := range lines {
		asked = append(asked, l.File+":"+strconv.Itoa(l.Line))
	}
	return &lang.Analysis{Files: map[string][]byte{".asked": []byte(strings.Join(asked, "\n") + "\n")}, Argv: []string{"cat", ".asked"}}
}

func (consts) ParseStanding(stdout []byte) (map[lang.Line]lang.Stand, error) {
	stands := map[lang.Line]lang.Stand{}
	for _, s := range strings.Fields(string(stdout)) {
		file, n, _ := strings.Cut(s, ":")
		line, err := strconv.Atoi(n)
		if err != nil {
			return nil, err
		}
		stands[lang.Line{File: file, Line: line}] = lang.Stand{Lines: []lang.Line{{File: file, Line: 3}}}
	}
	return stands, nil
}

// A changed const's users count under ByDecl of the map run (#1442).
func TestCoverageMapLineCountsChangedConsts(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "limit=1\nadd() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	l, c := consts{}, runner.LoadConfig()
	_, _, _ = CoverageMap(git.Adapter{}, l, c, root, nil)
	var heard domaineventtest.Memory
	c.Events = &heard

	_, _, _ = CoverageMap(git.Adapter{}, l, c, root, map[string]string{"calc.toy": "limit=2\nadd() {\n\techo $(($1 + $2))\n}\n"})

	if runs := eventsOf[domainevent.CoverageMapRan](&heard); len(runs) != 1 || runs[0].ByDecl != 1 || runs[0].ByDir != 0 {
		t.Errorf("map runs %+v; want one with ByDecl 1, ByDir 0", runs)
	}
}
