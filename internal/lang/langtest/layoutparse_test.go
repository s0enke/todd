package langtest

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// echoParser is toy as a lang.Parser, as PHP is: its Shape is answered
// only by its parse command, which echoes its stdin; ParseSources gives
// toy's Shape of each source.
type echoParser struct{ toy.Toy }

func (echoParser) Shape([]byte) (lang.Shape, error) {
	return lang.Shape{}, errors.New("parsed through the exec prefix only")
}

func (echoParser) ParseCommand() []string { return []string{"cat"} }

func (echoParser) ParseSources(stdout []byte) (map[string]lang.Parsed, error) {
	var sources map[string]string
	if err := json.Unmarshal(stdout, &sources); err != nil {
		return nil, err
	}
	parses := map[string]lang.Parsed{}
	for k, src := range sources {
		if s, err := (toy.Toy{}).Shape([]byte(src)); err == nil {
			parses[k] = lang.Parsed{Shape: s}
		}
	}
	return parses, nil
}

// failedParser is echoParser whose parse command fails.
type failedParser struct{ echoParser }

func (failedParser) ParseCommand() []string { return []string{"false"} }

// An adapter that parses through the exec prefix (lang.Parser) gives the
// layout fact by its parse command, run behind TODD_EXEC (#1648).
func TestCheckLayoutParses(t *testing.T) {
	inside := corpus.Change{File: "calc.toy", Old: "add() {\n", New: "add() {\n\t# sum\n"}
	for _, tc := range []struct {
		name   string
		l      lang.Language
		layout corpus.Layout
		err    string // in the error; "" none
	}{
		{"moved", echoParser{}, "moved", ""},
		{"not kept", echoParser{}, "kept", "s/step1: layout: moved, want kept"},
		{"the parse fails", failedParser{}, "moved", "s/step1: the shape before:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": calc, "calc_test.toy": calcTest}, Changes: []corpus.Change{inside}, Step: inside, Layout: tc.layout}

			err := r.Check(tc.l, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
