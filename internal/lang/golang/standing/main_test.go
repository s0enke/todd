package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// A line of a declaration stands for the body lines that use what it
// declares (#852, Q102): in any package, through other declarations, a
// field or interface method by its own lines, a param or result type at
// the line its function's body starts (#1345), a receiver not counted.
// Nothing uses it (or a blank var, which nothing can): none. A line a
// test can run: left out.
func TestStanding(t *testing.T) {
	calc := "package calc\n\n" +
		"const Limit = 10\n\n" + // 3
		"const Next = Limit + 1\n\n" + // 5
		"var table = load()\n\n" + // 7
		"var check = func() bool { return 5 > Limit }\n\n" + // 9
		"type Shape interface {\n\tArea() int\n}\n\n" + // 11-13
		"type Box struct {\n\tW int\n}\n\n" + // 15-17
		"type Node struct {\n\tLink *Node\n}\n\n" + // 19-21
		"var _ = Limit\n\n" + // 23
		"const unused = 3\n\n" + // 25
		"func load() map[string]int { return map[string]int{\"a\": 1} }\n" + // 27
		"func Over(n int) bool { return n > Limit && n < Limit*9 }\n" + // 28
		"func After(n int) bool { return n > Next }\n" + // 29
		"func Has(k string) bool { _, ok := table[k]; return ok }\n" + // 30
		"func Area(s Shape) int { return s.Area() }\n" + // 31
		"func Width(b Box) int { return b.W }\n" + // 32
		"func NewBox() Box { return Box{} }\n" + // 33
		"func (b Box) Wide() bool { return b.W > 10 }\n" + // 34
		"func Last(n *Node) *Node { return n.Link }\n" + // 35
		"func Run() bool { return check() }\n" + // 36
		"type ID int\n" + // 37
		"func Zero() ID { return ID(0) }\n" // 38
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":       "module example.com/s\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n",
		"dep/go.mod":   "module example.com/dep\n\ngo 1.24\n",
		"dep/dep.go":   "package dep\n\nconst Max = 3\n", // 3: another module's
		"app/dep.go":   "package app\n\nimport \"example.com/dep\"\n\nfunc Small(n int) bool { return n < dep.Max }\n",
		"calc/calc.go": calc,
		"app/app.go": "package app\n\nimport (\n\t\"slices\"\n\n\t\"example.com/s/calc\"\n)\n\n" +
			"func Big(n int) bool { return n > calc.Limit*2 }\n\n" + // 9
			"func First(bs []calc.Box) int { return slices.Clone(bs)[0].W }\n", // 11: W through a std func's type
	} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	at := func(n int) line { return line{File: "calc/calc.go", Line: n} }
	var asked []line
	for _, n := range []int{3, 5, 7, 11, 12, 13, 15, 16, 17, 19, 20, 23, 25, 28, 37} {
		asked = append(asked, at(n))
	}
	asked = append(asked, line{File: "dep/dep.go", Line: 3}) // another module's: left out

	got := standing(asked)

	app := func(n int) line { return line{File: "app/app.go", Line: n} }
	want := []answer{
		{"calc/calc.go", 3, []line{app(9), at(9), at(28), at(29)}}, // the const, through Next too
		{"calc/calc.go", 5, []line{at(29)}},
		{"calc/calc.go", 7, []line{at(30)}},  // a var with a call
		{"calc/calc.go", 11, []line{at(31)}}, // an interface used only in a signature, at its body
		{"calc/calc.go", 12, []line{at(31)}}, // its method
		{"calc/calc.go", 13, []line{at(31)}},
		{"calc/calc.go", 15, []line{app(11), at(32), at(33)}}, // a type, its receiver not counted
		{"calc/calc.go", 16, []line{app(11), at(32), at(34)}}, // a field
		{"calc/calc.go", 17, []line{app(11), at(32), at(33)}},
		{"calc/calc.go", 19, []line{at(35)}}, // a type that uses itself, through its field
		{"calc/calc.go", 20, []line{at(35)}},
		{"calc/calc.go", 23, []line{}},       // a blank var
		{"calc/calc.go", 25, []line{}},       // nothing uses it
		{"calc/calc.go", 37, []line{at(38)}}, // a type with no fields or methods
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}
