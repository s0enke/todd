package golang

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// partsOf splits listing, a report.json, into n parts by its mutants'
// checksums, sorted and dealt round robin (#980): part k's .todd-skip lists
// every other part's, the blacklist mutago skips by checksum before it
// drops duplicates. Every mutant list counts (mutatorStats rows are no
// mutants), so a mutant runs in exactly one part.
func partsOf(listing []byte, n int) ([]map[string]string, error) {
	type mutant struct{ Checksum string }
	var r struct{ Killed, Escaped, Errored, NotCovered, Skipped []mutant }
	if err := json.Unmarshal(listing, &r); err != nil {
		return nil, err
	}
	sums := map[string]bool{}
	for _, list := range [][]mutant{r.Killed, r.Escaped, r.Errored, r.NotCovered, r.Skipped} {
		for _, e := range list {
			sums[e.Checksum] = true
		}
	}
	sorted := slices.Sorted(maps.Keys(sums))
	parts := make([]map[string]string, n)
	for k := range parts {
		var skip strings.Builder
		for i, s := range sorted {
			if i%n != k {
				skip.WriteString(s + "\n")
			}
		}
		parts[k] = map[string]string{".todd-skip": skip.String()}
	}
	return parts, nil
}

// skipping is a mutation run argv that blacklists .todd-skip, before its
// package dir, the last argument.
func skipping(argv []string) []string {
	return slices.Insert(slices.Clone(argv), len(argv)-1, "--blacklist=.todd-skip")
}
