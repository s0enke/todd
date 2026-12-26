package golang

import (
	"maps"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A package's test files: TestA reaches shared through viaA, TestB its own
// file's helper and import, TestC a generic helper and a named import,
// TestD nothing; TestX in p_test calls a helper of export_test.go.
var reachSrcs = map[string]string{
	"p/a_test.go": `package p

import (
	"testing"
	x "fmt"
)

var n = 1

var hooks = []func() int{viaHook}

type table struct{ name string }

type namer interface{ Name() string }

func (table) Name() string { return "t" }

func init() { n = initN() }

func TestMain(m *testing.M) { m.Run() }

func viaHook() int { return 3 }

func initN() int { return 7 }

func shared() int { return 1 }

func viaA() int {
	if n > 9 {
		return viaA()
	}
	return shared()
}

func gen[T any](v T) T { return v }

func TestA(t *testing.T) { _ = viaA() + len(namer(table{}).Name()) }

func TestC(t *testing.T) { _ = gen(1); _ = x.Sprint() }

func TestD(t *testing.T) {}
`,
	"p/b_test.go": `package p

import (
	"strings"
	"testing"
)

func helperB() string { return strings.Repeat("b", 2) }

func TestB(t *testing.T) { _ = helperB() }
`,
	"p/export_test.go": `package p

func Exported() int { return 1 }
`,
	"p/x_test.go": `package p_test

import (
	"testing"

	"p"
)

func TestX(t *testing.T) { _ = p.Exported() }
`,
}

// A test file that names a function by //go:linkname: what reaches it is
// not in the code (#699), so every test reaches all test code.
const reachLinkname = `package p

import _ "unsafe"

//go:linkname now time.now
func now() int64
`

func reachIDs(t *testing.T, srcs map[string]string, testOnly string) map[string]string {
	t.Helper()
	ids, ok := Go{}.ReachTestIDs(srcs, []lang.Shape{shape(t, testOnly)})
	if !ok {
		t.Fatalf("not ok for %v", srcs)
	}
	return ids
}

// A test's id hashes only the test code it reaches (#699): its helpers,
// transitively, and the named imports they use. Every id hashes what Go
// runs or reaches without a call by name: the skeleton, blank and dot
// imports, init, TestMain, what package vars reach, and the test-only
// packages (Q93). A method follows its receiver type (#1055,
// TestReachTestIDsMethod). A test of p_test hashes p's test code whole.
func TestReachTestIDs(t *testing.T) {
	with := func(old, new string) func(map[string]string) {
		return func(srcs map[string]string) {
			for path, src := range srcs {
				if strings.Contains(src, old) {
					srcs[path] = strings.Replace(src, old, new, 1)
					return
				}
			}
			t.Fatalf("no file has %q", old)
		}
	}
	linked := func(srcs map[string]string) { srcs["p/link_test.go"] = reachLinkname }
	all := []string{"TestA", "TestB", "TestC", "TestD", "TestX"}
	for _, c := range []struct {
		name     string
		base     func(map[string]string)
		edit     func(map[string]string)
		testOnly string
		changed  []string
	}{
		{"a comment or format change keeps every id", nil, with("func shared() int { return 1 }", "// shared.\nfunc shared() int {\n\treturn 1\n}"), testIDFixture, nil},
		{"a helper changes the tests that reach it, transitively", nil, with("return 1 }\n\nfunc viaA", "return 2 }\n\nfunc viaA"), testIDFixture, []string{"TestA", "TestX"}},
		{"a generic helper changes the tests that reach it", nil, with("{ return v }", "{ return *new(T) }"), testIDFixture, []string{"TestC", "TestX"}},
		{"a named import changes the tests that use it", nil, with(`x "fmt"`, `x "log"`), testIDFixture, []string{"TestC", "TestX"}},
		{"deleting a test keeps the other ids", nil, with("\n\nfunc TestD(t *testing.T) {}", ""), testIDFixture, []string{"TestD", "TestX"}},
		{"deleting a test file with its helper and import keeps the other ids", nil, func(srcs map[string]string) { delete(srcs, "p/b_test.go") }, testIDFixture, []string{"TestB", "TestX"}},
		{"a changed test changes its own id", nil, with("TestD(t *testing.T) {}", "TestD(t *testing.T) { t.Skip() }"), testIDFixture, []string{"TestD", "TestX"}},
		{"an export_test.go helper changes the p_test tests", nil, with("Exported() int { return 1 }", "Exported() int { return 2 }"), testIDFixture, []string{"TestX"}},
		{"a changed init changes every id", nil, with("n = initN()", "n = initN() + 1"), testIDFixture, all},
		{"a helper init reaches changes every id", nil, with("return 7", "return 8"), testIDFixture, all},
		{"a changed TestMain changes every id", nil, with("{ m.Run() }", "{ n = 4; m.Run() }"), testIDFixture, all},
		{"a changed method of a package var's type changes every id", with("var n = 1", "var n = 1\n\nvar zero table"), with(`return "t"`, `return "u"`), testIDFixture, all},
		{"a changed package var changes every id", nil, with("var n = 1", "var n = 5"), testIDFixture, all},
		{"a helper a package var reaches changes every id", nil, with("return 3", "return 6"), testIDFixture, all},
		{"a blank import changes every id", nil, with("x \"fmt\"\n", "x \"fmt\"\n\t_ \"os\"\n"), testIDFixture, all},
		{"a dot import changes every id", nil, with("x \"fmt\"\n", "x \"fmt\"\n\t. \"strings\"\n"), testIDFixture, all},
		{"a changed test-only package changes every id", nil, nil, strings.Replace(testIDFixture, "return 1", "return 2", 1), all},
		{"with a linkname every id hashes all test code", linked, with("return 1 }\n\nfunc viaA", "return 2 }\n\nfunc viaA"), testIDFixture, all},
	} {
		t.Run(c.name, func(t *testing.T) {
			base := maps.Clone(reachSrcs)
			if c.base != nil {
				c.base(base)
			}
			after := maps.Clone(base)
			if c.edit != nil {
				c.edit(after)
			}
			reachChanged(t, reachIDs(t, base, testIDFixture), reachIDs(t, after, c.testOnly), all, c.changed)
		})
	}
	if _, ok := (Go{}).ReachTestIDs(map[string]string{"p/a_test.go": "package p\n\nfunc {"}, nil); ok {
		t.Error("ok for a test file that does not parse, want not ok")
	}
}

// reachChanged fails t unless was has a distinct id for each of all and is
// differs from it in the ids of changed alone.
func reachChanged(t *testing.T, was, is map[string]string, all, changed []string) {
	t.Helper()
	distinct := map[string]bool{}
	for _, name := range all {
		if was[name] != "" {
			distinct[was[name]] = true
		}
	}
	if len(was) != len(all) || len(distinct) != len(all) {
		t.Fatalf("ids %v, want distinct ones for %v", was, all)
	}
	for name, id := range was {
		want := false
		for _, n := range changed {
			want = want || n == name
		}
		if (is[name] != id) != want {
			t.Errorf("%s: id %q, was %q, want changed %v", name, is[name], id, want)
		}
	}
}
