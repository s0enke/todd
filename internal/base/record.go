package base

import (
	"github.com/s0enke/todd/internal/cachedir"
)

// The record lives beside the coverage map, in the user's cache dir.
const recordFile = "last-green.json"

// T0, the tree of the first check, lives beside it until there is a last
// green (Q86, #560); Save removes it.
const t0File = "t0.json"

// Load reads the record of the project at root; ok is false without one:
// missing, broken and unreadable alike, a first run.
func Load(root string) (Record, bool) {
	return cachedir.Read[Record](root, recordFile)
}

// Save writes r as the record of the project at root. T0 goes: a record
// lost later is a first run again (ADR 0011). If the write fails, the base
// there stays, T0 too: the map beside it is of its tree (#2080).
func Save(root string, r Record) error {
	if err := cachedir.Write(root, recordFile, r); err != nil {
		return err
	}
	cachedir.Remove(root, t0File)
	return nil
}
