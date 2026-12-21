package cached

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A test file whose imports change is judged by its other declarations
// alone if the package's test binary imports the same packages as before
// (#731): the union of the imports of all its files, tests and production
// code. An import swap remaps only the changed tests then, with a helper
// added too; a swap to a path no file imported re-runs the package whole.
func TestStaleImportSwap(t *testing.T) {
	pkg := lang.Decl{Source: "package calc", Removable: true, Addable: true}
	imp := func(p string) lang.Decl {
		return lang.Decl{Source: `"` + p + `"`, Removable: true, Addable: true, Import: p}
	}
	helper := lang.Decl{Source: "func helper() {}", Removable: true, Addable: true}
	fake := lang.Decl{Source: "type fake struct{}", Removable: true, Addable: true}
	for _, c := range []struct {
		name  string
		now   []lang.Decl // calc_test.go's, which imported "os"
		prod  []lang.Decl // calc.go's now, if they change
		stale []string
	}{
		{"a path another file still imports for one it already imported", []lang.Decl{pkg, imp("strings"), helper}, nil, []string{"calc:TestAdd"}},
		{"the same swap and a fake added", []lang.Decl{pkg, imp("strings"), helper, fake}, nil, []string{"calc:TestAdd"}},
		{"a path no file imported", []lang.Decl{pkg, imp("time"), helper}, nil, []string{"calc:"}},
		// calc.go links a new path: the test file is judged as before, by
		// what the dir's test files imported (Q95)
		{"its path imported again while calc.go imports a new one", []lang.Decl{pkg, imp("os"), {Source: `o "os"`, Removable: true, Addable: true, Import: "os"}, helper}, []lang.Decl{imp("time")}, []string{"calc:TestAdd"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			was := keptOfCalc()
			was.Tree.Tests["calc_test.go"] = covermap.TestFile{NonTests: "n1", Tests: map[string]string{"TestAdd": "ta1", "TestSub": "ts1"}, Decls: []lang.Decl{pkg, imp("os"), helper}}
			was.Tree.Files["other_test.go"] = "o1"
			was.Tree.Tests["other_test.go"] = covermap.TestFile{NonTests: "o1", Tests: map[string]string{}, Decls: []lang.Decl{pkg, imp("os"), imp("strings")}}
			now := keptOfCalc().Tree
			now.Files["other_test.go"] = "o1"
			now.Tests["other_test.go"] = was.Tree.Tests["other_test.go"]
			now.Files["calc_test.go"] = "t2"
			now.Tests["calc_test.go"] = covermap.TestFile{NonTests: "n2", Tests: map[string]string{"TestAdd": "ta2", "TestSub": "ts1"}, Decls: c.now}
			if c.prod != nil {
				now.Decls = map[string][]lang.Decl{"calc.go": c.prod}
			}

			stale, all := staleness.StaleThrough(was, now, "", nil)

			var got []string
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			slices.Sort(got)
			if all || !slices.Equal(got, c.stale) {
				t.Errorf("got %v all=%v, want %v", got, all, c.stale)
			}
		})
	}
}

// A file's declarations without its imports keep the rest in order; none
// stay none (the adapter could not give them).
func TestWithoutImports(t *testing.T) {
	pkg := lang.Decl{Source: "package calc"}
	helper := lang.Decl{Source: "func helper() {}"}

	if got := staleness.WithoutImports([]lang.Decl{pkg, {Source: `"os"`, Import: "os"}, helper}); !slices.Equal(got, []lang.Decl{pkg, helper}) {
		t.Errorf("got %v, want package and helper", got)
	}
	if got := staleness.WithoutImports(nil); got != nil {
		t.Errorf("nil: got %v, want nil", got)
	}
}

// The paths a dir's test binary imports directly are those of all its
// files, tests and production code, and of no other dir's (#731).
func TestLinked(t *testing.T) {
	tree := covermap.Tree{
		Decls: map[string][]lang.Decl{"calc.go": {{Source: "package calc"}, {Source: `"os"`, Import: "os"}}},
		Tests: map[string]covermap.TestFile{
			"calc_test.go":    {Decls: []lang.Decl{{Source: "package calc"}, {Source: `"strings"`, Import: "strings"}}},
			"sub/sub_test.go": {Decls: []lang.Decl{{Source: `"time"`, Import: "time"}}},
		},
	}

	if got, want := staleness.Linked(tree, "."), map[string]bool{"os": true, "strings": true}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
