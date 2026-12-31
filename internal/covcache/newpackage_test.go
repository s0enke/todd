package covcache

import (
	"github.com/s0enke/todd/internal/staleness"
	"testing"
)

// A new package's path is told from a listed one (#192): the module's path
// joined with the new dir. A listed package whose path does not end in its
// dir tells nothing.
func TestNewPackage(t *testing.T) {
	for _, c := range []struct {
		name string
		pkgs map[string]string
		want string
	}{
		{"from the root package", map[string]string{"example.com/calc": "."}, "example.com/calc/util"},
		{"from a package in a dir", map[string]string{"example.com/m/calc": "calc"}, "example.com/m/util"},
		{"from a nested dir", map[string]string{"example.com/m/a/calc": "a/calc"}, "example.com/m/util"},
		{"a path that only ends in the dir's letters", map[string]string{"example.com/m/xcalc": "calc"}, ""},
		{"a path that is the dir", map[string]string{"calc": "calc"}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, ok := staleness.NewPackage(c.pkgs, "util")
			if got != c.want || ok != (c.want != "") {
				t.Errorf("got %q, %v; want %q", got, ok, c.want)
			}
		})
	}
}
