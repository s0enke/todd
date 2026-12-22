package outcomes

import (
	"encoding/hex"
	"maps"
	"strconv"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

func goTestAll(limit func([]lang.Unit) time.Duration) []string {
	return []string{"go", "test", "-timeout", limit(nil).String(), "./..."}
}

// A run's key stays the key it was before the tree part was kept per files
// set (#1591): the stores on disk stay valid. The values are sha256 over the
// length-prefixed fields, computed by hand.
func TestKeyIsTodays(t *testing.T) {
	tree := Tree{"a.go": "1111", "b/c.go": "2222"}
	full := Run{Root: "/p", Tree: tree, Fingerprint: "go1.26.6\n", ExecPrefix: "docker compose run --rm -T go", Env: []string{"A=1", "B=2"}, Command: goTestAll}
	for name, c := range map[string]struct {
		run  Run
		want string
	}{
		"files set replaces a file": {func() Run { r := full; r.Files = map[string]string{"a.go": "package a // mutant\n"}; return r }(), "028ba7c9f7289afa21f03ce0ee4e20160143a89bcb63b5e3e39aff73cbe02558"},
		"empty run":                 {Run{Command: func(func([]lang.Unit) time.Duration) []string { return nil }}, "eef2f1e79a1dd669456343a6231940ed2822ae495331635b5f8c77b4f9426c09"},
		"no files set":              {full, "a4a3ffa16008025e0ff25c1398e655a3c871ca4a8948c0632445e6eb62c94d20"},
		"files set adds a file": {func() Run {
			r := full
			r.Files = map[string]string{"new.go": "package a\n"}
			r.Command = func(func([]lang.Unit) time.Duration) []string { return []string{"mutago", "--match=^Add$"} }
			return r
		}(), "253bc49426b0410a8ed4ca4eafcce853fc48174aa9b4e6b2c7965a9fbc093af8"},
	} {
		run := c.run.Key()
		check := (&Check{base: c.run}).key(c.run.Files, c.run.Command)
		if got := hex.EncodeToString(run[:]); got != c.want {
			t.Errorf("%s: Run.Key %s, want %s", name, got, c.want)
		}
		if got := hex.EncodeToString(check[:]); got != c.want {
			t.Errorf("%s: the check's key %s, want %s", name, got, c.want)
		}
	}
}

// Many lookups with one files set hash the check's tree one time (#1591):
// a lookup then hashes only its command. Another files set hashes it again.
func TestKeyHashesTheTreeOncePerFilesSet(t *testing.T) {
	base := Run{Root: "/p", Tree: Tree{"a.go": "1111", "b/c.go": "2222"}, Fingerprint: "go1.26.6\n"}
	mutant := map[string]string{"a.go": "package a // mutant\n"}
	c := &Check{base: base}
	for i := range 100 {
		command := func(func([]lang.Unit) time.Duration) []string { return []string{"go", "test", "-run", strconv.Itoa(i)} }
		r := base
		r.Files, r.Command = mutant, command
		if got := c.key(maps.Clone(mutant), command); got != r.Key() {
			t.Fatalf("lookup %d: key %x, want %x", i, got, r.Key())
		}
	}
	if c.hashed != 1 {
		t.Errorf("100 lookups with one files set hashed the tree %d times, want 1", c.hashed)
	}

	other := map[string]string{"a.go": "package a // other mutant\n"}
	r := base
	r.Files, r.Command = other, goTestAll
	if got := c.key(other, goTestAll); got != r.Key() || c.hashed != 2 {
		t.Errorf("another files set: key %x (want %x), tree hashed %d times, want 2", got, r.Key(), c.hashed)
	}
}
