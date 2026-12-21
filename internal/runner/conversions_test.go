package runner

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// converts is toy with a conversion answer (#1443): its command prints the
// asked lines' files and the edited file, and ParseConversions makes each
// printed line a conversion line.
type converts struct{ toy.Toy }

func (converts) ConversionsCommand(lines []lang.Line) *lang.Analysis {
	var asked []string
	for _, l := range lines {
		asked = append(asked, l.File)
	}
	return &lang.Analysis{Files: map[string][]byte{".asked": []byte(strings.Join(asked, "\n") + "\n")}, Argv: []string{"sh", "-c", "cat .asked calc.toy"}}
}

func (converts) ParseConversions(stdout []byte) ([]lang.Line, error) {
	var out []lang.Line
	for _, s := range strings.Split(strings.TrimSpace(string(stdout)), "\n") {
		out = append(out, lang.Line{File: s})
	}
	return out, nil
}

// unconvertible is converts whose command cannot start.
type unconvertible struct{ converts }

func (unconvertible) ConversionsCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"todd-no-such-command"}}
}

// Conversions runs the adapter's answer in a copy of root with files set,
// its command's files written; a language without the answer has none.
func TestConversionsRunsTheAnswer(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	fixture.WriteFile(t, root+"/calc.toy", "old\n")
	c := ConfigFrom(nil)

	got, err := Conversions(toddignore.VCS, converts{}, c, root, map[string]string{"calc.toy": "edited\n"})([]lang.Line{{File: "decl.toy", Line: 3}})

	want := []lang.Line{{File: "decl.toy"}, {File: "edited"}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
	if Conversions(toddignore.VCS, toy.Toy{}, c, root, nil) != nil {
		t.Error("toy has no conversion answer, want no conversions func")
	}
}

// An answer that cannot be had is an error: no copy of root, or a command
// that does not start.
func TestConversionsFails(t *testing.T) {
	t.Parallel()
	c := ConfigFrom(nil)
	for name, run := range map[string]struct {
		l    lang.Language
		root string
	}{
		"no root":             {converts{}, filepath.Join(t.TempDir(), "missing")},
		"command won't start": {unconvertible{}, t.TempDir()},
	} {
		if got, err := Conversions(toddignore.VCS, run.l, c, run.root, nil)([]lang.Line{{File: "decl.toy", Line: 3}}); err == nil {
			t.Errorf("%s: got %v, want an error", name, got)
		}
	}
}
