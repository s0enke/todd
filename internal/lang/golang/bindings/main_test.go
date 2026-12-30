package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// module writes files into a new module dir and returns it.
func module(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const gomod = "module m\n\ngo 1.24\n"

// good is a package that the cases import; bad has the same names.
const good = `package good

type T struct{ N int }

type G[E any] struct{ E E }

const K = 1

var V = 2

func F() int { return 3 }

func (T) M() int { return 4 }
`

// Each declaration has the names that it takes from another package, with
// the path of that package, as the type checker resolves them (#2228).
func TestBindings(t *testing.T) {
	type names = map[string]string
	x := names{"x": "m/good"}
	cases := []struct {
		name, src string
		want      map[string]names
	}{
		{"a function", "import \"m/good\"\n\nfunc Do() int { return good.F() }\n", map[string]names{"Do": {"good": "m/good"}}},
		{"a renamed import", "import x \"m/good\"\n\nfunc Do() int { return x.F() }\n", map[string]names{"Do": x}},
		{"the same name from another package", "import x \"m/bad\"\n\nfunc Do() int { return x.F() }\n", map[string]names{"Do": {"x": "m/bad"}}},
		{"only the function that uses the import", "import x \"m/good\"\n\nfunc Do() int { return x.F() }\n\nfunc Other() int { return 1 }\n", map[string]names{"Do": x}},
		{"the path /v2", "import \"m/lib/v2\"\n\nfunc Do() int { return lib.F() }\n", map[string]names{"Do": {"lib": "m/lib/v2"}}},
		{"the path /v3", "import \"m/lib/v3\"\n\nfunc Do() int { return lib.F() }\n", map[string]names{"Do": {"lib": "m/lib/v3"}}},
		{"a package name that differs from its path", "import \"m/odd\"\n\nfunc Do() int { return even.F() }\n", map[string]names{"Do": {"even": "m/odd"}}},
		{"a dot import", "import . \"m/good\"\n\nfunc Do() int { return F() + K }\n\nfunc Other() int { return 1 }\n", map[string]names{"Do": {"F": "m/good", "K": "m/good"}}},
		{"the same name from a dot import and behind an import", "import (\n\t. \"m/good\"\n\ty \"m/bad\"\n)\n\nfunc Do() int { return F() + y.F() }\n", map[string]names{"Do": {"F": "m/good", "y": "m/bad"}}},
		{"a field and a method of a dot-imported type", "import . \"m/good\"\n\nfunc Do(t T) int { return t.N + t.M() + T{N: 1}.N }\n", map[string]names{"Do": {"T": "m/good"}}},
		{"a blank import", "import _ \"m/good\"\n\nfunc Do() int { return 1 }\n", map[string]names{}},
		{"a package of the standard library", "import \"strconv\"\n\nfunc Do() string { return strconv.Itoa(1) }\n", map[string]names{"Do": {"strconv": "strconv"}}},
		{"the type switch whose guard reuses the import name", "import x \"m/good\"\n\nfunc Do(v any) int {\n\tswitch x := v.(type) {\n\tcase x.T:\n\t\treturn x.N\n\t}\n\treturn 0\n}\n", map[string]names{"Do": x}},
		{"a local name that shadows the import", "import x \"m/good\"\n\nvar _ x.T\n\nfunc Do() int {\n\tx := struct{ F func() int }{}\n\treturn x.F()\n}\n", map[string]names{"_": x}},
		{"a parameter that shadows the import", "import x \"m/good\"\n\nvar _ x.T\n\nfunc Do(x struct{ N int }) int { return x.N }\n", map[string]names{"_": x}},
		{"a signature", "import x \"m/good\"\n\nfunc Do(t *x.T) {}\n", map[string]names{"Do": x}},
		{"a type argument", "import x \"m/good\"\n\nfunc Do() int { return len([]x.G[x.T]{}) }\n", map[string]names{"Do": x}},
		{"methods", "import x \"m/good\"\n\ntype A struct{}\n\ntype B[E any] struct{}\n\ntype C[E, F any] struct{}\n\nfunc (a A) M() int { return x.K }\n\nfunc (*B[E]) M() int { return x.K }\n\nfunc (C[E, F]) M() int { return x.K }\n", map[string]names{"A.M": x, "B.M": x, "C.M": x}},
		{"each init", "import (\n\tx \"m/good\"\n\ty \"m/bad\"\n)\n\nfunc init() { x.F() }\n\nfunc init() { y.F() }\n", map[string]names{"init#0": x, "init#1": {"y": "m/bad"}}},
		{"a package variable", "import x \"m/good\"\n\nvar A = x.V\n\nvar B = 1\n", map[string]names{"A": x}},
		{"variables of one line", "import x \"m/good\"\n\nvar A, B = x.V, 1\n", map[string]names{"A": x, "B": x}},
		{"a constant", "import x \"m/good\"\n\nconst A = x.K\n", map[string]names{"A": x}},
		{"a constant that repeats the expression before it", "import (\n\tx \"m/good\"\n\ty \"m/bad\"\n)\n\nconst (\n\tA = iota + x.K\n\tB\n\tC\n\tD = y.K\n\tE\n)\n", map[string]names{"A": x, "B": x, "C": x, "D": {"y": "m/bad"}, "E": {"y": "m/bad"}}},
		{"a type", "import x \"m/good\"\n\ntype A struct{ x.T }\n", map[string]names{"A": x}},
		{"a type alias", "import x \"m/good\"\n\ntype A = x.T\n", map[string]names{"A": x}},
		{"two variables without a name", "import (\n\tx \"m/good\"\n\ty \"m/bad\"\n)\n\nvar _ = x.V\n\nvar _ = y.V\n", map[string]names{"_": {"x": "m/good", "y": "m/bad"}}},
		{"code that does not type-check", "import x \"m/good\"\n\nfunc Do() string { return x.F() + x.Gone() }\n", map[string]names{"Do": x}},
		{"an import that is not there", "import x \"m/gone\"\n\nfunc Do() int { return x.F() }\n", map[string]names{"Do": {"x": "m/gone"}}},
	}
	files := map[string]string{
		"go.mod":       gomod,
		"good/good.go": good,
		"bad/bad.go":   "package bad\n\ntype T struct{ N int }\n\nconst K = 1\n\nvar V = 2\n\nfunc F() int { return 3 }\n",
		"lib/v2/a.go":  "package lib\n\nfunc F() int { return 2 }\n",
		"lib/v3/a.go":  "package lib\n\nfunc F() int { return 3 }\n",
		"odd/odd.go":   "package even\n\nfunc F() int { return 1 }\n",
	}
	dir := func(i int) string { return fmt.Sprintf("case%d/a.go", i) }
	for i, c := range cases {
		files[dir(i)] = "package a\n\n" + c.src
	}

	got, err := bindings(module(t, files))

	if err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if file, ok := got[dir(i)]; !ok || !reflect.DeepEqual(file, c.want) {
				t.Errorf("got %v (known: %t), want %v", file, ok, c.want)
			}
		})
	}
}

// A test and a testing helper have bindings as production code has them,
// also in a test package of its own, whose dot import may be the package
// that it tests. Each file of the module has an entry, none other has one.
func TestBindingsOfTests(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod":       gomod,
		"good/good.go": good,
		"a/a.go":       "package a\n\nfunc A() int { return 1 }\n",
		"a/in_test.go": "package a\n\nimport (\n\t\"testing\"\n\n\tx \"m/good\"\n)\n\nfunc TestIn(t *testing.T) { x.F() }\n\nfunc helper() { x.F() }\n",
		"a/x_test.go":  "package a_test\n\nimport (\n\t\"testing\"\n\n\t. \"m/a\"\n)\n\nfunc TestOut(t *testing.T) { A() }\n",
	})

	got, err := bindings(root)

	want := map[string]map[string]map[string]string{
		"good/good.go": {},
		"a/a.go":       {},
		"a/in_test.go": {"TestIn": {"testing": "testing", "x": "m/good"}, "helper": {"x": "m/good"}},
		"a/x_test.go":  {"TestOut": {"testing": "testing", "A": "m/a"}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}

// The helper answers under the GOFLAGS of todd's coverage map run: its own
// load drops -cover, under which go fails to build a test main (#1634), and
// keeps the other flags: the file of the kept -tags has bindings too.
func TestBindingsUnderCover(t *testing.T) {
	t.Setenv("GOFLAGS", "-trimpath -cover -tags=extra")
	root := module(t, map[string]string{
		"go.mod":       gomod,
		"good/good.go": good,
		"a/a_test.go":  "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"a/extra.go":   "//go:build extra\n\npackage a\n\nimport x \"m/good\"\n\nvar A = x.V\n",
	})

	got, err := bindings(root)

	want := map[string]map[string]map[string]string{
		"good/good.go": {},
		"a/a_test.go":  {"TestA": {"testing": "testing"}},
		"a/extra.go":   {"A": {"x": "m/good"}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}

// Only a constant repeats the expression before it: a variable without a value
// takes no name from the variable before it. A first constant without a value,
// which does not compile, has nothing to repeat.
func TestBindingsOfNamesWithoutAValue(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod":       gomod,
		"good/good.go": good,
		"a/a.go":       "package a\n\nimport x \"m/good\"\n\nvar (\n\tA = x.V\n\tB int\n)\n",
		"b/b.go":       "package b\n\nimport x \"m/good\"\n\nconst (\n\tA\n\tB = x.K\n)\n",
	})

	got, err := bindings(root)

	want := map[string]map[string]map[string]string{
		"good/good.go": {},
		"a/a.go":       {"A": {"x": "m/good"}},
		"b/b.go":       {"B": {"x": "m/good"}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}

// If the go command gives no package list, there is an error, never an empty
// answer: for a go.mod that does not parse, and for a tree without a go.mod,
// where go list exits with 0 and names a package that it makes up.
func TestNoBindingsWithoutAPackageList(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"a broken go.mod": {"go.mod": "module m\n\ngo 1.24\n\nrequire (\n", "a/a.go": "package a\n"},
		"no go.mod":       {"a/a.go": "package a\n"},
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := bindings(module(t, files)); err == nil {
				t.Errorf("got %v, want an error", got)
			}
		})
	}
}

// A tree that has a package list but does not build still gives bindings: here
// the replacement of a module is not there.
func TestBindingsOfATreeThatDoesNotBuild(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod": gomod + "\nrequire example.com/x v1.0.0\n\nreplace example.com/x => ./gone\n",
		"a/a.go": "package a\n\nimport \"example.com/x\"\n\nfunc A() int { return x.F() }\n",
	})

	got, err := bindings(root)

	want := map[string]map[string]map[string]string{"a/a.go": {"A": {"x": "example.com/x"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}

// printed is what main prints from the dir of the helper in root, and what
// it panics with.
func printed(t *testing.T, root string) (out []byte, problem any) {
	t.Helper()
	dir := filepath.Join(root, ".todd-bindings")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	file, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = file
	func() {
		defer func() { problem = recover() }()
		main()
	}()
	os.Stdout = stdout
	out, err = os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return out, problem
}

// The helper prints the bindings of the module above its dir as JSON.
func TestMainPrintsBindings(t *testing.T) {
	out, problem := printed(t, module(t, map[string]string{"go.mod": gomod, "good/good.go": good, "a.go": "package m\n\nimport x \"m/good\"\n\nvar A = x.V\n"}))

	var got map[string]map[string]map[string]string
	err := json.Unmarshal(out, &got)
	want := map[string]map[string]map[string]string{"good/good.go": {}, "a.go": {"A": {"x": "m/good"}}}
	if problem != nil || err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("printed %q (%v, panic %v), want %v", out, err, problem, want)
	}
}

// Without an answer the helper prints nothing on stdout and panics, so that
// its exit code is not 0 and the reason is on stderr (Q148).
func TestMainWithoutAnAnswer(t *testing.T) {
	out, problem := printed(t, module(t, map[string]string{"go.mod": "module\n", "a.go": "package m\n"}))

	if problem == nil || len(out) != 0 {
		t.Errorf("printed %q, panic %v; want no output and a panic", out, problem)
	}
}
