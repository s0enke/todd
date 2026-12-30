package lang

import "errors"

// ErrNoPackageGraph is the answer of ParseDeps in a language that has no
// package graph: the list of a tree is then no failed one, but says nothing.
var ErrNoPackageGraph = errors.New("the language has no package graph")
