package corpus

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// put writes files under dir.
func put(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// The reader takes a corpus dir: the catalogue with its IDs sorted, a
// language's opt-outs, a fixture's path and its files on its base. A field
// the spec has no place for is an error, so a typo never passes as empty.
func TestRead(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, map[string]string{
		"catalogue.yaml":         "b:\n  intent: two\n  steps:\n    - {kind: edit, expect: deny, cause: untested-change, after: green}\nfoo/a:\n  intent: one\n  languages: [go]\n",
		"go/opt-out.yaml":        "b: not yet\n",
		"go/base/calc.yaml":      "files:\n  calc.go: base\n  go.mod: mod\n",
		"go/fixtures/foo/a.yaml": "base: calc\nfiles:\n  calc.go: own\n",
		"go/fixtures/typo.yaml":  "base: calc\nbsae: calc\n",
	})

	catalogue, ids, err := Catalogue(dir)
	optOut, err2 := OptOut(dir, "go")
	var fx Fixture
	err3 := ReadYAML(FixturePath(dir, "go", "foo/a"), &fx)
	files, err4 := Files(dir, "go", fx)
	typo := ReadYAML(FixturePath(dir, "go", "typo"), &Fixture{})
	_, missing := OptOut(dir, "rust")

	if err != nil || err2 != nil || err3 != nil || err4 != nil {
		t.Fatal(err, err2, err3, err4)
	}
	if !slices.Equal(ids, []string{"b", "foo/a"}) || catalogue["b"].Steps[0].Cause != "untested-change" || catalogue["foo/a"].Intent != "one" {
		t.Errorf("catalogue %v, ids %v", catalogue, ids)
	}
	if !maps.Equal(optOut, map[string]string{"b": "not yet"}) || !maps.Equal(files, map[string]string{"calc.go": "own", "go.mod": "mod"}) {
		t.Errorf("opt-out %v, files %v", optOut, files)
	}
	if typo == nil || !errors.Is(missing, fs.ErrNotExist) {
		t.Errorf("an unknown field: %v, no file: %v; want errors", typo, missing)
	}
}

// A scenario without languages applies to each; one with them only to
// those.
func TestAppliesTo(t *testing.T) {
	every, goOnly := Scenario{}, Scenario{Languages: []string{"go"}}
	if !every.AppliesTo("php") || !goOnly.AppliesTo("go") || goOnly.AppliesTo("php") {
		t.Errorf("every to php %v, go-only to go %v, to php %v", every.AppliesTo("php"), goOnly.AppliesTo("go"), goOnly.AppliesTo("php"))
	}
}

// A change gives the file's next content: written whole, appended (to
// nothing for a new file), or its old text, found once, replaced.
func TestApply(t *testing.T) {
	root := t.TempDir()
	put(t, root, map[string]string{"calc.go": "a + b\na + b\nx\n", "dir/f": ""})
	for _, tc := range []struct {
		name string
		ch   Change
		want string
		err  bool
	}{
		{"write", Change{File: "calc.go", Write: "new\n"}, "new\n", false},
		{"append", Change{File: "calc.go", Append: "y\n"}, "a + b\na + b\nx\ny\n", false},
		{"append to a new file", Change{File: "new.go", Append: "y\n"}, "y\n", false},
		{"old once", Change{File: "calc.go", Old: "x", New: "z"}, "a + b\na + b\nz\n", false},
		{"old twice", Change{File: "calc.go", Old: "a + b", New: "b + a"}, "", true},
		{"old not there", Change{File: "calc.go", Old: "q", New: "z"}, "", true},
		{"nothing to do", Change{File: "calc.go"}, "", true},
		{"a dir", Change{File: "dir", Write: "x"}, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Apply(root, tc.ch)

			if got != tc.want || (err != nil) != tc.err {
				t.Errorf("got %q, %v; want %q, an error %v", got, err, tc.want, tc.err)
			}
		})
	}
}
