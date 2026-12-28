package lang

import "errors"

// ErrNoBuild is wrapped by the error of ParseUnits for a run whose code does
// not build: a fact about the tree, as amber compile-error is (#2044). Toy
// tells it, and Go for a tree that todd has not run (UnseenBuilder); PHP is
// #2098.
var ErrNoBuild = errors.New("file does not build")
