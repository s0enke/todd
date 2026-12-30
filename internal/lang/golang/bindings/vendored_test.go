package main

import (
	"reflect"
	"testing"
)

// A vendored file has an entry as the files of the module have one: the tests
// can run its code. The standard library, which it imports, has none.
func TestBindingsOfAVendoredPackage(t *testing.T) {
	t.Setenv("GOFLAGS", "-mod=vendor")
	found, err := bindings(module(t, map[string]string{
		"go.mod":                        gomod + "\nrequire example.com/dep v1.0.0\n",
		"vendor/modules.txt":            "# example.com/dep v1.0.0\n## explicit; go 1.24\nexample.com/dep\n",
		"vendor/example.com/dep/dep.go": "package dep\n\nimport \"strconv\"\n\nfunc F() string { return strconv.Itoa(1) }\n",
		"a/a.go":                        "package a\n\nimport \"example.com/dep\"\n\nfunc A() string { return dep.F() }\n",
	}))

	got := texts(found)
	want := map[string]map[string]string{
		"vendor/example.com/dep/dep.go": {"F": from("strconv", "strconv.Itoa")},
		"a/a.go":                        {"A": from("example.com/dep", "dep.F")},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v (%v), want %v", got, err, want)
	}
}
