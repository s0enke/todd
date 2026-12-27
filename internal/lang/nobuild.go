package lang

import "errors"

// ErrNoBuild is wrapped by the error of ParseUnits for a run whose code does
// not build: a fact about the tree, as amber compile-error is (#2044). Only
// toy tells it so far; Go and PHP are #2059.
var ErrNoBuild = errors.New("file does not build")
