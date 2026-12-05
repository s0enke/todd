package lang

// Flipper is an adapter that decides, for each old test type the edit gives a
// method, whether a method now makes the type satisfy an interface it did not
// before (#1054, interface flip).
type Flipper interface {
	// FlipCommand asks, for the edited package at dir, whether each old type
	// in methods (old type -> the method names the edit adds to it) flips.
	FlipCommand(dir string, methods map[string][]string) *Analysis
	// ParseFlips reads its stdout and returns the types it proved gain no
	// interface (no flip); a type it marks flip or unknown is left out, and
	// broken output is an error, so the caller treats those types as flips
	// (unknown counts as a flip, the fail-safe).
	ParseFlips(stdout []byte) (map[string]bool, error)
}
