package corpus

import (
	"slices"
	"testing"
)

// The pool is every change of the fixtures on the base, named by scenario
// and step: a bash step's chain gives one each, a commit step none, and a
// fixture on another base none.
func TestPool(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{
		"toy/fixtures/a.yaml":     "base: calc\nsteps:\n- file: x\n  write: one\n- {}\n- file: x\n  old: one\n  new: two\n",
		"toy/fixtures/red/b.yaml": "base: calc\nsteps:\n- file: y\n  append: y\n  more:\n    file: z\n    remove: true\n",
		"toy/fixtures/c.yaml":     "base: other\nsteps:\n- file: w\n  write: w\n",
	})

	pool, err := Pool(dir, "toy", "calc")

	var got []string
	for _, p := range pool {
		got = append(got, p.Name+": "+p.Change.File)
	}
	want := []string{"a step 1: x", "a step 3: x", "red/b step 1: y", "red/b step 1: z"}
	if !slices.Equal(got, want) || err != nil {
		t.Errorf("got %q, %v; want %q, no error", got, err, want)
	}
}

// A language without fixtures, or a fixture that cannot be read, is an
// error.
func TestPoolUnreadable(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{"toy/fixtures/a.yaml": "nosuchfield: 1\n"})

	for _, language := range []string{"toy", "go"} {
		if pool, err := Pool(dir, language, "calc"); err == nil {
			t.Errorf("%s: got %v, want an error", language, pool)
		}
	}
}

// An old/new change applies while its old text is in the tree once, a
// remove while its file is there; append and write always do.
func TestApplies(t *testing.T) {
	root := t.TempDir()
	put(t, root, map[string]string{"x": "one two two"})

	for _, c := range []struct {
		name string
		ch   Change
		want bool
	}{
		{"old text there", Change{File: "x", Old: "one", New: "1"}, true},
		{"old text gone", Change{File: "x", Old: "three", New: "3"}, false},
		{"old text twice", Change{File: "x", Old: "two", New: "2"}, false},
		{"old text, no file", Change{File: "y", Old: "one", New: "1"}, false},
		{"append", Change{File: "x", Append: "a"}, true},
		{"append, no file", Change{File: "y", Append: "a"}, true},
		{"write", Change{File: "x", Write: "w"}, true},
		{"write, no file", Change{File: "y", Write: "w"}, true},
		{"remove", Change{File: "x", Remove: true}, true},
		{"remove, no file", Change{File: "y", Remove: true}, false},
	} {
		if got := Applies(root, c.ch); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
