package runner

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// flipper is toy with an interface-flip answer (#1054): its command prints a
// verdict JSON, and ParseFlips keeps the types proved not to flip.
type flipper struct{ toy.Toy }

func (flipper) FlipCommand(dir string, methods map[string][]string) *lang.Analysis {
	return &lang.Analysis{
		Files: map[string][]byte{".verdicts": []byte(`{"box":"noflip","pair":"flip"}`)},
		Argv:  []string{"sh", "-c", "cat .verdicts"},
	}
}

func (flipper) ParseFlips(stdout []byte) (map[string]bool, error) {
	var v map[string]string
	_ = json.Unmarshal(stdout, &v) // empty or broken output: no verdicts, no error
	out := map[string]bool{}
	for name, verdict := range v {
		if verdict == "noflip" {
			out[name] = true
		}
	}
	return out, nil
}

// Flip runs the adapter's answer in a copy of root with files set, its
// command's files written; a language without the answer has none.
func TestFlipRunsTheAnswer(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	c := ConfigFrom(nil)

	got, err := Flip(toddignore.VCS, flipper{}, c, root, nil)("pkg", map[string][]string{"box": {"Greet"}})

	if err != nil || !maps.Equal(got, map[string]bool{"box": true}) {
		t.Errorf("got %v (%v), want {box:true}", got, err)
	}
	if Flip(toddignore.VCS, toy.Toy{}, c, root, nil) != nil {
		t.Error("toy has no flip answer, want no flip func")
	}
}

// flipperbad is flipper whose command cannot start.
type flipperbad struct{ flipper }

func (flipperbad) FlipCommand(string, map[string][]string) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"todd-no-such-command"}}
}

// An answer that cannot be had is an error, not an empty answer: no copy of
// root, or a command that does not start (#1054).
func TestFlipFails(t *testing.T) {
	t.Parallel()
	c := ConfigFrom(nil)
	for name, run := range map[string]struct {
		l    lang.Language
		root string
	}{
		"no root":             {flipper{}, filepath.Join(t.TempDir(), "missing")},
		"command won't start": {flipperbad{}, t.TempDir()},
	} {
		if got, err := Flip(toddignore.VCS, run.l, c, run.root, nil)("pkg", map[string][]string{"box": {"Greet"}}); err == nil {
			t.Errorf("%s: got %v, want an error", name, got)
		}
	}
}
