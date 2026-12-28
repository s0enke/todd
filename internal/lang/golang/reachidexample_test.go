package golang

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The test files of a package with Examples: ExampleA in p and ExampleX in
// p_test, each with a helper of its own.
var exampleSrcs = map[string]string{
	"p/a_test.go": `package p

import (
	"fmt"
	"testing"
)

func sum() int { return 5 }

func other() int { return 7 }

func ExampleA() {
	// prints
	fmt.Println(sum())
	// Output: 5
}

func Examplesmall() { _ = other() }

func TestA(t *testing.T) {}

func TestB(t *testing.T) { t.Log() }
`,
	"p/x_test.go": `package p_test

import "fmt"

func double() int { return 8 }

func ExampleX() {
	fmt.Println(double())
	// Output: 8
}
`,
}

// exampleEdit is exampleSrcs with old replaced by new in file.
func exampleEdit(t *testing.T, file, old, new string) map[string]string {
	t.Helper()
	after := maps.Clone(exampleSrcs)
	after[file] = strings.Replace(after[file], old, new, 1)
	if after[file] == exampleSrcs[file] {
		t.Fatalf("no %q in %s", old, file)
	}
	return after
}

// go test runs an Example with an output comment, so it can detect a mutant
// as a test does. It has an id of its own (#2132): its code, what it
// reaches, and its expected output. The ids of the other tests stay. go test
// does not run Examplesmall, so it has no id.
func TestReachTestIDsExample(t *testing.T) {
	all := []string{"TestA", "TestB", "ExampleA", "ExampleX"}
	// An Example of p_test hashes p's test code whole, as a test does.
	inP := []string{"ExampleA", "ExampleX"}
	for _, c := range []struct {
		name, file, old, new string
		changed              []string
	}{
		{"another comment", "p/a_test.go", "// prints", "// prints the sum", nil},
		{"the expected output", "p/a_test.go", "// Output: 5", "// Output: 6", inP},
		{"the output comment goes", "p/a_test.go", "\t// Output: 5\n", "", inP},
		{"the body", "p/a_test.go", "Println(sum())", "Println(5)", inP},
		{"a helper that it reaches", "p/a_test.go", "return 5", "return 2 + 3", inP},
		{"a helper that it does not reach", "p/a_test.go", "return 7", "return 9", []string{"ExampleX"}},
		{"the expected output in p_test", "p/x_test.go", "// Output: 8", "// Output: 9", []string{"ExampleX"}},
		{"a helper that it reaches in p_test", "p/x_test.go", "return 8", "return 2 * 4", []string{"ExampleX"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			after := exampleEdit(t, c.file, c.old, c.new)
			reachChanged(t, reachIDs(t, exampleSrcs, testIDFixture), reachIDs(t, after, testIDFixture), all, c.changed)
		})
	}
}

// A new test file with only a helper keeps the id of an Example of its clause
// (#2132). ExampleX of p_test hashes the test code of p whole, so it changes.
func TestReachTestIDsExampleKeepsItsIDBesideANewFile(t *testing.T) {
	after := maps.Clone(exampleSrcs)
	after["p/b_test.go"] = "package p\n\nfunc unused() int { return 1 }\n"

	reachChanged(t, reachIDs(t, exampleSrcs, testIDFixture), reachIDs(t, after, testIDFixture),
		[]string{"TestA", "TestB", "ExampleA", "ExampleX"}, []string{"ExampleX"})
}

// A package with only Examples has ids too (#2132).
func TestReachTestIDsOnlyExamples(t *testing.T) {
	src := "package p\n\nfunc sum() int { return 5 }\n\nfunc ExampleA() {\n\tprintln(sum())\n\t// Output: 5\n}\n"
	was := reachIDs(t, map[string]string{"p/a_test.go": src}, testIDFixture)
	is := reachIDs(t, map[string]string{"p/a_test.go": strings.Replace(src, "return 5", "return 6", 1)}, testIDFixture)

	reachChanged(t, was, is, []string{"ExampleA"}, []string{"ExampleA"})
}

// p and p_test can each declare an Example of the same name. go test runs
// both, so an edit of either changes the one id, and the id is the same in
// each run (#2132). TestIDs does the same.
func TestTestIDsOneNameInBothClauses(t *testing.T) {
	srcs := func(p, x string) map[string]string {
		return map[string]string{
			"p/a_test.go": "package p\n\nfunc ExampleA() {\n\tprintln()\n\t// Output: " + p + "\n}\n",
			"p/x_test.go": "package p_test\n\nfunc ExampleA() {\n\tprint()\n\t// Output: " + x + "\n}\n",
		}
	}
	for name, ids := range map[string]func(map[string]string) map[string]string{
		"by reach": func(srcs map[string]string) map[string]string { return reachIDs(t, srcs, testIDFixture) },
		"whole": func(srcs map[string]string) map[string]string {
			return Go{}.TestIDs([]lang.Shape{shape(t, srcs["p/a_test.go"]), shape(t, srcs["p/x_test.go"])}, nil)
		},
	} {
		t.Run(name, func(t *testing.T) {
			was := ids(srcs("5", "8"))
			for range 20 {
				if is := ids(srcs("5", "8")); !maps.Equal(is, was) {
					t.Fatalf("ids %v, then %v", was, is)
				}
			}
			reachChanged(t, was, ids(srcs("6", "8")), []string{"ExampleA"}, []string{"ExampleA"})
			reachChanged(t, was, ids(srcs("5", "9")), []string{"ExampleA"}, []string{"ExampleA"})
		})
	}
}

// A file that the build leaves out can have another package clause and a test
// of the same name. An edit of the test that runs changes the id, whatever the
// other clause is called (#2013).
func TestReachTestIDsOneNameInAnotherClause(t *testing.T) {
	for _, other := range []string{"a", "z"} {
		srcs := map[string]string{
			"p/a_test.go": "package p\n\nfunc TestA() {}\n",
			"p/b_test.go": "//go:build ignore\n\npackage " + other + "\n\nfunc TestA() {}\n",
		}
		after := maps.Clone(srcs)
		after["p/a_test.go"] = "package p\n\nfunc TestA() { print() }\n"

		reachChanged(t, reachIDs(t, srcs, testIDFixture), reachIDs(t, after, testIDFixture), []string{"TestA"}, []string{"TestA"})
	}
}

// With the ids of the whole package (TestIDs) an Example has its own id too,
// and an edit of it keeps the ids of the other tests (#2132).
func TestTestIDsExample(t *testing.T) {
	file := "p/a_test.go"
	after := exampleEdit(t, file, "// Output: 5", "// Output: 6")

	reachChanged(t, testIDs(t, []string{exampleSrcs[file]}, testIDFixture), testIDs(t, []string{after[file]}, testIDFixture),
		[]string{"TestA", "TestB", "ExampleA"}, []string{"ExampleA"})
}

// A package without an Example keeps the ids that it had before Examples
// had one (#2132), so that its stored answers stay.
func TestReachTestIDsWithoutExample(t *testing.T) {
	ids := reachIDs(t, reachSrcs, testIDFixture)
	var got []string
	for _, name := range slices.Sorted(maps.Keys(ids)) {
		got = append(got, name+"="+ids[name])
	}
	want := []string{
		"TestA=978868da077cd93e99a5630c609725821876e17cf2f9472eeaac5f74f593b1fc",
		"TestB=e2d0da469330d973a177f6eeb6026b032615217c821d1c09eb87ae0322a28c49",
		"TestC=f113ce64c670c646553aa95d0470c55d14c59418fcd68fbb48ca540f9ebeaa85",
		"TestD=53c182dcfb4df0cf4351b1159abb1da5f14106c89982799f2dcbea1c84b5f552",
		"TestX=dabaa7fce3994d332f6a68f6b239a549e1bb504e3f1e57780c1f807305a18130",
	}
	if !slices.Equal(got, want) {
		t.Errorf("ids %q, want %q", got, want)
	}
}
