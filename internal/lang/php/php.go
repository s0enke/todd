// Package php is the PHP language adapter, for Codeception 5 projects.
package php

import "github.com/s0enke/todd/internal/lang"

// PHP is the PHP language adapter.
type PHP struct{}

// parse reads Codeception's JUnit XML.
func parse(junit []byte) (lang.Result, string) {
	return lang.Red, ""
}
