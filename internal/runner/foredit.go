package runner

import (
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// ForEdit is c as a check judges an edit of the project at root with: its
// deadline from now, an outcome store, its listings, its coverage map
// questions in flight, its run that maps the last green, HEAD as the base,
// and the root for the exec prefix.
func ForEdit(c Config, l lang.Language, root string) Config {
	c.Until = time.Now().Add(c.Deadline)
	c.CheckID = time.Now().Format(time.RFC3339Nano) // its lines join to its own (#802)
	c.Outcomes = &OutcomeCache{Lang: l, Root: root}
	c.Listings = &Listings{}
	c.Flight = &Flight{}
	c.LastGreenMap = &Attempt{}
	c.Base = "HEAD"
	c.T0 = true // without a record (#560)
	c = WithRoot(c, root)
	return c
}

// WithRoot is c that gives the exec prefix the project root as TODD_ROOT,
// e.g. to mount vendor/ into the shadow copy (#287). A root c has stays:
// CheckTreeOf's project, not the dir of its tree (#280).
func WithRoot(c Config, root string) Config {
	if slices.ContainsFunc(c.Env, func(kv string) bool { return strings.HasPrefix(kv, "TODD_ROOT=") }) {
		return c
	}
	abs, _ := filepath.Abs(root) // ponytail: no working dir, no root; the prefix sees TODD_ROOT=
	c.Env = append(slices.Clip(c.Env), "TODD_ROOT="+abs)
	return c
}
