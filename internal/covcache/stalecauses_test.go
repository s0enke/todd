package covcache

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// StaleWith counts the run's entries by what made them stale (#1015): a
// changed function they ran, a change to their package dir, a changed
// test, an unseen file through its standing lines, a package run whole.
// An entry counts once, under its first cause, so the counts sum to the
// run's distinct entries.
func TestStaleByCause(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// README's line stands for calc.go's line 4, which TestAdd ran.
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{{File: "README", Line: 1}: {Lines: []lang.Line{{File: "calc.go", Line: 4}}}}, nil
	}
	sub := func(n *covermap.Tree) {
		n.Files["calc.go"] = "h2"
		n.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub2", From: 7, To: 10}
	}
	add := func(n *covermap.Tree) {
		n.Files["calc.go"] = "h2"
		n.Shapes["calc.go"].Funcs["Add"] = lang.Func{Body: "add2", From: 3, To: 5}
	}
	readme := func(n *covermap.Tree) { n.Files["README"] = "r2" }
	for _, c := range []struct {
		name   string
		change []func(*covermap.Tree)
		want   map[string]int
	}{
		{"nothing changed", nil, map[string]int{}},
		{"a function body", []func(*covermap.Tree){sub}, map[string]int{"by_func": 1}},
		{"the skeleton", []func(*covermap.Tree){func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Funcs: n.Shapes["calc.go"].Funcs}
		}}, map[string]int{"by_dir": 2}},
		{"a new method", []func(*covermap.Tree){func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"].Funcs["T.M"] = lang.Func{Body: "m1", From: 11, To: 12, Implicit: true}
		}}, map[string]int{"by_dir": 2}},
		{"a test's body", []func(*covermap.Tree){func(n *covermap.Tree) {
			n.Files["calc_test.go"] = "t2"
			n.Tests["calc_test.go"].Tests["TestAdd"] = "ta2"
		}}, map[string]int{"by_test": 1}},
		{"a new test", []func(*covermap.Tree){func(n *covermap.Tree) {
			n.Files["calc_test.go"] = "t2"
			n.Tests["calc_test.go"].Tests["TestMul"] = "tm1"
		}}, map[string]int{"by_test": 1}},
		{"a new package", []func(*covermap.Tree){func(n *covermap.Tree) {
			n.Files["mul/mul.go"] = "m1"
			n.Shapes["mul/mul.go"] = lang.Shape{Funcs: map[string]lang.Func{"Mul": {Body: "mul1", From: 3, To: 5}}}
		}}, map[string]int{"whole_pkgs": 1}},
		{"an unseen file", []func(*covermap.Tree){readme}, map[string]int{"by_unseen": 1}},
		{"an entry stale twice counts under its first cause", []func(*covermap.Tree){add, readme}, map[string]int{"by_func": 1}},
	} {
		t.Run(c.name, func(t *testing.T) {
			was := cached()
			was.Map.Unseen = []string{"README"}
			now := cached().Tree
			for _, f := range c.change {
				f(&now)
			}

			stale, by, all := staleness.StaleWith(was, now, root, standing, nil)

			if all || len(by) != len(c.want) {
				t.Fatalf("by %v, all %v; want %v", by, all, c.want)
			}
			for k, n := range c.want {
				if by[k] != n {
					t.Errorf("by %v; want %v", by, c.want)
				}
			}
			distinct, sum := map[lang.UnitID]bool{}, 0
			for _, u := range stale {
				distinct[lang.UnitID{u.Package, u.Test}] = true
			}
			for _, n := range by {
				sum += n
			}
			if sum != len(distinct) {
				t.Errorf("counts %v sum to %d; want the %d distinct entries of %v", by, sum, len(distinct), stale)
			}
		})
	}
}
