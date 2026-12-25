package cycle

import (
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// importing is toy with its source lines as the shape's imports, as Go's
// are, and a fixed answer about what an edit changes beside the tests.
type importing struct {
	toy.Toy
	edit lang.TestFileEdit
	err  error
}

func (importing) Shape(src []byte) (lang.Shape, error) {
	var imports, rest strings.Builder
	for line := range strings.Lines(string(src)) {
		if strings.HasPrefix(line, ". ") {
			imports.WriteString(line)
		} else {
			rest.WriteString(line)
		}
	}
	s, err := toy.Toy{}.Shape([]byte(rest.String()))
	s.Imports = imports.String()
	return s, err
}

func (i importing) TestFileEdit(_, _ []byte) (lang.TestFileEdit, error) { return i.edit, i.err }

// A test taken back with the import only it used is back to the last green
// when the adapter reports nothing beside the tests (#1957, #484). Whatever
// else it reports, an error, or an adapter that can't tell: not back. A
// function the edit touches still has to end as at the last green.
func TestBackToWithAnImportThatLeaves(t *testing.T) {
	const (
		c     = "test_c() {\nassert 0\n}\n"
		a     = "test_a() {\nassert 1\n}\n"
		aMore = "test_a() {\nassert 1\nassert 2\n}\n"
		b     = "test_b() {\nassert 3\n}\n"
		both  = ". ./a.toy\n. ./b.toy\n"
		one   = ". ./a.toy\n"
	)
	for _, tc := range []struct {
		name     string
		l        lang.Language
		last     []byte
		old, new string
		want     bool
	}{
		{"a file new since the last green", importing{}, nil, both + a + b, one + a, true},
		{"a file of the last green", importing{}, []byte(c), both + c + a + b, one + c + a, true},
		{"the rest stays, the adapter reports other", importing{edit: lang.TestFileEdit{Other: true}}, nil, both + a + b, both + a, true},
		{"the rest is the last green's, the adapter reports other", importing{edit: lang.TestFileEdit{Other: true}}, []byte(one + c), both + c + a + b, one + c + a, true},
		{"a test beside it changes", importing{}, nil, both + a + b, one + aMore, false},
		{"something other", importing{edit: lang.TestFileEdit{Other: true}}, nil, both + a + b, one + a, false},
		{"something added", importing{edit: lang.TestFileEdit{Added: []string{"x"}}}, nil, both + a + b, one + a, false},
		{"something added that runs unnamed", importing{edit: lang.TestFileEdit{Runs: true}}, nil, both + a + b, one + a, false},
		{"a declaration removed", importing{edit: lang.TestFileEdit{Decls: []string{"x"}}}, nil, both + a + b, one + a, false},
		{"an answer that is an error", importing{err: errors.New("no parse")}, nil, both + a + b, one + a, false},
		{"an adapter that can't tell", struct{ lang.Language }{importing{}}, nil, both + a + b, one + a, false},
	} {
		if got := BackTo(tc.l, tc.last, []byte(tc.old), []byte(tc.new)); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A Go test taken back with its import is back; one that brings in a
// package-level variable is not, though the variable calls nothing (#1957).
func TestBackToBringsInNoVariable(t *testing.T) {
	const (
		one   = "package calc\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n"
		both  = "package calc\n\nimport (\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestA(t *testing.T) {}\n\nfunc TestB(t *testing.T) { t.Fatal(strings.ToUpper(\"b\")) }\n"
		added = "\nvar seed = 1\n"
	)
	if !BackTo(golang.Go{}, nil, []byte(both), []byte(one)) {
		t.Error("the import leaves with its test: got false, want true")
	}
	if BackTo(golang.Go{}, nil, []byte(both), []byte(one+added)) {
		t.Error("a variable comes in: got true, want false")
	}
}
