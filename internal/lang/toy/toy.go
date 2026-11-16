// Package toy is a toy language adapter for the core's tests (Q99): its
// runs are sh scripts, no toolchain, so a test of the core runs in
// milliseconds.
package toy

import (
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Toy is the toy adapter. The embedded Language stays nil on purpose: a
// method the toy lacks panics, so a test that needs it fails loudly and
// names it. Add the method then; don't fill the rest in with zeros.
type Toy struct{ lang.Language }

// Classify says what the file at path is.
func (Toy) Classify(path string) lang.Kind {
	switch {
	case strings.HasSuffix(path, "_test.toy"):
		return lang.Test
	case strings.HasSuffix(path, ".toy"):
		return lang.Production
	}
	return lang.Other
}
