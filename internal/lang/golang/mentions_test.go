package golang

import (
	"maps"
	"slices"
	"testing"
)

// The tests and helpers that mention a changed type or const by name, also
// through the declarations that mention it (#298): a const built from it, a
// type that embeds it, a method of such a type. A local of the same name
// counts too; it only makes the scope larger. What runs before every test
// or is a test of another kind (init, TestMain, a var, Example, Fuzz) and
// mentions one is the whole package.
func TestMentions(t *testing.T) {
	const calc = `package calc

import "testing"

const wider = wide + 1

const slack = 0

const wide = slack + 1

type box struct{ n int }

type pair struct{ box }

func near(t *testing.T, got, want int) {
	if d := got - want; d > slack {
		t.Fatal("far")
	}
}

func (p pair) sum() int { return p.n }

func TestNear(t *testing.T) { near(t, 1, 1) }

func TestWide(t *testing.T) { _ = wide }

func TestBox(t *testing.T) { _ = box{} }

func TestPair(t *testing.T) { _ = pair{} }

func TestLocal(t *testing.T) { slack := 1; _ = slack }

func TestNone(t *testing.T) {}

func TestWider(t *testing.T) { _ = wider }
`
	other := "package calc\n\nimport \"testing\"\n\nfunc TestOther(t *testing.T) { _ = slack }\n"
	for _, c := range []struct {
		name    string
		extra   string
		names   []string
		tests   []string
		helpers map[string][]int
		whole   bool
	}{
		{"a const", "", []string{"slack"}, []string{"TestLocal", "TestOther", "TestWide", "TestWider"}, map[string][]int{"calc_test.go": {15, 16, 17, 18, 19}}, false},
		{"a type", "", []string{"box"}, []string{"TestBox", "TestPair"}, map[string][]int{"calc_test.go": {21}}, false},
		{"nothing mentions it", "", []string{"gone"}, nil, map[string][]int{}, false},
		{"init mentions it", "\nfunc init() { _ = slack }\n", []string{"slack"}, nil, nil, true},
		{"TestMain mentions it", "\nfunc TestMain(m *testing.M) { _ = slack; m.Run() }\n", []string{"slack"}, nil, nil, true},
		{"a var mentions it", "\nvar loose = slack\n", []string{"slack"}, nil, nil, true},
		{"a var mentions a type given a method", "\nvar loose = box{}\n", []string{"box"}, nil, nil, true},
		{"an example mentions it", "\nfunc ExampleSlack() {\n\tprintln(slack)\n\t// Output: 0\n}\n", []string{"slack"}, nil, nil, true},
		{"a fuzz test mentions it", "\nfunc FuzzSlack(f *testing.F) { f.Add(slack) }\n", []string{"slack"}, nil, nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string][]byte{"calc_test.go": []byte(calc), "other_test.go": []byte(other + c.extra)}

			tests, helpers, whole, err := Go{}.Mentions(files, c.names)

			lines := map[string][]int{}
			for f, ls := range helpers {
				lines[f] = slices.Sorted(maps.Keys(ls))
			}
			if err != nil || whole != c.whole || !slices.Equal(tests, c.tests) || !c.whole && !maps.EqualFunc(lines, c.helpers, slices.Equal) {
				t.Errorf("Mentions = %v, %v, whole %v, %v; want %v, %v, whole %v", tests, lines, whole, err, c.tests, c.helpers, c.whole)
			}
		})
	}
}

// A file that doesn't parse is an error.
func TestMentionsParseError(t *testing.T) {
	if _, _, _, err := (Go{}).Mentions(map[string][]byte{"calc_test.go": []byte("package calc\nfunc {\n")}, []string{"slack"}); err == nil {
		t.Error("want an error")
	}
}
