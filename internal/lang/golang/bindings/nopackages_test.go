package main

import (
	"errors"
	"testing"
)

// A module without a package has an error of its own. A go.mod that does not
// parse has another one: the error of the go command, with its reason.
func TestErrorWithoutPackages(t *testing.T) {
	_, none := bindings(module(t, map[string]string{"go.mod": gomod}))
	_, broken := bindings(module(t, map[string]string{"go.mod": gomod + "\nrequire (\n", "a/a.go": "package a\n"}))

	if !errors.Is(none, errNoPackages) {
		t.Errorf("no package: got %v, want %v", none, errNoPackages)
	}
	if broken == nil || errors.Is(broken, errNoPackages) {
		t.Errorf("a broken go.mod: got %v, want the error of the go command", broken)
	}
}
