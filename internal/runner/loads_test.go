package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// A check loads each tree at most once, and knows how many loads it made and
// how long they took (#2234). Outside a check nothing is counted.
func TestLoadsOfACheck(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	l := binds{ask: lang.Analysis{Argv: []string{"sh", "-c", "sleep 0.05; cat calc.toy"}}}
	c, root := ConfigFrom(nil), t.TempDir()
	c.Listings = &Listings{}
	for _, tc := range []struct {
		calc  string
		loads int
	}{{"one\n", 1}, {"one\n", 1}, {"two\n", 2}} {
		if _, err := Bindings(cached.Files{}, git.Adapter{}, l, c, root, map[string]string{"calc.toy": tc.calc}); err != nil {
			t.Fatal(err)
		}

		loads, took := c.Listings.Loads()

		if least := time.Duration(tc.loads) * 50 * time.Millisecond; loads != tc.loads || took < least || took > time.Minute {
			t.Errorf("%q: %d loads in %s, want %d in %s or more", tc.calc, loads, took, tc.loads, least)
		}
	}
	if loads, took := (*Listings)(nil).Loads(); loads != 0 || took != 0 {
		t.Errorf("outside a check: %d loads in %s, want none", loads, took)
	}
}
