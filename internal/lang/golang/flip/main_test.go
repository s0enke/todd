package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// flips decides, per type, whether one of its added methods makes it satisfy
// an interface it did not before (#1054): flip if a method name appears in an
// interface literal of any package the test binary builds, over every package
// go list -deps -test reaches. Greet is declared by an interface in a
// dependency, so box flips; Bare is named by no interface, so plain does not.
func TestFlips(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":        "module example.com/s\n\ngo 1.24\n",
		"dep/dep.go":    "package dep\n\ntype Greeter interface {\n\tGreet() string\n}\n",
		"pkg/p.go":      "package p\n\nimport _ \"example.com/s/dep\"\n",
		"pkg/p_test.go": "package p\n\ntype box struct{}\n\nfunc (box) Greet() string { return \"\" }\n\nfunc (box) Bare() {}\n",
	})
	t.Chdir(dir)

	got := flips(input{Dir: "pkg", Methods: map[string][]string{"box": {"Greet"}, "plain": {"Bare"}}})

	if want := map[string]string{"box": "flip", "plain": "noflip"}; !maps.Equal(got, want) {
		t.Errorf("flips = %v, want %v", got, want)
	}
}

// Reflection by method name in the edited package makes every type unknown: a
// call could reach the new method without naming it, so no flip answer is
// safe (#1054).
func TestFlipsReflectionIsUnknown(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":    "module example.com/s\n\ngo 1.24\n",
		"s.go":      "package s\n",
		"s_test.go": "package s\n\nimport \"reflect\"\n\ntype box struct{}\n\nfunc (box) Bare() {}\n\nvar _ = reflect.ValueOf(box{}).MethodByName(\"Bare\")\n",
	})
	t.Chdir(dir)

	got := flips(input{Dir: ".", Methods: map[string][]string{"box": {"Bare"}}})

	if want := map[string]string{"box": "unknown"}; !maps.Equal(got, want) {
		t.Errorf("flips = %v, want %v (reflection by name)", got, want)
	}
}

// When the toolchain can't list the packages, every type is unknown: the
// fail-safe, so a tooling problem never turns a real change into a no-op.
func TestFlipsToolchainFailureIsUnknown(t *testing.T) {
	dir := t.TempDir() // no go.mod: go list fails
	t.Chdir(dir)

	got := flips(input{Dir: ".", Methods: map[string][]string{"box": {"Bare"}}})

	if want := map[string]string{"box": "unknown"}; !maps.Equal(got, want) {
		t.Errorf("flips = %v, want %v (go list failed)", got, want)
	}
}

// main reads the asked input, runs the analysis and writes the verdicts to
// stdout, the way todd invokes it in the shadow (#1054).
func TestMainWritesStdout(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":                "module example.com/s\n\ngo 1.24\n",
		"s.go":                  "package s\n\ntype Greeter interface {\n\tGreet() string\n}\n",
		".todd-flip/input.json": `{"Dir":".","Methods":{"box":["Greet"]}}`,
	})
	t.Chdir(dir)

	out := filepath.Join(dir, "out.json")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = f
	main()
	_ = f.Close()
	os.Stdout = old

	b, _ := os.ReadFile(out)
	var got map[string]string
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("stdout is not the verdict JSON: %q (%v)", b, err)
	}
	if want := map[string]string{"box": "flip"}; !maps.Equal(got, want) {
		t.Errorf("main wrote %v, want %v", got, want)
	}
}

// parseList reads go list's stream of JSON objects; broken output is an error,
// so the caller falls back to unknown.
func TestParseList(t *testing.T) {
	pkgs, err := parseList([]byte(`{"Dir":"a"}{"Dir":"b"}`))
	if err != nil || len(pkgs) != 2 || pkgs[0].Dir != "a" || pkgs[1].Dir != "b" {
		t.Errorf("parseList = %v, %v; want dirs a, b", pkgs, err)
	}
	if _, err := parseList([]byte("{")); err == nil {
		t.Error("broken output: want an error")
	}
}

// interfaceNames collects the method names of interface literals in the
// non-test source of every listed package: GoFiles and CgoFiles.
func TestInterfaceNames(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"a.go": "package p\n\ntype A interface {\n\tFoo()\n}\n",
		"b.go": "package p\n\ntype B interface {\n\tBar()\n}\n",
		"c.go": "package p\n\nfunc unused() {}\n",
	})

	got := interfaceNames([]listed{{Dir: dir, GoFiles: []string{"a.go"}, CgoFiles: []string{"b.go"}}})

	if !got["Foo"] || !got["Bar"] {
		t.Errorf("interfaceNames = %v, want Foo (GoFiles) and Bar (CgoFiles)", got)
	}
}

// A dependency that walks methods by reflection, not the edited package, makes
// the edit unknown: testify's suite.Run calls reflect.Type.Method(i) in
// testify, so an added suite test could run without being named (#1074). The
// reflect, internal/reflectlite and internal/abi packages, whose own method
// selectors would otherwise match every binary, are excluded.
func TestFlipsReflectingDependencyIsUnknown(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":        "module example.com/s\n\ngo 1.24\n",
		"dep/dep.go":    "package dep\n\nimport \"reflect\"\n\nfunc Run(x any) { _ = reflect.TypeOf(x).Method(0) }\n",
		"pkg/p.go":      "package p\n\nimport \"example.com/s/dep\"\n\nfunc init() { dep.Run(0) }\n",
		"pkg/p_test.go": "package p\n\ntype box struct{}\n\nfunc (box) Bare() {}\n",
	})
	t.Chdir(dir)

	got := flips(input{Dir: "pkg", Methods: map[string][]string{"box": {"Bare"}}})

	if want := map[string]string{"box": "unknown"}; !maps.Equal(got, want) {
		t.Errorf("flips = %v, want %v (a dependency reflects over methods)", got, want)
	}
}

// dynamic reports whether a file reaches a method without naming it: a call
// by reflect method name, or a template package that does (#1054).
func TestDynamic(t *testing.T) {
	for _, c := range []struct {
		name string
		src  string
		want bool
	}{
		{"plain selector", "package s\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n", false},
		{"method by name", "package s\n\nimport \"reflect\"\n\nvar _ = reflect.ValueOf(0).MethodByName(\"X\")\n", true},
		{"text template", "package s\n\nimport \"text/template\"\n\nvar _ = template.New\n", true},
		{"html template", "package s\n\nimport \"html/template\"\n\nvar _ = template.New\n", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := dynamic(parseSrc(t, c.src)); got != c.want {
				t.Errorf("dynamic = %v, want %v", got, c.want)
			}
		})
	}
}

// dynamic reports a reflect method call by name or index: a call of Method or
// MethodByName on a reflect.Type or reflect.Value reaches a method (testify's
// suite.Run walks Method(i), #1074). NumMethod only counts and reaches none, so
// it is not a hit: encoding/json calls it and every test binary links json. It
// must be a call, so the abi.Method type reference in runtime is not taken for
// one. A call of a user method named Method counts too, a fail-closed false hit
// the exclusion of reflect's own packages keeps rare (go/types trips it).
func TestDynamicReflectMethods(t *testing.T) {
	for _, c := range []struct {
		name string
		src  string
		want bool
	}{
		{"type method by index", "package s\n\nimport \"reflect\"\n\nvar _ = reflect.TypeOf(0).Method(0)\n", true},
		{"counting methods reaches none", "package s\n\nimport \"reflect\"\n\nvar _ = reflect.TypeOf(0).NumMethod()\n", false},
		{"value method by index", "package s\n\nimport \"reflect\"\n\nvar _ = reflect.ValueOf(0).Method(0)\n", true},
		{"a Method type reference is not a call", "package s\n\nimport \"example.com/abi\"\n\nvar _ *abi.Method\n", false},
		{"a user method call named Method counts (fail-closed)", "package s\n\ntype T struct{}\n\nfunc (T) Method() {}\n\nfunc use() { T{}.Method() }\n", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := dynamic(parseSrc(t, c.src)); got != c.want {
				t.Errorf("dynamic = %v, want %v", got, c.want)
			}
		})
	}
}

// interfaceMethods names the methods an interface literal declares; an
// embedded interface (io.Reader) contributes no name of its own here.
func TestInterfaceMethods(t *testing.T) {
	src := "package s\n\nimport \"io\"\n\ntype T interface {\n\tio.Reader\n\tFoo() int\n\tBar()\n}\n"

	got := interfaceMethods(parseSrc(t, src))

	slices.Sort(got)
	if want := []string{"Bar", "Foo"}; !slices.Equal(got, want) {
		t.Errorf("interfaceMethods = %v, want %v", got, want)
	}
}

// go list -test names a synthetic test-main package whose _testmain.go is not
// on disk; parsing a missing file must yield an empty file, not nil, so the
// scan over listed files does not crash (#1054).
func TestParseMissingFileIsEmpty(t *testing.T) {
	f := parse(filepath.Join(t.TempDir(), "does-not-exist.go"))
	if f == nil {
		t.Fatal("parse of a missing file returned nil; want an empty *ast.File")
	}
	if len(interfaceMethods(f)) != 0 || dynamic(f) {
		t.Error("parse of a missing file should have no interfaces and not be dynamic")
	}
}

func parseSrc(t *testing.T, src string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
