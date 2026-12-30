package main

import (
	"maps"
	"reflect"
	"strings"
	"testing"
)

// The import cases of the spike (#2227, the list is on #2228): each row has a
// file, its edit, and the bindings of its declarations before and after the
// edit. All edits are in one module, so that two loads answer for all rows.
func TestBindingsOfTheSpike(t *testing.T) {
	type names = map[string]string
	const m = "example.com/m/"
	const x = "import x \"" + m + "good\"\n\n"
	const testX = "import (\n\t\"testing\"\n\n\tx \"" + m + "good\"\n)\n\n"
	const testIt = "func TestIt(t *testing.T) {\n\tif x.F(2) != 4 {\n\t\tt.Fatal()\n\t}\n}\n"
	const do = "func Do() int { return x.F(2) }\n"
	lib := func(name string) string {
		return "package " + name + "\n\nconst K = 2\n\ntype T struct{ N int }\n\nfunc (t T) Val() int { return t.N }\n\nfunc F(n int) int { return n }\n"
	}
	to := func(name, path string) names { return names{name: m + path} }
	good, bad := to("x", "good"), to("x", "bad")
	testing1 := names{"testing": "testing"}
	inTest := func(name, path string) names { return names{"testing": "testing", name: m + path} }
	shadowed := func(n names) map[string]names {
		return map[string]names{"box.Recv": n, "Param": n, "Self": n, "VarT": n, "IfInit": n, "Lit": n, "Rng": n}
	}
	cases := []struct {
		name, file, src, from, to string
		before, after             map[string]names
	}{
		{"function", "fn/a.go", "package fn\n\n" + x + do, "good", "bad",
			map[string]names{"Do": good}, map[string]names{"Do": bad}},
		{"package var", "va/a.go", "package va\n\n" + x + "var base = x.F(2)\n", "good", "bad",
			map[string]names{"base": good}, map[string]names{"base": bad}},
		{"const", "co/a.go", "package co\n\n" + x + "const k = x.K\n", "good", "bad",
			map[string]names{"k": good}, map[string]names{"k": bad}},
		{"type alias", "ty/a.go", "package ty\n\n" + x + "type t = x.T\n", "good", "bad",
			map[string]names{"t": good}, map[string]names{"t": bad}},
		{"unnamed /v2 to /v3", "ver/a.go", "package ver\n\nimport \"" + m + "lib/v2\"\n\nfunc Do() int { return lib.F(2) }\n", "lib/v2", "lib/v3",
			map[string]names{"Do": to("lib", "lib/v2")}, map[string]names{"Do": to("lib", "lib/v3")}},
		{"dot import", "dot/a.go", "package dot\n\nimport . \"" + m + "good\"\n\nfunc Do() int { return F(2) }\n", "good", "bad",
			map[string]names{"Do": to("F", "good")}, map[string]names{"Do": to("F", "bad")}},
		{"in the test", "tst/a_test.go", "package tst\n\n" + testX + testIt, "good", "bad",
			map[string]names{"TestIt": inTest("x", "good")}, map[string]names{"TestIt": inTest("x", "bad")}},
		{"in a test helper", "hlp/a_test.go", "package hlp\n\n" + testX + "func want() int { return x.F(2) }\n\nfunc TestIt(t *testing.T) { want() }\n", "good", "bad",
			map[string]names{"want": good, "TestIt": testing1}, map[string]names{"want": bad, "TestIt": testing1}},
		{"new blank import, init", "core/core.go", "package core\n\nfunc One() int { return 1 }\n", "package core\n", "package core\n\nimport _ \"" + m + "side\"\n",
			map[string]names{}, map[string]names{}},
		{"new init, nothing ran there", "reg/reg.go", "package reg\n\nvar On bool\n", "var On bool\n", "var On bool\n\nfunc init() { On = true }\n",
			map[string]names{}, map[string]names{}},
		{"init uses it", "ini/a.go", "package ini\n\n" + x + "var base int\n\nfunc init() { base = x.F(2) }\n", "good", "bad",
			map[string]names{"init#0": good}, map[string]names{"init#0": bad}},
		{"struct field type", "fld/a.go", "package fld\n\n" + x + "type S struct{ V x.T }\n", "good", "bad",
			map[string]names{"S": good}, map[string]names{"S": bad}},
		{"test file var", "tvar/a_test.go", "package tvar\n\n" + testX + "var want = x.F(2)\n\nfunc TestIt(t *testing.T) { _ = want }\n", "good", "bad",
			map[string]names{"want": good, "TestIt": testing1}, map[string]names{"want": bad, "TestIt": testing1}},
		{"one of two functions", "two/a.go", "package two\n\nimport (\n\tx \"" + m + "good\"\n\ty \"" + m + "good\"\n)\n\n" + do + "\nfunc Other() int { return y.F(2) }\n", "y \"" + m + "good", "y \"" + m + "bad",
			map[string]names{"Do": good, "Other": to("y", "good")}, map[string]names{"Do": good, "Other": to("y", "bad")}},
		{"unnamed, same last element", "ub/a.go", "package ub\n\nimport \"" + m + "good\"\n\nfunc Do() int { return good.F(2) }\n", "good\"", "alt/good\"",
			map[string]names{"Do": to("good", "good")}, map[string]names{"Do": to("good", "alt/good")}},
		{"embedded type", "emb/a.go", "package emb\n\n" + x + "type S struct{ x.T }\n", "good", "bad",
			map[string]names{"S": good}, map[string]names{"S": bad}},
		{"two names swapped", "sw/a.go", "package sw\n\nimport (\n\tx \"" + m + "good\"\n\ty \"" + m + "bad\"\n)\n\nfunc Do() int { return x.F(2) + 0*y.K }\n", "x \"" + m + "good\"\n\ty", "y \"" + m + "good\"\n\tx",
			map[string]names{"Do": {"x": m + "good", "y": m + "bad"}}, map[string]names{"Do": {"x": m + "bad", "y": m + "good"}}},
		{"used before a variable hides it", "shd/a.go", "package shd\n\n" + x + "type box struct{ F func(int) int }\n\nfunc Do() int {\n\tk := x.K\n\tx := box{F: func(n int) int { return n * k }}\n\treturn x.F(2)\n}\n", "good", "bad",
			map[string]names{"Do": good}, map[string]names{"Do": bad}},
		{"external test package", "ext/a_test.go", "package ext_test\n\n" + testX + testIt, "good", "bad",
			map[string]names{"TestIt": inTest("x", "good")}, map[string]names{"TestIt": inTest("x", "bad")}},
		{"control: to an equal package", "eq/a.go", "package eq\n\n" + x + do, "good", "same",
			map[string]names{"Do": good}, map[string]names{"Do": to("x", "same")}},
		{"control: same path, new name", "ctl/a.go", "package ctl\n\n" + x + do + "\nfunc Other() int { return 4 }\n", x, x + "import y \"" + m + "bad\"\n\nfunc New() int { return y.K }\n\n",
			map[string]names{"Do": good}, map[string]names{"Do": good, "New": to("y", "bad")}},
		{"pkg name is not the last element", "nb/a.go", "package nb\n\nimport (\n\t\"" + m + "nb/q/foo\"\n\t\"" + m + "nb/r/v2\"\n)\n\nfunc Do() int { return foo.F(2) }\n\nfunc Other() int { return qfoo.F(1) }\n", "nb/r/v2", "nb/r/v3",
			map[string]names{"Do": to("foo", "nb/r/v2"), "Other": to("qfoo", "nb/q/foo")}, map[string]names{"Do": to("foo", "nb/r/v3"), "Other": to("qfoo", "nb/q/foo")}},
		{"same, in a test file", "nbt/a_test.go", "package nbt\n\nimport (\n\t\"testing\"\n\n\t\"" + m + "nb/q/foo\"\n\t\"" + m + "nb/r/v2\"\n)\n\nfunc TestIt(t *testing.T) { foo.F(2) }\n\nfunc TestOther(t *testing.T) { qfoo.F(1) }\n", "nb/r/v2", "nb/r/v3",
			map[string]names{"TestIt": inTest("foo", "nb/r/v2"), "TestOther": inTest("qfoo", "nb/q/foo")}, map[string]names{"TestIt": inTest("foo", "nb/r/v3"), "TestOther": inTest("qfoo", "nb/q/foo")}},
		{"type switch guard named as import", "tsw/a.go", "package tsw\n\n" + x + "func Sw(v any) int {\n\tswitch x := v.(type) {\n\tcase x.T:\n\t\treturn x.Val()\n\t}\n\treturn 0\n}\n", "good", "bad",
			map[string]names{"Sw": good}, map[string]names{"Sw": bad}},
		{"other shadow positions", "shw/a.go", "package shw\n\n" + x + "type box struct{ n int }\n\n" +
			"func (x box) Recv() (r x.T) {\n\tr.N = x.n\n\treturn r\n}\n\n" +
			"func Param(x int) (r x.T) {\n\tr.N = x\n\treturn r\n}\n\n" +
			"func Self() int {\n\tx := x.F(1)\n\treturn x\n}\n\n" +
			"func VarT() int {\n\tvar x x.T\n\tx.N = 1\n\treturn x.Val()\n}\n\n" +
			"func IfInit() int {\n\tif x := x.F(1); x > 0 {\n\t\treturn x\n\t}\n\treturn 0\n}\n\n" +
			"func Lit() int {\n\tf := func(x int) (r x.T) {\n\t\tr.N = x\n\t\treturn r\n\t}\n\treturn f(1).Val()\n}\n\n" +
			"func Rng() int {\n\tn := 0\n\tfor _, x := range []x.T{{N: 1}} {\n\t\tn += x.Val()\n\t}\n\treturn n\n}\n", "good", "bad",
			shadowed(good), shadowed(bad)},
		{"new import edge, init order", "ord/a/a.go", "package a\n\nimport \"" + m + "ord/reg\"\n\nvar Snap = reg.Val\n", "import \"" + m + "ord/reg\"", "import (\n\t_ \"" + m + "ord/b\"\n\t\"" + m + "ord/reg\"\n)",
			map[string]names{"Snap": to("reg", "ord/reg")}, map[string]names{"Snap": to("reg", "ord/reg")}},
		{"const feeds a var for its effect", "cs/a.go", "package cs\n\n" + x + "const k = x.K\n\nvar _ = set(k)\n\nfunc set(n int) bool { return true }\n", "good", "bad",
			map[string]names{"k": good}, map[string]names{"k": bad}},
		{"alias type, registered by a var", "rg/a.go", "package rg\n\n" + x + "type t = x.T\n\nvar _ = add(t{N: 2})\n\nfunc add(v any) bool { return true }\n", "good", "bad",
			map[string]names{"t": good}, map[string]names{"t": bad}},
		{"var read two packages away", "xv/a.go", "package xv\n\n" + x + "var Base = x.F(2)\n", "good", "bad",
			map[string]names{"Base": good}, map[string]names{"Base": bad}},
		{"const used in another package", "xc/a.go", "package xc\n\n" + x + "const K = x.K\n", "good", "bad",
			map[string]names{"K": good}, map[string]names{"K": bad}},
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

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, ok := old[c.file]; !ok || !reflect.DeepEqual(got, c.before) {
				t.Errorf("before: got %v (known: %t), want %v", got, ok, c.before)
			}
			if got, ok := edited[c.file]; !ok || !reflect.DeepEqual(got, c.after) {
				t.Errorf("after: got %v (known: %t), want %v", got, ok, c.after)
			}
		})
	}
}
