package golang

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

const testIDSrc = `package p

import "testing"

var n = 1

func Helper() int { return n }

func TestdataDir() string { return "testdata" }

type TestCase struct{}

func (TestCase) Name() {}

func TestMain(m *testing.M) { m.Run() }

func TestA(t *testing.T) { _ = Helper() + len(TestdataDir()) }

func TestB(t *testing.T) {}

func BenchmarkA(b *testing.B) {}

func FuzzA(f *testing.F) {}
`

// testIDSrc with other comments and formatting.
const testIDReformatted = `// Package p.
package p

import "testing"

var n = 1

// Helper helps.
func Helper() int {
	return n
}

func TestdataDir() string {
	return "testdata"
}

type TestCase struct{}

func (TestCase) Name() {}

func TestMain(m *testing.M) {
	m.Run()
}

func TestA(t *testing.T) {
	_ = Helper() + len(TestdataDir()) // the helpers
}

func TestB(t *testing.T) {
}

func BenchmarkA(b *testing.B) {
}

func FuzzA(f *testing.F) {
}
`

const testIDFixture = `package fixture

func F() int { return 1 }

func TestServer() {}
`

func testIDs(t *testing.T, pkg []string, testOnly string) map[string]string {
	t.Helper()
	var shapes []lang.Shape
	for _, src := range pkg {
		shapes = append(shapes, shape(t, src))
	}
	return Go{}.TestIDs(shapes, []lang.Shape{shape(t, testOnly)})
}

func TestTestIDs(t *testing.T) {
	was := testIDs(t, []string{testIDSrc}, testIDFixture)
	all := []string{"TestA", "TestB", "BenchmarkA", "FuzzA"}
	distinct := map[string]bool{}
	for _, name := range all {
		if was[name] != "" {
			distinct[was[name]] = true
		}
	}
	if len(was) != len(all) || len(distinct) != len(all) {
		t.Fatalf("ids %v, want distinct ones for %v", was, all)
	}
	edit := func(old, new string) []string { return []string{strings.Replace(testIDSrc, old, new, 1)} }
	for _, c := range []struct {
		name     string
		pkg      []string
		testOnly string
		changed  []string
	}{
		{"a comment or format change keeps every id", []string{testIDReformatted}, testIDFixture, nil},
		{"a changed helper changes every id", edit("return n", "return n + 1"), testIDFixture, all},
		{"a helper named like a test is no test", edit(`return "testdata"`, `return "data"`), testIDFixture, all},
		{"a method of a type named like a test is a helper", edit("Name() {}", "Name() { _ = n }"), testIDFixture, all},
		{"a changed TestMain changes every id", edit("{ m.Run() }", "{ n = 2; m.Run() }"), testIDFixture, all},
		{"a changed package var changes every id", edit("var n = 1", "var n = 2"), testIDFixture, all},
		{"a changed import changes every id", edit(`import "testing"`, "import (\n\t\"testing\"\n\t_ \"os\"\n)"), testIDFixture, all},
		{"another test file of the package is shared code", []string{testIDSrc, "package p\n\nfunc other() {}\n"}, testIDFixture, all},
		{"a changed test changes only its own id", edit("TestB(t *testing.T) {}", "TestB(t *testing.T) { t.Skip() }"), testIDFixture, []string{"TestB"}},
		{"a changed test-only package changes every id", []string{testIDSrc}, strings.Replace(testIDFixture, "return 1", "return 2", 1), all},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := testIDs(t, c.pkg, c.testOnly)
			if len(is) != len(was) {
				t.Fatalf("ids %v, want the tests of %v", is, was)
			}
			for name, id := range was {
				changed := false
				for _, n := range c.changed {
					changed = changed || n == name
				}
				if (is[name] != id) != changed {
					t.Errorf("%s: id %q, was %q, want changed %v", name, is[name], id, changed)
				}
			}
		})
	}
}
