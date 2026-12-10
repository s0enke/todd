package main

import (
	"slices"
	"testing"
)

// A site around switched sites switches too, with theirs in its original
// (#1251): each shape the census found, and an outer that falls back for
// its own reason, whose inner site switches at the top.
func TestSwitchFileNested(t *testing.T) {
	mo := func(n int, s string) mutantOverlay { return mutantOverlay{n: n, overlay: []byte(s)} }
	unnameable := func(int, int) (string, string) { return "", "unnameable type" }
	for _, tc := range []struct {
		name     string
		orig     string
		mutants  []mutantOverlay
		typer    exprTyper
		switched string
		fbs      []fallback
	}{
		{
			"an expression around an expression",
			"package c\n\nfunc f(a, b, c, d int) bool { return a > b && c > d }\n",
			[]mutantOverlay{
				mo(1, "package c\n\nfunc f(a, b, c, d int) bool { return a >= b && c > d }\n"),
				mo(2, "package c\n\nfunc f(a, b, c, d int) bool { return a > b || c > d }\n"),
			},
			nil,
			"package c\n\nfunc f(a, b, c, d int) bool { return func() bool {\nswitch toddMutant {\ncase 2:\nreturn a > b || c > d\n}\nreturn func() bool {\nswitch toddMutant {\ncase 1:\nreturn a >= b\n}\nreturn a > b\n}() && c > d\n}() }\n",
			nil,
		},
		{
			"a statement around an expression",
			"package c\n\nfunc f(a, b int) { g(a > b) }\n",
			[]mutantOverlay{
				mo(1, "package c\n\nfunc f(a, b int) { _ = a > b }\n"),
				mo(2, "package c\n\nfunc f(a, b int) { g(a >= b) }\n"),
			},
			nil,
			"package c\n\nfunc f(a, b int) { if toddMutant == 1 {\n_ = a > b\n} else {\ng(func() bool {\nswitch toddMutant {\ncase 2:\nreturn a >= b\n}\nreturn a > b\n}())\n} }\n",
			nil,
		},
		{
			"a block around a statement",
			"package c\n\nfunc f() { a(); b() }\n",
			[]mutantOverlay{
				mo(1, "package c\n\nfunc f() { a() }\n"),
				mo(2, "package c\n\nfunc f() { a(); _ = 0 }\n"),
			},
			nil,
			"package c\n\nfunc f() {\nif toddMutant == 1 {\n a() \n} else {\n a(); if toddMutant == 2 {\n_ = 0\n} else {\nb()\n} \n}\n}\n",
			nil,
		},
		{
			"a clause around a statement",
			"package c\n\nfunc f(x int) { switch x { case 1: a(); b() } }\n",
			[]mutantOverlay{
				mo(1, "package c\n\nfunc f(x int) { switch x { case 1: a() } }\n"),
				mo(2, "package c\n\nfunc f(x int) { switch x { case 1: a(); _ = 0 } }\n"),
			},
			nil,
			"package c\n\nfunc f(x int) { switch x { case 1:\nif toddMutant == 1 {\n a()\n} else {\n a(); if toddMutant == 2 {\n_ = 0\n} else {\nb()\n}\n}\n } }\n",
			nil,
		},
		{
			"an outer that falls back leaves its inner site at the top",
			"package c\n\nfunc f(a, b int) int { return n(a > b) + 1 }\n",
			[]mutantOverlay{
				mo(1, "package c\n\nfunc f(a, b int) int { return n(a > b) - 1 }\n"),
				mo(2, "package c\n\nfunc f(a, b int) int { return n(a >= b) + 1 }\n"),
			},
			unnameable,
			"package c\n\nfunc f(a, b int) int { return n(func() bool {\nswitch toddMutant {\ncase 2:\nreturn a >= b\n}\nreturn a > b\n}()) + 1 }\n",
			[]fallback{{1, "unnameable type"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			switched, fbs := switchFileTyped([]byte(tc.orig), tc.mutants, tc.typer)
			if switched != tc.switched {
				t.Errorf("switched =\n%q\nwant\n%q", switched, tc.switched)
			}
			if !slices.Equal(fbs, tc.fbs) {
				t.Errorf("fbs = %v, want %v", fbs, tc.fbs)
			}
		})
	}
}

// keep keeps a site that holds another, and drops one that partly
// overlaps a kept site (#1251).
func TestKeepNested(t *testing.T) {
	outer, inner := &site{n: 1, kind: "expr", start: 0, end: 10}, &site{n: 2, kind: "expr", start: 2, end: 4}
	if kept, dropped := keep([]*site{outer, inner}); !slices.Equal(kept, []*site{outer, inner}) || dropped != nil {
		t.Errorf("holding: kept %v, dropped %v; want both kept", kept, dropped)
	}
	first, partial := &site{n: 1, kind: "expr", start: 0, end: 5}, &site{n: 2, kind: "expr", start: 3, end: 8}
	if kept, dropped := keep([]*site{first, partial}); !slices.Equal(kept, []*site{first}) || !slices.Equal(dropped, []*site{partial}) {
		t.Errorf("partial: kept %v, dropped %v; want the first kept, the partial dropped", kept, dropped)
	}
	small, before := &site{n: 1, kind: "expr", start: 3, end: 5}, &site{n: 2, kind: "expr", start: 0, end: 4}
	if kept, dropped := keep([]*site{small, before}); !slices.Equal(kept, []*site{small}) || !slices.Equal(dropped, []*site{before}) {
		t.Errorf("partial from before: kept %v, dropped %v; want the small one kept, the one before dropped", kept, dropped)
	}
}
