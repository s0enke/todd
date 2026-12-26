package golang

import (
	"strings"
	"testing"
)

// Test types with methods: fake is reached by name, through a helper,
// through a field, through an alias; box is generic; a package var's
// initializer reaches early, a const has kind; Prod is no test type.
const reachMethodSrc = `package p

import "testing"

type fake struct{ next *fake }

func (f *fake) Name() string { return label() }

func label() string { return "f" }

func newFake() *fake { return &fake{} }

type outer struct{ in fake }

type same = fake

type box[T any] struct{ v T }

func (b box[T]) get() T { return b.v }

type early struct{}

func (early) Run() int { return 1 }

func start() any { return early{} }

var started = start()

type kind int

func (kind) String() string { return "k" }

const first kind = 1

func (*Prod) Peek() int { return 2 }

func TestNamed(t *testing.T) { _ = fake{} }

func TestHelper(t *testing.T) { _ = newFake() }

func TestField(t *testing.T) { _ = outer{} }

func TestAlias(t *testing.T) { _ = same{} }

func TestBox(t *testing.T) { _ = box[int]{} }

func TestNone(t *testing.T) {}
`

// A method enters only the ids of the tests that reach its receiver type
// (#1055), with what the method uses. A method on a type that something
// before every test uses, or on a type no test file declares, enters every
// id.
func TestReachTestIDsMethod(t *testing.T) {
	all := []string{"TestNamed", "TestHelper", "TestField", "TestAlias", "TestBox", "TestNone"}
	fakes := []string{"TestNamed", "TestHelper", "TestField", "TestAlias"}
	was := reachIDs(t, map[string]string{"p/a_test.go": reachMethodSrc}, testIDFixture)
	for _, c := range []struct {
		name, old, new string
		changed        []string
	}{
		{"a changed method", "return label()", "return label() + label()", fakes},
		{"an added method", "func label()", "func (*fake) Planned() {}\n\nfunc label()", fakes},
		{"a method added through an alias", "func label()", "func (same) Planned() {}\n\nfunc label()", fakes},
		{"a helper the method uses", `return "f"`, `return "g"`, fakes},
		{"a generic type's method", "return b.v", "return *new(T)", []string{"TestBox"}},
		{"a method on a type a package var's initializer reaches", "return 1", "return 3", all},
		{"a method on a const's type", `return "k"`, `return "l"`, all},
		{"a method on a type no test file declares", "return 2", "return 3", all},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(reachMethodSrc, c.old) {
				t.Fatalf("no %q in the source", c.old)
			}
			after := map[string]string{"p/a_test.go": strings.Replace(reachMethodSrc, c.old, c.new, 1)}
			reachChanged(t, was, reachIDs(t, after, testIDFixture), all, c.changed)
		})
	}
}

// A function that two test files declare, for two build constraints, has both
// declarations in the ids of the tests that reach it (#1055), with what they
// use; port is a var in one file and a function in the other.
func TestReachTestIDsTwoDeclarations(t *testing.T) {
	srcs := func(first, second string) map[string]string {
		return map[string]string{
			"p/a_linux_test.go": `package p

import "testing"

type linux struct{}

func (linux) Name() string { return "` + first + `" }

var port = 1

func TestOS(t *testing.T) { _ = linux{} }

func TestPath(t *testing.T) { _ = "/" }

func TestNone(t *testing.T) {}
`,
			"p/a_windows_test.go": `package p

import "testing"

type windows struct{}

func (windows) Name() string { return "` + second + `" }

func port() int { return 2 }

func TestOS(t *testing.T) { _ = windows{} }

func TestPath(t *testing.T) { _ = "\\" }
`,
		}
	}
	all := []string{"TestOS", "TestPath", "TestNone"}
	was := reachIDs(t, srcs("l", "w"), testIDFixture)
	reachChanged(t, was, reachIDs(t, srcs("changed", "w"), testIDFixture), all, []string{"TestOS"})
	reachChanged(t, was, reachIDs(t, srcs("l", "changed"), testIDFixture), all, []string{"TestOS"})
}

// A method stays in every id when the clause declares its receiver's name, or
// a name the receiver is an alias of, more than once (#1055): the type check
// knows the first declaration only.
func TestReachTestIDsReceiverDeclaredTwice(t *testing.T) {
	srcs := func(str, name, run string) map[string]string {
		return map[string]string{
			"p/a_darwin_test.go": `package p

type darwinValue struct{}

type platform = darwinValue

type both struct{}
`,
			"p/b_linux_test.go": `package p

type linuxValue struct{}

type platform = linuxValue

type both struct{ n int }
`,
			"p/c_test.go": `package p

import "testing"

type via = platform

func (platform) String() string { return "` + str + `" }

func (via) Name() string { return "` + name + `" }

func (both) Run() string { return "` + run + `" }

func TestLinux(t *testing.T) { _ = linuxValue{} }

func TestNone(t *testing.T) {}
`,
		}
	}
	all := []string{"TestLinux", "TestNone"}
	was := reachIDs(t, srcs("s", "n", "r"), testIDFixture)
	for name, after := range map[string]map[string]string{
		"an alias":             srcs("changed", "n", "r"),
		"an alias of an alias": srcs("s", "changed", "r"),
		"a type":               srcs("s", "n", "changed"),
	} {
		t.Run(name, func(t *testing.T) {
			reachChanged(t, was, reachIDs(t, after, testIDFixture), all, all)
		})
	}
}

// An import named only in a type argument of an unresolved type counts as
// used, and a local with a helper's name is no use of the helper (#1055).
func TestReachTestIDsNames(t *testing.T) {
	const src = `package p

import (
	"testing"

	policy "p/loose"
)

func report() int { return 1 }

func TestImport(t *testing.T) { var v Validator[policy.Check]; _ = v }

func TestLocal(t *testing.T) { report := 2; _ = report }

func TestReport(t *testing.T) { _ = report() }
`
	all := []string{"TestImport", "TestLocal", "TestReport"}
	was := reachIDs(t, map[string]string{"p/a_test.go": src}, testIDFixture)
	for _, c := range []struct{ old, new, changed string }{
		{"p/loose", "p/strict", "TestImport"},
		{"return 1", "return 3", "TestReport"},
	} {
		after := map[string]string{"p/a_test.go": strings.Replace(src, c.old, c.new, 1)}
		reachChanged(t, was, reachIDs(t, after, testIDFixture), all, []string{c.changed})
	}
}

// Test types named only as a type argument of a type no test file declares:
// Heap is production's, atomic is not imported by the type check.
const reachTypeArgSrc = `package p

import (
	"sync/atomic"
	"testing"
)

type item struct{}

func (item) Less() bool { return true }

type held struct{}

func (held) Run() int { return 1 }

var current atomic.Pointer[held]

func TestHeap(t *testing.T) { var h Heap[item]; _ = h }

func TestNone(t *testing.T) {}
`

// A type argument of a type the type check does not resolve reaches its
// type's methods (#1055), in a test and in a package var.
func TestReachTestIDsTypeArgument(t *testing.T) {
	all := []string{"TestHeap", "TestNone"}
	was := reachIDs(t, map[string]string{"p/a_test.go": reachTypeArgSrc}, testIDFixture)
	for _, c := range []struct {
		name, old, new string
		changed        []string
	}{
		{"in a test", "return true", "return false", []string{"TestHeap"}},
		{"in a package var", "return 1", "return 2", all},
	} {
		t.Run(c.name, func(t *testing.T) {
			after := map[string]string{"p/a_test.go": strings.Replace(reachTypeArgSrc, c.old, c.new, 1)}
			reachChanged(t, was, reachIDs(t, after, testIDFixture), all, c.changed)
		})
	}
}
