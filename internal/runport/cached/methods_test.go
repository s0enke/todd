package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A method on a type the same test file adds is added-only too (Q95,
// #674): no old test can reach it. A method on a type that existed, that
// another file declares or that an alias names re-runs the package whole.
func TestStaleAddedMethods(t *testing.T) {
	pkg := lang.Decl{Source: "package calc", Removable: true, Addable: true}
	imp := lang.Decl{Source: `"testing"`, Removable: true, Addable: true, Import: "testing"}
	old := []lang.Decl{pkg, imp, {Source: "type old struct{}", Removable: true, Addable: true, Type: "old"}}
	plus := func(ds ...lang.Decl) []lang.Decl { return append(slices.Clone(old), ds...) }
	fake := lang.Decl{Source: "type fake struct{}", Removable: true, Addable: true, Type: "fake"}
	value := lang.Decl{Source: "func (fake) Value() {}", Addable: true, Receiver: "fake"}
	pointer := lang.Decl{Source: "func (*fake) Pointer() {}", Addable: true, Receiver: "fake"}
	for _, c := range []struct {
		name  string
		now   []lang.Decl // calc_test.go's, with TestAdd changed and TestMore new; nil: unchanged
		fresh []lang.Decl // new_test.go's, new with TestNew; nil: none
		stale []string
	}{
		{name: "a new type with methods in a new file", fresh: []lang.Decl{pkg, fake, value, pointer}, stale: []string{"calc:TestNew"}},
		{name: "a new type with methods added to an old file", now: plus(fake, value, pointer), stale: []string{"calc:TestAdd", "calc:TestMore"}},
		{name: "a new type added to an old file", now: plus(fake), stale: []string{"calc:TestAdd", "calc:TestMore"}},
		{name: "a method on a type that existed", now: plus(lang.Decl{Source: "func (old) Value() {}", Addable: true, Receiver: "old"}), stale: []string{"calc:"}},
		{name: "a method on a new type another new file declares", now: plus(value), fresh: []lang.Decl{pkg, fake}, stale: []string{"calc:", "calc:TestNew"}},
		{name: "a method on an alias of a new type", now: plus(fake, lang.Decl{Source: "type alias = fake", Removable: true, Addable: true}, lang.Decl{Source: "func (alias) Value() {}", Receiver: "alias"}), stale: []string{"calc:"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			was := keptOfCalc()
			f := was.Tree.Tests["calc_test.go"]
			f.Decls = old
			was.Tree.Tests["calc_test.go"] = f
			now := keptOfCalc().Tree
			if c.now != nil {
				now.Files["calc_test.go"] = "t2"
				now.Tests["calc_test.go"] = covermap.TestFile{NonTests: "n2", Tests: map[string]string{"TestAdd": "ta2", "TestSub": "ts1", "TestMore": "tm"}, Decls: c.now}
			} else {
				g := now.Tests["calc_test.go"]
				g.Decls = old
				now.Tests["calc_test.go"] = g
			}
			if c.fresh != nil {
				now.Files["new_test.go"] = "n1"
				now.Tests["new_test.go"] = covermap.TestFile{NonTests: "nn", Tests: map[string]string{"TestNew": "tn"}, Decls: c.fresh}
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
