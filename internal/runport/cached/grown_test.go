package cached

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// An old production file that only gained addable declarations, each old
// one kept (a function kept by its key: its body is compared on its own),
// changes no old test's run (#764, #720's rule for an old file): its
// package does not fall back, and only units that ran a changed body are
// stale. What runs with no call that names it, a method on an old type or
// a var, keeps the package-whole rule; so does an old declaration changed.
func TestGrownProductionFileDecls(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Addable: true}
	add := lang.Decl{Source: "func Add(a, b int) int { return a + b }", Addable: true, Func: "Add"}
	sub := lang.Decl{Source: "func Sub(a, b int) int { return a - b }", Addable: true, Func: "Sub"}
	typ := lang.Decl{Source: "type C struct{}", Addable: true, Type: "C"}
	str := lang.Decl{Source: "func (C) String() string { return \"c\" }", Addable: true, Receiver: "C", Func: "C.String"}
	old := []lang.Decl{clause, typ, add, sub, str}
	added := []lang.Decl{
		{Source: "type Rev string", Addable: true, Type: "Rev"},
		{Source: "func (Rev) File() {}", Addable: true, Receiver: "Rev", Func: "Rev.File"},
		{Source: "func Mul(a, b int) int { return a * b }", Addable: true, Func: "Mul"},
	}
	for _, c := range []struct {
		name     string
		decls    []lang.Decl
		addBody  bool // Add's body changed too
		stale    []string
		fallback []string
	}{
		{"a new type, its method and a new func", append(slices.Clone(old), added...), false, nil, nil},
		{"and an old func's body", append([]lang.Decl{clause, typ, {Source: "func Add(a, b int) int { return b + a }", Addable: true, Func: "Add"}, sub, str}, added...), true, []string{"TestAdd"}, nil},
		{"an old method's body", []lang.Decl{clause, typ, add, sub, {Source: "func (C) String() string { return \"C\" }", Addable: true, Receiver: "C", Func: "C.String"}}, false, nil, nil},
		{"a method on an old type", append(slices.Clone(old), lang.Decl{Source: "func (C) Len() int { return 0 }", Addable: true, Receiver: "C", Func: "C.Len"}), false, []string{"TestAdd", "TestSub"}, []string{"calc"}},
		{"a var with an initializer", append(slices.Clone(old), lang.Decl{Source: "var x = 1"}), false, []string{"TestAdd", "TestSub"}, []string{"calc"}},
		{"an old type changed", []lang.Decl{clause, {Source: "type C struct{ n int }", Addable: true, Type: "C"}, add, sub, str}, false, []string{"TestAdd", "TestSub"}, []string{"calc"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			was := keptOfCalc()
			was.Tree.Decls = map[string][]lang.Decl{"calc.go": old}
			now := keptOfCalc().Tree
			funcs := maps.Clone(now.Shapes["calc.go"].Funcs)
			funcs["Rev.File"] = lang.Func{Body: "f1", From: 11, To: 11, Implicit: true} // new: a method may run through an interface
			if c.addBody {
				funcs["Add"] = lang.Func{Body: "add2", From: 3, To: 5}
			}
			now.Files["calc.go"] = "h2"
			now.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Funcs: funcs}
			now.Decls = map[string][]lang.Decl{"calc.go": c.decls}

			stale, all := staleness.StaleThrough(was, now, "", nil)
			fallback := staleness.Fallback(was, now)

			var got []string
			for _, u := range stale {
				got = append(got, u.Test)
			}
			if all || !slices.Equal(got, c.stale) || !slices.Equal(fallback, c.fallback) {
				t.Errorf("stale %v (all: %v), fallback %v; want %v, %v", got, all, fallback, c.stale, c.fallback)
			}
		})
	}
}
