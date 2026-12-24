package golang

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.TestFileDiffer = Go{}

// The diff of two versions of a _test.go file (#1582): each function of
// either version, with its lines in the old one, by Shape's rule for "the
// same" (Q85) and with the directives in it. What is next to the functions
// is as TestFileEdit says, less the comments Go does not act on.
func TestTestFileDiff(t *testing.T) {
	const add = "// TestAdd adds.\nfunc TestAdd(t *testing.T) {\n\teq(t, add(2, 3), 5)\n}\n"
	const old = "package calc\n\nimport \"testing\"\n\n// limit is it.\nconst limit = 1\n\n" +
		"// eq checks.\nfunc eq(t *testing.T, a, b int) {\n\tif a != b {\n\t\tt.Error(a)\n\t}\n}\n\n" + add
	eq := lang.FuncChange{Name: "eq", From: 9, To: 13}
	test := lang.FuncChange{Name: "TestAdd", Test: true, From: 16, To: 18}
	as := func(f lang.FuncChange, c lang.Change) lang.FuncChange { f.Change = c; return f }
	same := []lang.FuncChange{test, eq}
	for _, c := range []struct {
		name, new string
		funcs     []lang.FuncChange
		decls     []string
	}{
		{"nothing", old, same, nil},
		{"a test's doc comment", strings.Replace(old, "// TestAdd adds.", "// TestAdd adds two numbers.", 1), same, nil},
		{"a comment in a test", strings.Replace(old, "\teq(t", "\t// five\n\teq(t", 1), same, nil},
		{"the format of a test", strings.Replace(old, "add(2, 3)", "add(2,\n\t\t3)", 1), same, nil},
		{"a helper's comment", strings.Replace(old, "// eq checks.", "// eq compares.", 1), same, nil},
		{"a const's comment", strings.Replace(old, "// limit is it.", "// limit is the limit.", 1), same, nil},
		{"a comment outside the declarations", strings.Replace(old, "package calc\n", "package calc\n\n// loose\n", 1), same, nil},
		{"a directive in a test's doc comment", strings.Replace(old, "// TestAdd adds.\n", "// TestAdd adds.\n//\n//go:noinline\n", 1), []lang.FuncChange{as(test, lang.Changed), eq}, nil},
		{"a directive in a helper's doc comment", strings.Replace(old, "// eq checks.\n", "// eq checks.\n//\n//go:noinline\n", 1), []lang.FuncChange{test, as(eq, lang.Changed)}, nil},
		{"a test changed", strings.Replace(old, " 5)", " 6)", 1), []lang.FuncChange{as(test, lang.Changed), eq}, nil},
		{"a test added", old + "func TestSub(t *testing.T) {}\n", []lang.FuncChange{test, {Name: "TestSub", Test: true, Change: lang.Added}, eq}, nil},
		{"a test deleted", strings.Replace(old, add, "", 1), []lang.FuncChange{as(test, lang.Deleted), eq}, nil},
		{"a helper changed", strings.Replace(old, "a != b", "a < b", 1), []lang.FuncChange{test, as(eq, lang.Changed)}, nil},
		{"a const changed", strings.Replace(old, "limit = 1", "limit = 2", 1), same, []string{"limit"}},
		{"the file deleted", "", []lang.FuncChange{as(test, lang.Deleted), as(eq, lang.Deleted)}, []string{"limit"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, err := Go{}.TestFileDiff([]byte(old), []byte(c.new))

			if err != nil || d.Whole || !slices.Equal(d.Funcs, c.funcs) || !slices.Equal(d.Decls, c.decls) {
				t.Errorf("got %+v (%v), want functions %+v and decls %v", d, err, c.funcs, c.decls)
			}
		})
	}
}

// A new file's tests are added, and nothing else in it is a change of the
// whole file (#1196).
func TestTestFileDiffOfANewFile(t *testing.T) {
	d, err := Go{}.TestFileDiff(nil, []byte("package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"))

	want := []lang.FuncChange{{Name: "TestAdd", Test: true, Change: lang.Added}}
	if err != nil || d.Whole || !slices.Equal(d.Funcs, want) {
		t.Errorf("got %+v (%v), want %+v", d, err, want)
	}
}

// A comment of no declaration is no difference when it goes, but for one Go
// acts on (#1582).
func TestTestFileDiffOfAFreeCommentRemoved(t *testing.T) {
	const new = "package calc\n\nfunc TestAdd() {}\n"
	for comment, whole := range map[string]bool{"// loose": false, "//go:build ignore": true} {
		d, err := Go{}.TestFileDiff([]byte(comment+"\n\n"+new), []byte(new))

		if err != nil || d.Whole != whole {
			t.Errorf("%s: got %+v (%v), want the whole file: %v", comment, d, err, whole)
		}
	}
}

// What runs without a test's call, how the file builds and lines that a
// directive remaps change each test (#1582).
func TestTestFileDiffOfTheWholeFile(t *testing.T) {
	const old = "package calc\n\nfunc init() {\n\tsetUp(1)\n}\n\nfunc ExampleAdd() {\n\tadd()\n\t// Output: 5\n}\n\nfunc TestAdd() {}\n"
	for name, new := range map[string]string{
		"init":                 strings.Replace(old, "setUp(1)", "setUp(2)", 1),
		"an example's output":  strings.Replace(old, "Output: 5", "Output: 6", 1),
		"a build constraint":   "//go:build ignore\n\n" + old,
		"a remapped line":      strings.Replace(old, "func TestAdd", "//line other.go:1\nfunc TestAdd", 1),
		"the package's clause": strings.Replace(old, "package calc", "package calc_test", 1),
	} {
		t.Run(name, func(t *testing.T) {
			d, err := Go{}.TestFileDiff([]byte(old), []byte(new))

			if err != nil || !d.Whole {
				t.Errorf("got %+v (%v), want the whole file", d, err)
			}
		})
	}
}

// Which test is which is unknown in a version that does not parse, or that
// names two tests the same: no diff (#1582). Go permits only init and _
// more than once.
func TestTestFileDiffErrors(t *testing.T) {
	const old = "package calc\n\nfunc TestAdd() {}\n"
	const twice = old + "func TestAdd() { f() }\n"
	for _, c := range []struct {
		name, old, new string
		fails          bool
	}{
		{"the old does not parse", "package calc\nfunc {", old, true},
		{"the new does not parse", old, "package calc\nfunc {", true},
		{"a test twice in the old", twice, old, true},
		{"a test twice in the new", old, twice, true},
		{"a blank function twice", old, old + "func _() {}\nfunc _() {}\n", false},
		{"init twice", old, old + "func init() {}\nfunc init() {}\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if d, err := (Go{}).TestFileDiff([]byte(c.old), []byte(c.new)); (err != nil) != c.fails {
				t.Errorf("got %+v and error %v, want an error: %v", d, err, c.fails)
			}
		})
	}
}
