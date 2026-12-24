package toy

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The diff of two versions of a toy test file (#1582): each function of
// either version, with its lines in the old one, by Shape's rule for "the
// same" (Q85). What is next to the functions is as TestFileEdit says.
func TestTestFileDiff(t *testing.T) {
	const add = "test_add() {\n\teq \"$(add 2 3)\" 5\n}\n"
	const old = ". ./calc.toy\neq() {\n\t[ \"$1\" = \"$2\" ]\n}\nslack=0\n" + add
	eq := lang.FuncChange{Name: "eq", From: 2, To: 4}
	test := lang.FuncChange{Name: "test_add", Test: true, From: 6, To: 8}
	as := func(f lang.FuncChange, c lang.Change) lang.FuncChange { f.Change = c; return f }
	sub := lang.FuncChange{Name: "test_sub", Test: true, Change: lang.Added}
	for _, c := range []struct {
		name, new string
		funcs     []lang.FuncChange
		decls     []string
	}{
		{"nothing", old, []lang.FuncChange{eq, test}, nil},
		{"a comment in a test", strings.Replace(old, "\teq ", "\t# five\n\teq ", 1), []lang.FuncChange{eq, test}, nil},
		{"a comment in a helper", strings.Replace(old, "eq() {\n", "eq() {\n\t# both\n", 1), []lang.FuncChange{eq, test}, nil},
		{"a blank line and a comment between functions", strings.Replace(old, "slack", "\n# loose\nslack", 1), []lang.FuncChange{eq, test}, nil},
		{"a test changed", strings.Replace(old, " 5", " 6", 1), []lang.FuncChange{eq, as(test, lang.Changed)}, nil},
		{"a test added", old + "test_sub() {\n\t:\n}\n", []lang.FuncChange{eq, test, sub}, nil},
		{"a test deleted", strings.Replace(old, add, "", 1), []lang.FuncChange{eq, as(test, lang.Deleted)}, nil},
		{"a helper changed", strings.Replace(old, " = ", " != ", 1), []lang.FuncChange{as(eq, lang.Changed), test}, nil},
		{"a variable changed", strings.Replace(old, "slack=0", "slack=1", 1), []lang.FuncChange{eq, test}, []string{"slack"}},
		{"the file deleted", "", []lang.FuncChange{as(eq, lang.Deleted), as(test, lang.Deleted)}, []string{"slack"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, err := Toy{}.TestFileDiff([]byte(old), []byte(c.new))

			if err != nil || d.Whole || !slices.Equal(d.Funcs, c.funcs) || !slices.Equal(d.Decls, c.decls) {
				t.Errorf("got %+v (%v), want functions %+v and decls %v", d, err, c.funcs, c.decls)
			}
		})
	}
}

// A line toy's runner or its listing acts on, and a command outside the
// functions, change each test (#1582).
func TestTestFileDiffOfTheWholeFile(t *testing.T) {
	const old = ". ./calc.toy\ntest_add() {\n\t:\n}\n"
	for name, new := range map[string]string{
		"a directive outside a test": "#toy:build ignore\n" + old,
		"a directive in a test":      strings.Replace(old, "\t:\n", "#toy:testing\n\t:\n", 1),
		"a command":                  old + "echo hi\n",
	} {
		t.Run(name, func(t *testing.T) {
			d, err := Toy{}.TestFileDiff([]byte(old), []byte(new))

			if err != nil || !d.Whole {
				t.Errorf("got %+v (%v), want the whole file", d, err)
			}
		})
	}
}

// Which test is which is unknown in a version that does not parse, or that
// names two tests the same: no diff (#1582). bash runs the last function of
// a name, so a helper may repeat one.
func TestTestFileDiffErrors(t *testing.T) {
	const old = "test_add() {\n\t:\n}\n"
	const twice = old + "test_add() {\n\tfalse\n}\n"
	for _, c := range []struct {
		name, old, new string
		fails          bool
	}{
		{"the old does not parse", "test_add() {\n", old, true},
		{"the new does not parse", old, "test_add() {\n", true},
		{"a test twice in the old", twice, old, true},
		{"a test twice in the new", old, twice, true},
		{"a helper twice", old, old + "eq() {\n\t:\n}\neq() {\n\tfalse\n}\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if d, err := (Toy{}).TestFileDiff([]byte(c.old), []byte(c.new)); (err != nil) != c.fails {
				t.Errorf("got %+v and error %v, want an error: %v", d, err, c.fails)
			}
		})
	}
}
