package lang

import "time"

// UnseenBuilder is an adapter whose Units does not tell of every package
// whether it builds: Go's builds only those of the asked units (#2059).
// Without it, Units is asked for an unseen tree too, and tells.
type UnseenBuilder interface {
	// UnitsOfUnseen is Units of a tree that todd has not run: ParseUnits of
	// its output also wraps ErrNoBuild if a package that no asked unit needs
	// does not build.
	UnitsOfUnseen(limit time.Duration, only []Unit) *Analysis
}
