package main

import (
	"fmt"
	"maps"
	"reflect"
	"strings"
	"testing"
)

// The import cases of the spike (#2227, the list is on #2228): each row has a
// file, its edit, and the bindings of its declarations before and after the
// edit. All edits are in one module, so that two loads answer for all rows.
func TestBindingsOfTheSpike(t *testing.T) {
	type decls = map[string]string
	const m = "example.com/m/"
	const x = "import x \"" + m + "good\"\n\n"
	const testX = "import (\n\t\"testing\"\n\n\tx \"" + m + "good\"\n)\n\n"
	const testIt = "func TestIt(t *testing.T) {\n\tif x.F(2) != 4 {\n\t\tt.Fatal()\n\t}\n}\n"
	const do = "func Do() int { return x.F(2) }\n"
	lib := func(name string) string {
		return "package " + name + "\n\nconst K = 2\n\ntype T struct{ N int }\n\nfunc (t T) Val() int { return t.N }\n\nfunc F(n int) int { return n }\n"
	}
	goodF, badF := from(m+"good", "F", "x"), from(m+"bad", "F", "x")
	goodK, badK := from(m+"good", "K", "x"), from(m+"bad", "K", "x")
	goodT, badT := from(m+"good", "T", "x"), from(m+"bad", "T", "x")
	onlyTesting := from("testing", "T", "testing")
	testF := func(path string) string {
		return fmt.Sprintf("[{F %[1]s} {T testing} {testing testing} {x %[1]s}]", m+path)
	}
	testFoo := func(name, path string) string {
		return fmt.Sprintf("[{F %[1]s} {T testing} {%[2]s %[1]s} {testing testing}]", m+path, name)
	}
	shadowed := func(f, typ string) decls {
		return decls{"box.Recv": typ, "Param": typ, "Self": f, "VarT": typ, "IfInit": f, "Lit": typ, "Rng": typ}
	}
	cases := []struct {
		name, file, src, from, to string
		before, after             decls
	}{
		{"function", "fn/a.go", "package fn\n\n" + x + do, "good", "bad",
			decls{"Do": goodF}, decls{"Do": badF}},
		{"package var", "va/a.go", "package va\n\n" + x + "var base = x.F(2)\n", "good", "bad",
			decls{"base": goodF}, decls{"base": badF}},
		{"const", "co/a.go", "package co\n\n" + x + "const k = x.K\n", "good", "bad",
			decls{"k": goodK}, decls{"k": badK}},
		{"type alias", "ty/a.go", "package ty\n\n" + x + "type t = x.T\n", "good", "bad",
			decls{"t": goodT}, decls{"t": badT}},
		{"unnamed /v2 to /v3", "ver/a.go", "package ver\n\nimport \"" + m + "lib/v2\"\n\nfunc Do() int { return lib.F(2) }\n", "lib/v2", "lib/v3",
			decls{"Do": from(m+"lib/v2", "F", "lib")}, decls{"Do": from(m+"lib/v3", "F", "lib")}},
		{"dot import", "dot/a.go", "package dot\n\nimport . \"" + m + "good\"\n\nfunc Do() int { return F(2) }\n", "good", "bad",
			decls{"Do": from(m+"good", "F")}, decls{"Do": from(m+"bad", "F")}},
		{"in the test", "tst/a_test.go", "package tst\n\n" + testX + testIt, "good", "bad",
			decls{"TestIt": testF("good")}, decls{"TestIt": testF("bad")}},
		{"in a test helper", "hlp/a_test.go", "package hlp\n\n" + testX + "func want() int { return x.F(2) }\n\nfunc TestIt(t *testing.T) { want() }\n", "good", "bad",
			decls{"want": goodF, "TestIt": onlyTesting}, decls{"want": badF, "TestIt": onlyTesting}},
		{"new blank import, init", "core/core.go", "package core\n\nfunc One() int { return 1 }\n", "package core\n", "package core\n\nimport _ \"" + m + "side\"\n",
			decls{}, decls{}},
		{"new init, nothing ran there", "reg/reg.go", "package reg\n\nvar On bool\n", "var On bool\n", "var On bool\n\nfunc init() { On = true }\n",
			decls{}, decls{}},
		{"init uses it", "ini/a.go", "package ini\n\n" + x + "var base int\n\nfunc init() { base = x.F(2) }\n", "good", "bad",
			decls{"init#0": goodF}, decls{"init#0": badF}},
		{"struct field type", "fld/a.go", "package fld\n\n" + x + "type S struct{ V x.T }\n", "good", "bad",
			decls{"S": goodT}, decls{"S": badT}},
		{"test file var", "tvar/a_test.go", "package tvar\n\n" + testX + "var want = x.F(2)\n\nfunc TestIt(t *testing.T) { _ = want }\n", "good", "bad",
			decls{"want": goodF, "TestIt": onlyTesting}, decls{"want": badF, "TestIt": onlyTesting}},
		{"one of two functions", "two/a.go", "package two\n\nimport (\n\tx \"" + m + "good\"\n\ty \"" + m + "good\"\n)\n\n" + do + "\nfunc Other() int { return y.F(2) }\n", "y \"" + m + "good", "y \"" + m + "bad",
			decls{"Do": goodF, "Other": from(m+"good", "F", "y")}, decls{"Do": goodF, "Other": from(m+"bad", "F", "y")}},
		{"unnamed, same last element", "ub/a.go", "package ub\n\nimport \"" + m + "good\"\n\nfunc Do() int { return good.F(2) }\n", "good\"", "alt/good\"",
			decls{"Do": from(m+"good", "F", "good")}, decls{"Do": from(m+"alt/good", "F", "good")}},
		{"embedded type", "emb/a.go", "package emb\n\n" + x + "type S struct{ x.T }\n", "good", "bad",
			decls{"S": goodT}, decls{"S": badT}},
		{"two names swapped", "sw/a.go", "package sw\n\nimport (\n\tx \"" + m + "good\"\n\ty \"" + m + "bad\"\n)\n\nfunc Do() int { return x.F(2) + 0*y.K }\n", "x \"" + m + "good\"\n\ty", "y \"" + m + "good\"\n\tx",
			decls{"Do": fmt.Sprintf("[{F %[1]sgood} {K %[1]sbad} {x %[1]sgood} {y %[1]sbad}]", m)}, decls{"Do": fmt.Sprintf("[{F %[1]sbad} {K %[1]sgood} {x %[1]sbad} {y %[1]sgood}]", m)}},
		{"used before a variable hides it", "shd/a.go", "package shd\n\n" + x + "type box struct{ F func(int) int }\n\nfunc Do() int {\n\tk := x.K\n\tx := box{F: func(n int) int { return n * k }}\n\treturn x.F(2)\n}\n", "good", "bad",
			decls{"Do": goodK}, decls{"Do": badK}},
		{"external test package", "ext/a_test.go", "package ext_test\n\n" + testX + testIt, "good", "bad",
			decls{"TestIt": testF("good")}, decls{"TestIt": testF("bad")}},
		{"control: to an equal package", "eq/a.go", "package eq\n\n" + x + do, "good", "same",
			decls{"Do": goodF}, decls{"Do": from(m+"same", "F", "x")}},
		{"control: same path, new name", "ctl/a.go", "package ctl\n\n" + x + do + "\nfunc Other() int { return 4 }\n", x, x + "import y \"" + m + "bad\"\n\nfunc New() int { return y.K }\n\n",
			decls{"Do": goodF}, decls{"Do": goodF, "New": from(m+"bad", "K", "y")}},
		{"pkg name is not the last element", "nb/a.go", "package nb\n\nimport (\n\t\"" + m + "nb/q/foo\"\n\t\"" + m + "nb/r/v2\"\n)\n\nfunc Do() int { return foo.F(2) }\n\nfunc Other() int { return qfoo.F(1) }\n", "nb/r/v2", "nb/r/v3",
			decls{"Do": from(m+"nb/r/v2", "F", "foo"), "Other": from(m+"nb/q/foo", "F", "qfoo")}, decls{"Do": from(m+"nb/r/v3", "F", "foo"), "Other": from(m+"nb/q/foo", "F", "qfoo")}},
		{"same, in a test file", "nbt/a_test.go", "package nbt\n\nimport (\n\t\"testing\"\n\n\t\"" + m + "nb/q/foo\"\n\t\"" + m + "nb/r/v2\"\n)\n\nfunc TestIt(t *testing.T) { foo.F(2) }\n\nfunc TestOther(t *testing.T) { qfoo.F(1) }\n", "nb/r/v2", "nb/r/v3",
			decls{"TestIt": testFoo("foo", "nb/r/v2"), "TestOther": testFoo("qfoo", "nb/q/foo")}, decls{"TestIt": testFoo("foo", "nb/r/v3"), "TestOther": testFoo("qfoo", "nb/q/foo")}},
		{"type switch guard named as import", "tsw/a.go", "package tsw\n\n" + x + "func Sw(v any) int {\n\tswitch x := v.(type) {\n\tcase x.T:\n\t\treturn x.Val()\n\t}\n\treturn 0\n}\n", "good", "bad",
			decls{"Sw": goodT}, decls{"Sw": badT}},
		{"other shadow positions", "shw/a.go", "package shw\n\n" + x + "type box struct{ n int }\n\n" +
			"func (x box) Recv() (r x.T) {\n\tr.N = x.n\n\treturn r\n}\n\n" +
			"func Param(x int) (r x.T) {\n\tr.N = x\n\treturn r\n}\n\n" +
			"func Self() int {\n\tx := x.F(1)\n\treturn x\n}\n\n" +
			"func VarT() int {\n\tvar x x.T\n\tx.N = 1\n\treturn x.Val()\n}\n\n" +
			"func IfInit() int {\n\tif x := x.F(1); x > 0 {\n\t\treturn x\n\t}\n\treturn 0\n}\n\n" +
			"func Lit() int {\n\tf := func(x int) (r x.T) {\n\t\tr.N = x\n\t\treturn r\n\t}\n\treturn f(1).Val()\n}\n\n" +
			"func Rng() int {\n\tn := 0\n\tfor _, x := range []x.T{{N: 1}} {\n\t\tn += x.Val()\n\t}\n\treturn n\n}\n", "good", "bad",
			shadowed(goodF, goodT), shadowed(badF, badT)},
		{"new import edge, init order", "ord/a/a.go", "package a\n\nimport \"" + m + "ord/reg\"\n\nvar Snap = reg.Val\n", "import \"" + m + "ord/reg\"", "import (\n\t_ \"" + m + "ord/b\"\n\t\"" + m + "ord/reg\"\n)",
			decls{"Snap": from(m+"ord/reg", "Val", "reg")}, decls{"Snap": from(m+"ord/reg", "Val", "reg")}},
		{"const feeds a var for its effect", "cs/a.go", "package cs\n\n" + x + "const k = x.K\n\nvar _ = set(k)\n\nfunc set(n int) bool { return true }\n", "good", "bad",
			decls{"k": goodK}, decls{"k": badK}},
		{"alias type, registered by a var", "rg/a.go", "package rg\n\n" + x + "type t = x.T\n\nvar _ = add(t{N: 2})\n\nfunc add(v any) bool { return true }\n", "good", "bad",
			decls{"t": goodT}, decls{"t": badT}},
		{"var read two packages away", "xv/a.go", "package xv\n\n" + x + "var Base = x.F(2)\n", "good", "bad",
			decls{"Base": goodF}, decls{"Base": badF}},
		{"const used in another package", "xc/a.go", "package xc\n\n" + x + "const K = x.K\n", "good", "bad",
			decls{"K": goodK}, decls{"K": badK}},
	}
	before := map[string]string{
		"go.mod":           "module example.com/m\n\ngo 1.24\n",
		"good/good.go":     lib("good"),
		"bad/bad.go":       lib("bad"),
		"same/same.go":     lib("same"),
		"alt/good/good.go": lib("good"),
		"lib/v2/lib.go":    lib("lib"),
		"lib/v3/lib.go":    lib("lib"),
		"nb/q/foo/foo.go":  lib("qfoo"),
		"nb/r/v2/lib.go":   lib("foo"),
		"nb/r/v3/lib.go":   lib("foo"),
		"side/side.go":     "package side\n\nimport \"" + m + "reg\"\n\nfunc init() { reg.On = true }\n",
		"ord/reg/reg.go":   "package reg\n\nvar Val int\n",
		"ord/b/b.go":       "package b\n\nimport \"" + m + "ord/reg\"\n\nfunc init() { reg.Val = 5 }\n",
	}
	for _, c := range cases {
		before[c.file] = c.src
	}
	after := maps.Clone(before)
	for _, c := range cases {
		after[c.file] = strings.Replace(c.src, c.from, c.to, 1)
	}

	old, err := bindings(module(t, before))
	if err != nil {
		t.Fatal(err)
	}
	edited, err := bindings(module(t, after))
	if err != nil {
		t.Fatal(err)
	}

	gotOld, gotEdited := texts(old), texts(edited)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, ok := gotOld[c.file]; !ok || !reflect.DeepEqual(got, c.before) {
				t.Errorf("before: got %v (known: %t), want %v", got, ok, c.before)
			}
			if got, ok := gotEdited[c.file]; !ok || !reflect.DeepEqual(got, c.after) {
				t.Errorf("after: got %v (known: %t), want %v", got, ok, c.after)
			}
		})
	}
}

// Not from the spike: an import with a new name and the same path changes the
// binding of its name, and keeps the binding of the name behind it.
func TestBindingsOfAnImportWithANewName(t *testing.T) {
	src := "package a\n\nimport x \"m/good\"\n\nfunc Do() int { return x.F() }\n"
	for name, file := range map[string]string{"x": src, "y": strings.ReplaceAll(src, "x", "y")} {
		found, err := bindings(module(t, map[string]string{"go.mod": gomod, "good/good.go": good, "a/a.go": file}))

		want := map[string]string{"Do": from("m/good", "F", name)}
		if got := texts(found)["a/a.go"]; err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("import %s: got %v (%v), want %v", name, got, err, want)
		}
	}
}

// Not from the spike: a declaration that uses the name of an import only for
// its own parameter has no binding, beside one that uses the import.
func TestNoBindingOfAParameterNamedAsTheImport(t *testing.T) {
	found, err := bindings(module(t, map[string]string{
		"go.mod":       gomod,
		"good/good.go": good,
		"a/a.go":       "package a\n\nimport x \"m/good\"\n\nfunc P(x int) int { return x }\n\nfunc Do() int { return x.F() }\n",
	}))

	want := map[string]string{"Do": from("m/good", "F", "x")}
	if got := texts(found)["a/a.go"]; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
