package cycle

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A new file's changed lines run from its first line to its last one,
// without a newline after it (#853): the standing answer is asked for
// exactly those.
func TestUnrunThroughAsksNewFileLines(t *testing.T) {
	var asked []lang.Line
	standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
		asked = lines
		return nil, nil
	}
	scope := Scope{Lines: map[string]map[int]bool{"notes.toy": nil}}

	UnrunThrough(toy.Toy{}, scope, lang.CoverageMap{}, map[string]string{"notes.toy": "# one\n# two"}, standing)

	if want := []lang.Line{{File: "notes.toy", Line: 1}, {File: "notes.toy", Line: 2}}; !slices.Equal(asked, want) {
		t.Errorf("asked %v, want %v", asked, want)
	}
}

// A file a copy may run unseen, whose line standing leaves out, is not
// the end: a changed declaration in a file after it still counts (#853).
func TestUnrunThroughPastEmbeddedFile(t *testing.T) {
	decl := lang.Line{File: "calc.toy", Line: 2}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{decl: {Lines: []lang.Line{{File: "calc.toy", Line: 9}}}}, nil
	}
	scope := Scope{Lines: map[string]map[int]bool{"a.txt": {1: true}, "calc.toy": {2: true}}}
	files := map[string]string{"a.txt": "data\n", "calc.toy": "# head\n# a declaration\n"}

	got, _ := UnrunThrough(toy.Toy{}, scope, lang.CoverageMap{Unseen: []string{"a.txt"}}, files, standing)

	if want := []string{"calc.toy:2"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
