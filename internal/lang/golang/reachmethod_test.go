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
