package result

import (
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// unparsed is toy with bindings, for which broken.toy does not parse.
type unparsed struct{ toy.Toy }

func (unparsed) Shape(src []byte) (lang.Shape, error) {
	if strings.HasPrefix(string(src), "broken() {") {
		return lang.Shape{}, errors.New("does not parse")
	}
	return toy.Toy{}.Shape(src)
}

func (unparsed) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (unparsed) ParseBindings([]byte) (lang.Bindings, error) { return lang.Bindings{}, nil }

// A production file that does not parse, such as one below testdata, is no
// missing answer for the bindings: a test edit gets the result of its dirty
// test (#2232).
func TestStateBesideAFileThatDoesNotParse(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	root := fixture.Committed(t, map[string]string{"helpers_test.toy": helpersFile, "other_test.toy": otherFile, "broken.toy": "broken() {\n\techo 1\n}\n"})

	s, problem := State(runwire.Kept, git.Adapter{}, unparsed{}, config(), root, map[string]string{"helpers_test.toy": strings.Replace(helpersFile, "= 2", "= 5", 1)}, false)

	if want := map[lang.UnitID]bool{{".", "test_two"}: false}; problem != "" || s.Result != lang.Red || !maps.Equal(s.Units, want) {
		t.Errorf("got %v %v, problem %q; want red %v", s.Result, s.Units, problem, want)
	}
}
