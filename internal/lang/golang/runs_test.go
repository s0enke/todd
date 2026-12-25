package golang

import (
	"strings"
	"testing"
)

// TestFileEdit says whether the edit adds a part that runs without a test
// that names it (#1957): a call-free var, an alias, an Example, a Fuzz. A
// helper, a type and a const do nothing until named, and an import that
// leaves with the test that used it adds nothing (#484).
func TestTestFileEditRuns(t *testing.T) {
	const (
		old = `package calc

import (
	"strings"
	"testing"
)

type box struct{ n int }

func TestA(t *testing.T) {}

`
		upper = "func TestUpper(t *testing.T) { _ = strings.ToUpper(\"a\") }\n"
	)
	for _, c := range []struct {
		name, old, new string
		runs           bool
	}{
		{"a call-free var", old + upper, old + upper + "var seed = 1\n", true},
		{"an alias", old + upper, old + upper + "type Alias = box\n", true},
		{"an Example", old + upper, old + upper + "func ExampleBox() {}\n", true},
		{"a Fuzz", old + upper, old + upper + "func FuzzBox(f *testing.F) {}\n", true},
		{"a helper", old + upper, old + upper + "func helper() int { return 1 }\n", false},
		{"a type", old + upper, old + upper + "type pair struct{}\n", false},
		{"a const", old + upper, old + upper + "const two = 2\n", false},
		{"an import that leaves with its test", old + upper, strings.Replace(old, "\t\"strings\"\n", "", 1), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, err := Go{}.TestFileEdit([]byte(c.old), []byte(c.new))
			if err != nil || e.Other || e.Runs != c.runs {
				t.Errorf("Runs = %v, Other = %v, %v; want Runs %v and no Other", e.Runs, e.Other, err, c.runs)
			}
		})
	}
}
