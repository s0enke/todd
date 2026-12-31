package main

import (
	"reflect"
	"testing"
)

// A module without a package declares nothing: it has the empty bindings, and
// no error. The first file of a new project is written beside such a module.
func TestBindingsOfAModuleWithoutAPackage(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"only a go.mod":               {"go.mod": gomod},
		"each file behind an off tag": {"go.mod": gomod, "a/a.go": "//go:build off\n\npackage a\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := bindings(module(t, files))

			if want := (map[string]map[string][]binding{}); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("got %v (%v), want %v", got, err, want)
			}
		})
	}
}
