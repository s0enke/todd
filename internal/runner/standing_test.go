package runner

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// answers is toy with a standing answer (#852): its command prints the
// asked lines it was handed and the edited file, and ParseStanding makes
// each printed line a line standing for the first asked one.
type answers struct{ toy.Toy }

func (answers) StandingCommand(lines []lang.Line) *lang.Analysis {
	var asked []string
	for _, l := range lines {
		asked = append(asked, l.File)
	}
	return &lang.Analysis{Files: map[string][]byte{".asked": []byte(strings.Join(asked, "\n") + "\n")}, Argv: []string{"sh", "-c", "cat .asked calc.toy"}}
}

func (answers) ParseStanding(stdout []byte) (map[lang.Line]lang.Stand, error) {
	var by []lang.Line
	for _, s := range strings.Split(strings.TrimSpace(string(stdout)), "\n") {
		by = append(by, lang.Line{File: s})
	}
	return map[lang.Line]lang.Stand{{File: "asked"}: {Lines: by}}, nil
}

// Standing runs the adapter's answer in a copy of root with files set, its
// command's files written; a language without the answer has none.
func TestStandingRunsTheAnswer(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	fixture.WriteFile(t, root+"/calc.toy", "old\n")
	c := ConfigFrom(nil)

	got, err := Standing(toddignore.VCS, answers{}, c, root, map[string]string{"calc.toy": "edited\n"})([]lang.Line{{File: "decl.toy", Line: 3}})

	want := []lang.Line{{File: "decl.toy"}, {File: "edited"}}
	if err != nil || !slices.Equal(got[lang.Line{File: "asked"}].Lines, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
	if Standing(toddignore.VCS, toy.Toy{}, c, root, nil) != nil {
		t.Error("toy has no standing answer, want no standing func")
	}
}
