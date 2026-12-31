package runner

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// binds is toy whose command for the bindings is ask. The path of its one
// binding is what the command printed, also if that is nothing.
type binds struct {
	toy.Toy
	ask lang.Analysis
}

func (b binds) BindingsCommand() *lang.Analysis { return &b.ask }

func (binds) ParseBindings(stdout []byte) (lang.Bindings, error) {
	if string(stdout) == "null\n" {
		return nil, errors.New("no bindings")
	}
	return bound(string(stdout)), nil
}

func bound(path string) lang.Bindings {
	return lang.Bindings{"calc.toy": {"add": {{Name: "x.F", Path: path}}}}
}

// Bindings asks the adapter in a copy of root with files set. The directory
// of the helper holds nothing of the project there, and root stays as it was
// (#2231).
func TestBindingsOfATreeWithAnEdit(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "old\n")
	fixture.WriteFile(t, filepath.Join(root, "helper/planted"), "x\n")
	l := binds{ask: lang.Analysis{Fresh: "helper", Files: map[string][]byte{"helper/own": []byte("own\n")}, Argv: []string{"sh", "-c", "cat calc.toy helper/*"}}}

	got, err := Bindings(cached.Files{}, git.Adapter{}, l, ConfigFrom(nil), root, map[string]string{"calc.toy": "edited\n"})

	if want := bound("edited\nown\n"); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
	holds(t, filepath.Join(root, "calc.toy"), "old\n")
	holds(t, filepath.Join(root, "helper/planted"), "x\n")
}

// An adapter that knows no bindings gives none, and that is no error (#2231).
func TestBindingsOfAnAdapterWithoutThem(t *testing.T) {
	t.Parallel()
	if got, err := Bindings(cached.Files{}, git.Adapter{}, toy.Toy{}, ConfigFrom(nil), t.TempDir(), nil); got != nil || err != nil {
		t.Errorf("got %v (%v), want none and no error", got, err)
	}
}

// Without an answer of the helper there is an error and no bindings, whatever
// the command printed (#2231).
func TestBindingsWithoutAnAnswer(t *testing.T) {
	t.Parallel()
	limit := ConfigFrom(nil)
	limit.After = fireNow // the limit fires at once
	for _, tc := range []struct {
		name string
		c    Config
		root string
		ask  lang.Analysis
	}{
		{"no copy of the tree", ConfigFrom(nil), filepath.Join(t.TempDir(), "none"), lang.Analysis{Argv: []string{"echo", "m/x"}}},
		{"no fresh directory", ConfigFrom(nil), t.TempDir(), lang.Analysis{Fresh: "\x00", Argv: []string{"echo", "m/x"}}},
		{"a file that cannot be written", ConfigFrom(nil), t.TempDir(), lang.Analysis{Files: map[string][]byte{"\x00": nil}, Argv: []string{"echo", "m/x"}}},
		{"a command that cannot start", ConfigFrom(nil), t.TempDir(), lang.Analysis{Argv: []string{"todd-no-such-command"}}},
		{"a command that fails", ConfigFrom(nil), t.TempDir(), lang.Analysis{Argv: []string{"sh", "-c", "echo m/x; exit 1"}}},
		{"a command that times out", limit, t.TempDir(), lang.Analysis{Argv: []string{"sleep", "60"}}},
		{"output that is no answer", ConfigFrom(nil), t.TempDir(), lang.Analysis{Argv: []string{"echo", "null"}}},
	} {
		if got, err := Bindings(cached.Files{}, git.Adapter{}, binds{ask: tc.ask}, tc.c, tc.root, nil); got != nil || err == nil {
			t.Errorf("%s: got %v (%v), want only an error", tc.name, got, err)
		}
	}
}

// A fresh path under a link is an UnderLinkError, and what lies behind the
// link stays (#1481).
func TestBindingsRemovesNothingUnderALink(t *testing.T) {
	t.Parallel()
	root, outside := setDir(t)
	linkAt(t, filepath.Join(root, "helper"), outside)

	_, err := Bindings(cached.Files{}, git.Adapter{}, binds{ask: lang.Analysis{Fresh: "helper/x", Argv: []string{"echo", "m/x"}}}, ConfigFrom(nil), root, nil)

	if !errors.Is(err, UnderLinkError{File: "helper/x", Link: "helper"}) {
		t.Errorf("got %v, want helper/x under the link helper", err)
	}
	holds(t, filepath.Join(outside, "x"), "now\n")
}
