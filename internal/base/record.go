package base

import (
	"github.com/s0enke/todd/internal/covcache"
)

// The record lives beside the coverage map, in the user's cache dir.
const recordFile = "last-green.json"

// T0, the tree of the first check, lives beside it until there is a last
// green (Q86, #560); Save removes it.
const t0File = "t0.json"

// The mark that a wide map rerun's hint was given since the last green
// (#1447) lives beside it too; Save removes it.
const wideFile = "wide-hint.json"

// FirstWide marks a wide map rerun of the project at root and says whether
// it is the first since the last green.
func FirstWide(root string) bool {
	if _, ok := covcache.Read[bool](root, wideFile); ok {
		return false
	}
	_ = covcache.Write(root, wideFile, true) // not written: the next wide rerun hints again
	return true
}

// Load reads the record of the project at root; ok is false without one:
// missing, broken and unreadable alike, a first run.
func Load(root string) (Record, bool) {
	return covcache.Read[Record](root, recordFile)
}

// Save writes r as the record of the project at root. T0 goes: a record
// lost later is a first run again (ADR 0011). The wide rerun mark goes
// too: a new red phase starts (#1447).
func Save(root string, r Record) error {
	covcache.Remove(root, t0File)
	covcache.Remove(root, wideFile)
	return covcache.Write(root, recordFile, r)
}
