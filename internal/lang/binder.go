package lang

// Binder is an adapter that knows which package each name in the code stands
// for (#2228): a changed import can change what a function does, although no
// line of the function changes.
type Binder interface {
	// BindingsCommand asks for the bindings of the tree, with its tests and
	// its dependencies.
	BindingsCommand() *Analysis
	// ParseBindings reads its stdout. An error means no answer.
	ParseBindings(stdout []byte) (Bindings, error)
}

// Bindings are, by file relative to the root and by declaration in it, the
// names that the declaration takes from other packages. A declaration that
// takes none has no entry.
type Bindings map[string]map[string][]Binding

// Binding is a name as the code writes it, in Go x.F behind the import x, and
// the path of the package that it comes from.
type Binding struct{ Name, Path string }
