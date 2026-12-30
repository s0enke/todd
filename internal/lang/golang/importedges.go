package golang

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"slices"
	"strings"
)

// ParseImportEdges reads DepsCommand's stdout: each package with a test
// binary -> a hash of the imports between the packages that the binary links.
func (Go) ParseImportEdges(stdout []byte) (map[string]string, error) {
	all, err := listPackages(stdout)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for name := range modulePackages(all) {
		binary, ok := all[name+".test"] // go list's name for the test binary
		if !ok {
			continue
		}
		edges := map[string]bool{}
		for _, from := range binary.Deps {
			for _, to := range all[from].Imports {
				edges[from+" -> "+to] = true
			}
		}
		sum := sha256.Sum256([]byte(strings.Join(slices.Sorted(maps.Keys(edges)), "\n")))
		out[name] = hex.EncodeToString(sum[:])
	}
	return out, nil
}
