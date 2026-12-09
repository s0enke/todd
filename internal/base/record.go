package base

import "github.com/s0enke/todd/internal/covcache"

// The record lives beside the coverage map, in the user's cache dir.
const recordFile = "last-green.json"

// T0, the tree of the first check, lives beside it until there is a last
// green (Q86, #560).
const t0File = "t0.json"

// Load reads the record of the project at root; ok is false without one:
// missing, broken and unreadable alike, a first run.
func Load(root string) (Record, bool) {
	return covcache.Read[Record](root, recordFile)
}

// Save writes r as the record of the project at root.
func Save(root string, r Record) error {
	return covcache.Write(root, recordFile, r)
}
