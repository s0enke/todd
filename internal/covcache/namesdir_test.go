package covcache

import (
	"github.com/s0enke/todd/internal/staleness"
	"testing"
)

// A package's name is of a dir if the map has it there, or if todd builds it
// for the dir from a listed package (#2201).
func TestNamesDir(t *testing.T) {
	pkgs := map[string]string{"example.com/m/calc": "calc"}
	for _, c := range []struct {
		name     string
		pkgs     map[string]string
		pkg, dir string
		want     bool
	}{
		{"the map has it", pkgs, "example.com/m/calc", "calc", true},
		{"the map has it, and its name does not end in the dir", map[string]string{"calc": "lib"}, "calc", "lib", true},
		{"the map has it in another dir", pkgs, "example.com/m/calc", "util", false},
		{"todd builds it", pkgs, "example.com/m/util", "util", true},
		{"todd builds another name", pkgs, "example.com/m/util", "gen", false},
		{"todd can build no name", map[string]string{"calc": "lib"}, "", "util", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := staleness.NamesDir(c.pkgs, c.pkg, c.dir); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
