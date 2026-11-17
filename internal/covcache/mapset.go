// Package covcache keeps the coverage map between checks and says which of
// its units must run again after the code changed (#145).
package covcache

// Load reads the cache of the project at root; ok is false if there is none
// or it cannot be read.
func Load(root string) (c Cache, ok bool) {
	return Read[Cache](root, "coverage-map.json")
}

// Save writes c as the cache of the project at root.
func Save(root string, c Cache) error {
	return Write(root, "coverage-map.json", c)
}
