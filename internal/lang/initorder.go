package lang

// InitOrderer is an adapter that knows the order in which the packages of a
// test binary initialize (#2230): a new import between two packages can change
// it, and with it what a test sees, although no line that the test runs
// changes.
type InitOrderer interface {
	// InitOrderCommand asks for the order of the test binary of pkg. It builds
	// the binary and does not run it.
	InitOrderCommand(pkg string) *Analysis
	// ParseInitOrder reads its stdout: the paths of the packages, in order. A
	// package that has nothing to initialize is not among them. An error means
	// no order, and no order means that the order may have changed: never read
	// it as an order that is the same. An empty order is an error too.
	ParseInitOrder(stdout []byte) ([]string, error)
}
