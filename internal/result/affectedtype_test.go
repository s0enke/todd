package result

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// converting is toy whose lines outside functions are type declarations
// no line uses, and which become an interface on line 3 of calc.toy
// (#1443).
type converting struct{ toy.Toy }

func (converting) Decls(src []byte) ([]lang.Decl, error) {
	shape, err := toy.Toy{}.Shape(src)
	var ds []lang.Decl
	in := map[int]bool{}
	for name, f := range shape.Funcs {
		ds = append(ds, lang.Decl{Kind: "func", Func: name, Source: f.Body, Lines: [2]int{f.From, f.To}})
		for n := f.From; n <= f.To; n++ {
			in[n] = true
		}
	}
	n := 0
	for line := range strings.Lines(string(src)) {
		if n++; !in[n] {
			ds = append(ds, lang.Decl{Kind: "type", Source: line, Lines: [2]int{n, n}})
		}
	}
	return ds, err
}

func (converting) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (converting) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return map[lang.Line]lang.Stand{}, nil
}

func (converting) ConversionsCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (converting) ParseConversions([]byte) ([]lang.Line, error) {
	return []lang.Line{{File: "calc.toy", Line: 3}}, nil
}

// A changed type affects the tests that ran a line where it becomes an
// interface (#1443), not its whole package.
func TestAffectedUnitsOfChangedType(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root, shadow := t.TempDir(), t.TempDir()
	for dir, limit := range map[string]string{root: "1", shadow: "2"} {
		src := "limit=" + limit + "\nadd() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
		if err := os.WriteFile(filepath.Join(dir, "calc.toy"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l := converting{}
	head, err := staleness.Scan(git.Adapter{}, root, l)
	if err != nil {
		t.Fatal(err)
	}
	if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
		Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 3, To: 3}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 6, To: 6}}},
		},
		Packages: map[string]string{".": "."},
	}}); err != nil {
		t.Fatal(err)
	}

	units, _ := unitsAffected(runwire.Kept, git.Adapter{}, l, config(), root, shadow)
	var got []string
	for _, u := range units {
		got = append(got, u.Package+" "+u.Test)
	}

	if want := []string{". test_add"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
