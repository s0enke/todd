package cycle

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const goCalc = `package calc

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func Sum(xs []int) int {
	s := 0
	for _, x := range xs {
		s += x
	}
	return s
}

func Double(xs []int) []int {
	f := func(x int) int {
		return x * 2
	}
	var out []int
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}
`

const phpCalc = `<?php

namespace App;

final class Calc
{
    public static function add(int $a, int $b): int
    {
        return $a + $b;
    }

    public static function sub(int $a, int $b): int { return 7; }
}
`

// The lines a diff removes from old and adds in new are git's, as
// `git diff --no-index --unified=0` gave them (#555): the PoC's cases, the
// over-implemented fixtures' extra branch in Go and PHP, and the cases that
// pin its steps. A last line without a newline differs from one with it.
func TestLineDiff(t *testing.T) {
	t.Parallel()
	edit := func(base string, pairs ...string) string {
		for i := 0; i < len(pairs); i += 2 {
			base = strings.Replace(base, pairs[i], pairs[i+1], 1)
		}
		return base
	}
	goSub := goCalc + "\nfunc Sub(a, b int) int { return 7 }\n"
	for _, c := range []struct {
		name, old, new  string
		removed, added []int
	}{
		{"duplicate return", goCalc, edit(goCalc, "\treturn x\n}", "\tif x == 0 {\n\t\treturn x\n\t}\n\treturn x\n}"), nil, []int{7, 8, 9}},
		{"changed if condition, body unchanged", goCalc, edit(goCalc, "if x < 0 {", "if x <= 0 {"), []int{4}, []int{4}},
		{"statement moved within a function", goCalc, edit(goCalc, "\ts := 0\n\tfor _, x := range xs {\n\t\ts += x\n\t}\n", "\tfor _, x := range xs {\n\t\ts := 0\n\t\ts += x\n\t}\n"), []int{11}, []int{12}},
		{"statement moved to another function", goCalc, edit(goCalc, "\ts := 0\n\tfor", "\tfor", "\tvar out []int\n", "\tvar out []int\n\ts := 0\n"), []int{11}, []int{22}},
		{"renamed function", goCalc, edit(goCalc, "func Abs(", "func Absolute("), []int{3}, []int{3}},
		{"gofmt only", goCalc, edit(goCalc, "\t\ts += x\n", "\t\ts+=x\n"), []int{13}, []int{13}},
		{"comment only", goCalc, edit(goCalc, "func Sum(", "// Sum adds xs.\nfunc Sum("), nil, []int{10}},
		{"lines inserted above", goCalc, edit(goCalc, "package calc\n", "package calc\n\nconst limit = 10\n"), nil, []int{3, 4}},
		{"changed closure body", goCalc, edit(goCalc, "return x * 2", "return x + x"), []int{20}, []int{20}},
		{"go extra branch", goSub, edit(goSub, "{ return 7 }", "{\n\tif a < 0 || b < 0 {\n\t\treturn 0\n\t}\n\treturn a - b\n}"), []int{29}, []int{29, 30, 31, 32, 33, 34}},
		{"php extra branch", phpCalc, edit(phpCalc, "int { return 7; }", "int\n    {\n        if ($a < 0 || $b < 0) {\n            return 0;\n        }\n        return $a - $b;\n    }"), []int{12}, []int{12, 13, 14, 15, 16, 17, 18}},
		{"a line changed, one added", "a\nb\nc\n", "a\nB\nc\nd\n", []int{2}, []int{2, 4}},
		{"a line added above a last line without newline", "a\nb", "x\na\nb", nil, []int{1}},
		{"a newline added at the end", "a\nb", "a\nb\n", []int{2}, []int{2}},
		{"both empty", "", "", nil, nil},
		{"the same line", "\n", "\n", nil, nil},
		{"to empty", "}", "", []int{1}, nil},
		{"two lines to empty", "\nb", "", []int{1, 2}, nil},
		{"from empty", "", "\n", nil, []int{1}},
		{"empty to a line", "", "a\n", nil, []int{1}},
		{"one line replaced", "c", "}\n", []int{1}, []int{1}},
		{"the last copy kept", "c\n}\n\n\n", "\n", []int{1, 2, 3}, nil},
		{"two blank lines to empty", "\n\n", "", []int{1, 2}, nil},
		{"slid up to face the removed line", "c\na\n", "a\na\n", []int{1}, []int{1}},
		{"slid in both files", "}\nc\n\n\n\n", "c\nb\na\n\n\n", []int{1, 3}, []int{2, 3}},
		{"added copies slid up", "c\n", "\nc\nc\n", nil, []int{1, 2}},
		{"slid down to the end", "\n}\n", "\n\n", []int{2}, []int{2}},
		{"a line added before, one removed after", "\na\n", "b\n\n", []int{2}, []int{1}},
		{"a line removed before, one added after", "a\n\n", "\n}\n", []int{1}, []int{2}},
		{"a change in the first line", "b\n\nb\nb\na\n", "\n}\n}\nb\n\na\n", []int{1, 4}, []int{2, 3, 5}},
		{"slid back up to the change it passed", "\nc\n\n\n}\n", "\n\n}\n}\n\n\n\n}\n", []int{2}, []int{2, 3, 4, 5}},
		{"kept facing the change", "\n}\n", "}\n}\n", []int{1}, []int{1}},
	} {
		removed, added := lineDiff(c.old, c.new)

		if r, a := marked(removed), marked(added); !slices.Equal(r, c.removed) || !slices.Equal(a, c.added) {
			t.Errorf("%s: removed %v, added %v; want %v, %v", c.name, r, a, c.removed, c.added)
		}
	}
}

// Up to 1000 edits, maxEdits, a diff finds the line old and new share;
// past it, every line counts as removed and added (#555).
func TestLineDiffPastMaxEdits(t *testing.T) {
	t.Parallel()
	file := func(prefix string, n int) string {
		var b strings.Builder
		b.WriteString("shared\n")
		for i := range n {
			fmt.Fprintf(&b, "%s%d\n", prefix, i)
		}
		return b.String()
	}
	from := func(first, last int) []int {
		var lines []int
		for n := first; n <= last; n++ {
			lines = append(lines, n)
		}
		return lines
	}
	for _, c := range []struct {
		name           string
		oldN, newN     int
		removed, added []int
	}{
		{"1000 edits", 500, 500, from(2, 501), from(2, 501)},
		{"1001 edits", 500, 501, from(1, 501), from(1, 502)},
	} {
		removed, added := lineDiff(file("old", c.oldN), file("new", c.newN))

		if r, a := marked(removed), marked(added); !slices.Equal(r, c.removed) || !slices.Equal(a, c.added) {
			t.Errorf("%s: removed %d..., added %d...; want %d..., %d...", c.name, r[:min(len(r), 3)], a[:min(len(a), 3)], c.removed[:3], c.added[:3])
		}
	}
}

// marked is the 1-based lines marks marks.
func marked(marks []bool) []int {
	var lines []int
	for i, m := range marks {
		if m {
			lines = append(lines, i+1)
		}
	}
	return lines
}
