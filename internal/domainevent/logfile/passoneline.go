package logfile

import (
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/domainevent"
)

// passOneRunFields are the fields of the pass 1 run line. It has the times of
// the preamble only if one ran, and the reason for it only if there is one.
func passOneRunFields(e domainevent.PassOneRunPlanned) []any {
	fields := []any{"package", e.Package, "shards", e.Shards, "stored", e.Stored, "whole", e.Whole, "path", e.Path}
	if p := e.Preamble; p != nil {
		fields = append(fields, "preamble ms", p.Took.Milliseconds(), "preamble timed ms", p.Timed.Milliseconds(), "preamble own ms", p.Own.Milliseconds())
	}
	if e.PreambleWhy != "" {
		fields = append(fields, "preamble why", e.PreambleWhy)
	}
	return fields
}

// progressFields are the fields of the pass 1 progress line: the package,
// then what the helper sent, in the order of the names.
func progressFields(e domainevent.PassOneProgressed) []any {
	fields := []any{"package", e.Package}
	for _, k := range slices.Sorted(maps.Keys(e.Fields)) {
		fields = append(fields, k, e.Fields[k])
	}
	return fields
}
