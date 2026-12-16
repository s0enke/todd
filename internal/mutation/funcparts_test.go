package mutation

import (
	"fmt"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// funcsListing is a partResolving whose listing logs "list <funcs>", the
// functions it was given.
type funcsListing struct{ partResolving }

func (p funcsListing) MutantList(_ string, funcs []string) ([]string, string) {
	return []string{"sh", "-c", fmt.Sprintf("echo list %s >> %s; %s", strings.Join(funcs, ","), p.log, p.list)}, "report"
}

// skewedRun is a mutation run of the functions it is given (its first
// argument) whose mutants are A1 to A5 of function A and B1 of B: it
// reports each one .skip does not list escaped and logs "run <id>" to the
// file log, then "part <its arguments>".
type skewedRun struct {
	lang.Language
	log string
}

func (r skewedRun) Mutation(_ string, funcs []string) ([]string, string) {
	return []string{"sh", "-c", fmt.Sprintf(`: >> report; for id in A1 A2 A3 A4 A5 B1; do grep -qx "$id" .skip 2>/dev/null && continue; echo "e $id" >> report; echo "run $id" >> %s; done; echo "part $*" >> %s`, r.log, r.log), "sh", strings.Join(funcs, ",")}, "report"
}
