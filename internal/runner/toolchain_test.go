package runner

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// printed is toy with a toolchain fingerprint of argv.
type printed struct {
	toy.Toy
	argv []string
}

func (p printed) Fingerprint() []string { return p.argv }

// A check's toolchain is its fingerprint's (#967): the same output gives
// the same, another output another. Without a fingerprint, or when it
// fails, there is none.
func TestOutcomeCacheToolchain(t *testing.T) {
	root := t.TempDir()
	c := LoadConfig()
	of := func(l lang.Language) string { return (&OutcomeCache{Lang: l, Root: root}).Toolchain(c) }

	a, again, b := of(printed{argv: []string{"echo", "a"}}), of(printed{argv: []string{"echo", "a"}}), of(printed{argv: []string{"echo", "b"}})
	none, failed := of(toy.Toy{}), of(printed{argv: []string{"sh", "-c", "echo a; exit 1"}})

	if a == "" || a != again || a == b || none != "" || failed != "" {
		t.Errorf("a %q, again %q, b %q, none %q, failed %q; want a = again, b another, none and failed empty", a, again, b, none, failed)
	}
}
