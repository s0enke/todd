package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A new production file in a package the map knows changes old code's
// behaviour only through what runs without a call that names it: a method
// on a type declared elsewhere (a method set: io.Copy's WriterTo), an
// init, a var (#720). Then its package counts as changed outside function
// bodies: every unit that ran its code is stale, and its importers fall
// back. New funcs and types, and methods on those, change nothing old.
// Its imports are ImportsChanged's question. Without declarations (an
// adapter that can't split them) it changes nothing, as before.
func TestNewProductionFileDecls(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Addable: true}
	for _, c := range []struct {
		name    string
		decls   []lang.Decl
		changed bool
	}{
		{"a method on an old type", []lang.Decl{clause, {Source: "func (C) String() string { return \"\" }", Receiver: "C"}}, true},
		{"an init", []lang.Decl{clause, {Source: "func init() {}"}}, true},
		{"a var", []lang.Decl{clause, {Source: "var x = 1"}}, true},
		{"no declarations", nil, false},
		{"new funcs, a new type and its method", []lang.Decl{
			clause,
			{Source: "func Mul(a, b int) int { return a * b }", Addable: true},
			{Source: "type T struct{}", Addable: true, Type: "T"},
			{Source: "func (T) M() {}", Addable: true, Receiver: "T"},
		}, false},
		{"an import too", []lang.Decl{clause, {Source: "import \"net/http\"", Addable: true, Import: "net/http"}, {Source: "func Mul(a, b int) int { return a * b }", Addable: true}}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			now := keptOfCalc().Tree
			now.Files["extra.go"] = "x1"
			now.Shapes["extra.go"] = lang.Shape{Skeleton: "s9"}
			now.Decls = map[string][]lang.Decl{"extra.go": c.decls}

			stale, all := staleness.StaleThrough(keptOfCalc(), now, "", nil)
			fallback := staleness.Fallback(keptOfCalc(), now)

			var got []string
			for _, u := range stale {
				got = append(got, u.Test)
			}
			want, wantFallback := []string(nil), []string(nil)
			if c.changed {
				want, wantFallback = []string{"TestAdd", "TestSub"}, []string{"calc"}
			}
			if all || !slices.Equal(got, want) || !slices.Equal(fallback, wantFallback) {
				t.Errorf("stale %v (all: %v), fallback %v; want %v, %v", got, all, fallback, want, wantFallback)
			}
		})
	}
}
