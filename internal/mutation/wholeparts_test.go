package mutation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// partResolving is a resolving toy whose whole-package runs split by its
// listing: list, a script that writes the listing (a line "k <id>" per
// mutant), logs "list" to the file log. Part k of n is the ids at k, k+n,
// ... of the sorted listing; its run skips the other ids, listed in the
// file .skip.
type partResolving struct {
	resolving
	list, log string
}

var _ lang.Partitioner = partResolving{}

func (p partResolving) MutantList(string, []string) ([]string, string) {
	return []string{"sh", "-c", fmt.Sprintf("echo list >> %s; %s", p.log, p.list)}, "report"
}

func (partResolving) Parts(listing []byte, n int) ([]map[string]string, error) {
	ids := reportIDs(listing, "k")
	if len(ids) == 0 {
		return nil, fmt.Errorf("no mutant listed")
	}
	slices.Sort(ids)
	parts := make([]map[string]string, n)
	for k := range parts {
		var skip []string
		for i, id := range ids {
			if i%n != k {
				skip = append(skip, id)
			}
		}
		parts[k] = map[string]string{".skip": strings.Join(skip, "\n") + "\n"}
	}
	return parts, nil
}

func (partResolving) Part(argv []string) []string {
	return append(slices.Clone(argv), "skipping")
}

// ParseUnconfirmed: none; an empty part's report is no error.
func (partResolving) ParseUnconfirmed([]byte) ([]lang.Mutant, error) { return nil, nil }

// escaped are report b's escaped mutants; an empty report has none.
func escaped(b []byte) ([]lang.Mutant, error) {
	var ms []lang.Mutant
	for _, id := range reportIDs(b, "e") {
		ms = append(ms, lang.Mutant{ID: id})
	}
	return ms, nil
}

// partsRun is a whole-package mutation run of the mutants A, B, C and V
// (a package-level var's, outside any function, #940): it reports each one
// .skip does not list escaped and logs "run <id>" to the file log, then
// "part <its first argument>".
type partsRun struct {
	lang.Language
	log string
}

func (r partsRun) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", fmt.Sprintf(`: >> report; for id in A B C V; do grep -qx "$id" .skip 2>/dev/null && continue; echo "e $id" >> report; echo "run $id" >> %s; done; echo "part $1" >> %s`, r.log, r.log), "sh"}, "report"
}
