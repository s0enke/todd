package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

// texts is found with the bindings of each declaration as text, for example
// "[{F m/good} {x m/good}]".
func texts[B any](found map[string]map[string]B) map[string]map[string]string {
	files := map[string]map[string]string{}
	for name, decls := range found {
		files[name] = map[string]string{}
		for key, b := range decls {
			files[name][key] = fmt.Sprint(b)
		}
	}
	return files
}

// from is the text of the bindings of names, all from the package at path.
func from(path string, names ...string) string {
	var list []string
	for _, name := range names {
		list = append(list, "{"+name+" "+path+"}")
	}
	return "[" + strings.Join(list, " ") + "]"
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
// the path of that package, as the type checker resolves them (#2228): the
// name of the import and the name behind it.
func TestBindings(t *testing.T) {
	type decls = map[string]string
	f, k, typ, v := from("m/good", "F", "x"), from("m/good", "K", "x"), from("m/good", "T", "x"), from("m/good", "V", "x")
	badF, badK := from("m/bad", "F", "y"), from("m/bad", "K", "y")
	cases := []struct {
		name, src string
		want      decls
	}{
		{"a function", "import \"m/good\"\n\nfunc Do() int { return good.F() }\n", decls{"Do": from("m/good", "F", "good")}},
		{"a renamed import", "import x \"m/good\"\n\nfunc Do() int { return x.F() }\n", decls{"Do": f}},
		{"the same name from another package", "import x \"m/bad\"\n\nfunc Do() int { return x.F() }\n", decls{"Do": from("m/bad", "F", "x")}},
		{"only the function that uses the import", "import x \"m/good\"\n\nfunc Do() int { return x.F() }\n\nfunc Other() int { return 1 }\n", decls{"Do": f}},
		{"the path /v2", "import \"m/lib/v2\"\n\nfunc Do() int { return lib.F() }\n", decls{"Do": from("m/lib/v2", "F", "lib")}},
		{"the path /v3", "import \"m/lib/v3\"\n\nfunc Do() int { return lib.F() }\n", decls{"Do": from("m/lib/v3", "F", "lib")}},
		{"a package name that differs from its path", "import \"m/odd\"\n\nfunc Do() int { return even.F() }\n", decls{"Do": from("m/odd", "F", "even")}},
		{"a dot import", "import . \"m/good\"\n\nfunc Do() int { return F() + K }\n\nfunc Other() int { return 1 }\n", decls{"Do": from("m/good", "F", "K")}},
		{"the same name from a dot import and behind an import", "import (\n\t. \"m/good\"\n\ty \"m/bad\"\n)\n\nfunc Do() int { return F() + y.F() }\n", decls{"Do": "[{F m/bad} {F m/good} {y m/bad}]"}},
		{"a field and a method of a dot-imported type", "import . \"m/good\"\n\nfunc Do(t T) int { return t.N + t.M() + T{N: 1}.N }\n", decls{"Do": from("m/good", "T")}},
		{"a blank import", "import _ \"m/good\"\n\nfunc Do() int { return 1 }\n", decls{}},
		{"a package of the standard library", "import \"strconv\"\n\nfunc Do() string { return strconv.Itoa(1) }\n", decls{"Do": from("strconv", "Itoa", "strconv")}},
		{"the type switch whose guard reuses the import name", "import x \"m/good\"\n\nfunc Do(v any) int {\n\tswitch x := v.(type) {\n\tcase x.T:\n\t\treturn x.N\n\t}\n\treturn 0\n}\n", decls{"Do": typ}},
		{"a local name that shadows the import", "import x \"m/good\"\n\nvar _ x.T\n\nfunc Do() int {\n\tx := struct{ F func() int }{}\n\treturn x.F()\n}\n", decls{"_": typ}},
		{"a parameter that shadows the import", "import x \"m/good\"\n\nvar _ x.T\n\nfunc Do(x struct{ N int }) int { return x.N }\n", decls{"_": typ}},
		{"a signature", "import x \"m/good\"\n\nfunc Do(t *x.T) {}\n", decls{"Do": typ}},
		{"a type argument", "import x \"m/good\"\n\nfunc Do() int { return len([]x.G[x.T]{}) }\n", decls{"Do": from("m/good", "G", "T", "x")}},
		{"methods", "import x \"m/good\"\n\ntype A struct{}\n\ntype B[E any] struct{}\n\ntype C[E, F any] struct{}\n\nfunc (a A) M() int { return x.K }\n\nfunc (*B[E]) M() int { return x.K }\n\nfunc (C[E, F]) M() int { return x.K }\n", decls{"A.M": k, "B.M": k, "C.M": k}},
		{"each init", "import (\n\tx \"m/good\"\n\ty \"m/bad\"\n)\n\nfunc init() { x.F() }\n\nfunc init() { y.F() }\n", decls{"init#0": f, "init#1": badF}},
		{"a package variable", "import x \"m/good\"\n\nvar A = x.V\n\nvar B = 1\n", decls{"A": v}},
		{"variables of one line", "import x \"m/good\"\n\nvar A, B = x.V, 1\n", decls{"A": v, "B": v}},
		{"a constant", "import x \"m/good\"\n\nconst A = x.K\n", decls{"A": k}},
		{"a constant that repeats the expression before it", "import (\n\tx \"m/good\"\n\ty \"m/bad\"\n)\n\nconst (\n\tA = iota + x.K\n\tB\n\tC\n\tD = y.K\n\tE\n)\n", decls{"A": k, "B": k, "C": k, "D": badK, "E": badK}},
		{"a type", "import x \"m/good\"\n\ntype A struct{ x.T }\n", decls{"A": typ}},
		{"a type alias", "import x \"m/good\"\n\ntype A = x.T\n", decls{"A": typ}},
		{"two variables without a name", "import (\n\tx \"m/good\"\n\ty \"m/bad\"\n)\n\nvar _ = x.V\n\nvar _ = y.V\n", decls{"_": "[{V m/bad} {V m/good} {x m/good} {y m/bad}]"}},
		{"code that does not type-check", "import x \"m/good\"\n\nfunc Do() string { return x.F() + x.Gone() }\n", decls{"Do": f}},
		{"an import that is not there", "import x \"m/gone\"\n\nfunc Do() int { return x.F() }\n", decls{"Do": from("m/gone", "x")}},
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

	found, err := bindings(module(t, files))

	if err != nil {
		t.Fatal(err)
	}
	got := texts(found)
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

	found, err := bindings(root)

	got := texts(found)
	want := map[string]map[string]string{
		"good/good.go": {},
		"a/a.go":       {},
		"a/in_test.go": {"TestIn": "[{F m/good} {T testing} {testing testing} {x m/good}]", "helper": from("m/good", "F", "x")},
		"a/x_test.go":  {"TestOut": "[{A m/a} {T testing} {testing testing}]"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}

// A package that ./... leaves out has bindings too when a test imports it: the
// tests run its code (Q158).
func TestBindingsOfAPackageBelowTestdata(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod":                    gomod,
		"good/good.go":              good,
		"a/testdata/fake/fake.go":   "package fake\n\nimport x \"m/good\"\n\nfunc Fake() int { return x.F() }\n",
		"a/testdata/unused/none.go": "package unused\n\nimport x \"m/good\"\n\nfunc None() int { return x.F() }\n",
		"a/a_test.go":               "package a\n\nimport (\n\t\"testing\"\n\n\t\"m/a/testdata/fake\"\n)\n\nfunc TestA(t *testing.T) { fake.Fake() }\n",
	})

	found, err := bindings(root)

	got := texts(found)
	want := map[string]map[string]string{
		"good/good.go":            {},
		"a/testdata/fake/fake.go": {"Fake": from("m/good", "F", "x")},
		"a/a_test.go":             {"TestA": "[{Fake m/a/testdata/fake} {T testing} {fake m/a/testdata/fake} {testing testing}]"},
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

	found, err := bindings(root)

	got := texts(found)
	want := map[string]map[string]string{
		"good/good.go": {},
		"a/a_test.go":  {"TestA": from("testing", "T", "testing")},
		"a/extra.go":   {"A": from("m/good", "V", "x")},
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

	found, err := bindings(root)

	got := texts(found)
	want := map[string]map[string]string{
		"good/good.go": {},
		"a/a.go":       {"A": from("m/good", "V", "x")},
		"b/b.go":       {"B": from("m/good", "K", "x")},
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

// A module without a package gives an error too: go list exits with 0 there and
// names no package.
func TestNoBindingsWithoutAPackage(t *testing.T) {
	if got, err := bindings(module(t, map[string]string{"go.mod": gomod})); err == nil {
		t.Errorf("got %v, want an error", got)
	}
}

// A tree that has a package list but does not build still gives bindings: here
// the replacement of a module is not there.
func TestBindingsOfATreeThatDoesNotBuild(t *testing.T) {
	root := module(t, map[string]string{
		"go.mod": gomod + "\nrequire example.com/x v1.0.0\n\nreplace example.com/x => ./gone\n",
		"a/a.go": "package a\n\nimport \"example.com/x\"\n\nfunc A() int { return x.F() }\n",
	})

	found, err := bindings(root)

	got := texts(found)
	want := map[string]map[string]string{"a/a.go": {"A": from("example.com/x", "x")}}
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

	want := `{"a.go":{"A":[{"Name":"V","Path":"m/good"},{"Name":"x","Path":"m/good"}]},"good/good.go":{}}` + "\n"
	if problem != nil || string(out) != want {
		t.Errorf("printed %q (panic %v), want %q", out, problem, want)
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
