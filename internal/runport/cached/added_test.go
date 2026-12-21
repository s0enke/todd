package cached

import (
	"path"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A test file that is new, or gained only addable code, re-runs only its
// new and changed tests (Q95): no old test runs that code. Code that may
// run for old tests, an import of a path no test file of the dir imported,
// a changed or gone declaration, a gone test, a file that does not parse,
// a cache or an adapter without declarations, and a new file in a dir the
// map has no package of re-run the package whole.
func TestStaleAddedOnly(t *testing.T) {
	pkg := lang.Decl{Source: "package calc", Removable: true, Addable: true}
	imp := lang.Decl{Source: `"testing"`, Removable: true, Addable: true, Import: "testing"}
	helper := lang.Decl{Source: "func helper() {}", Removable: true, Addable: true}
	old := []lang.Decl{pkg, imp, helper}
	plus := func(ds ...lang.Decl) []lang.Decl { return append(slices.Clone(old), ds...) }
	more := lang.Decl{Source: "func more() {}", Removable: true, Addable: true}
	fake := lang.Decl{Source: "type fake struct{}", Removable: true, Addable: true}
	n := lang.Decl{Source: "const n = 2", Removable: true, Addable: true}
	os := lang.Decl{Source: `"os"`, Removable: true, Addable: true, Import: "os"}
	for _, c := range []struct {
		name      string
		now       []lang.Decl // calc_test.go's, with TestAdd changed and TestMore new; nil: unchanged
		gone      bool        // calc_test.go lost TestSub too
		fresh     []lang.Decl // new_test.go's, new with TestNew; nil: none
		dir       string      // new_test.go's dir; "": the package's
		blank     bool        // new_test.go is new without declarations (the adapter can't tell)
		unparsed  bool        // new_test.go is new and does not parse
		cacheless bool        // the cache holds no declarations of calc_test.go
		sub       []lang.Decl // sub/sub_test.go's in the cache
		stale     []string
	}{
		{name: "a new file of tests, helpers, types, consts and used imports", fresh: []lang.Decl{pkg, imp, more, fake, n}, stale: []string{"calc:TestNew"}},
		{name: "a helper added", now: plus(more), stale: []string{"calc:TestAdd", "calc:TestMore"}},
		{name: "an import the file had added again", now: plus(lang.Decl{Source: `t "testing"`, Removable: true, Addable: true, Import: "testing"}), stale: []string{"calc:TestAdd", "calc:TestMore"}},
		{name: "an init added", now: plus(lang.Decl{Source: "func init() {}"}), stale: []string{"calc:"}},
		{name: "a TestMain added", now: plus(lang.Decl{Source: "func TestMain(m *testing.M) {}"}), stale: []string{"calc:"}},
		{name: "a var added", now: plus(lang.Decl{Source: "var v = 1"}), stale: []string{"calc:"}},
		{name: "a method added", now: plus(lang.Decl{Source: "func (fake) String() string { return \"\" }"}), stale: []string{"calc:"}},
		{name: "a blank import added", now: plus(lang.Decl{Source: `_ "embed"`, Import: "embed"}), stale: []string{"calc:"}},
		{name: "a directive added", now: plus(lang.Decl{Source: "//go:build unix"}), stale: []string{"calc:"}},
		{name: "a new file that imports a new path", fresh: []lang.Decl{pkg, os}, stale: []string{"calc:"}},
		{name: "a new file that imports a path only another dir's tests imported", fresh: []lang.Decl{pkg, os}, sub: []lang.Decl{{Source: "package sub", Removable: true, Addable: true}, os}, stale: []string{"calc:"}},
		{name: "a helper added, another changed", now: []lang.Decl{pkg, imp, {Source: "func helper() { _ = 1 }", Removable: true, Addable: true}, more}, stale: []string{"calc:"}},
		{name: "a helper added, another gone", now: []lang.Decl{pkg, imp, more}, stale: []string{"calc:"}},
		{name: "a helper added, a test gone", now: plus(more), gone: true, stale: []string{"calc:"}},
		{name: "a new file that does not parse", unparsed: true, stale: []string{"calc:"}},
		{name: "a new file the adapter can't split", blank: true, stale: []string{"calc:"}},
		{name: "a cache without declarations", now: []lang.Decl{pkg, helper, more}, cacheless: true, stale: []string{"calc:"}},
		{name: "a new file without imports, the cache without declarations", fresh: []lang.Decl{pkg, more}, cacheless: true, stale: []string{"calc:TestNew"}},
		{name: "a new file in a dir the map has no package of", fresh: []lang.Decl{pkg, more}, dir: "only", stale: []string{"calc:"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			was := keptOfCalc()
			f := was.Tree.Tests["calc_test.go"]
			if !c.cacheless {
				f.Decls = old
			}
			was.Tree.Tests["calc_test.go"] = f
			if c.sub != nil {
				was.Tree.Tests["sub/sub_test.go"] = covermap.TestFile{Decls: c.sub}
			}
			now := addedNow(c, old)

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

func addedNow(c struct {
	name      string
	now       []lang.Decl
	gone      bool
	fresh     []lang.Decl
	dir       string
	blank     bool
	unparsed  bool
	cacheless bool
	sub       []lang.Decl
	stale     []string
}, old []lang.Decl) covermap.Tree {
	now := keptOfCalc().Tree
	if c.now != nil {
		now.Files["calc_test.go"] = "t2"
		now.Tests["calc_test.go"] = covermap.TestFile{NonTests: "n2", Tests: map[string]string{"TestAdd": "ta2", "TestSub": "ts1", "TestMore": "tm"}, Decls: c.now}
		if c.gone {
			delete(now.Tests["calc_test.go"].Tests, "TestSub")
		}
	} else {
		g := now.Tests["calc_test.go"]
		g.Decls = old
		now.Tests["calc_test.go"] = g
	}
	fresh := path.Join(c.dir, "new_test.go")
	if c.fresh != nil || c.blank || c.unparsed {
		now.Files[fresh] = "n1"
	}
	if c.fresh != nil || c.blank {
		now.Tests[fresh] = covermap.TestFile{NonTests: "nn", Tests: map[string]string{"TestNew": "tn"}, Decls: c.fresh}
	}
	if c.sub != nil {
		now.Tests["sub/sub_test.go"] = covermap.TestFile{Decls: c.sub}
	}
	return now
}
