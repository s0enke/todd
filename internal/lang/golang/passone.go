package golang

import (
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// passOne is todd's embedded pass-one helper as a mutator (#1090): its Mutation
// runs the helper from the shadow root, and MutationFiles writes the helper and
// its inputs (the plan, the listing and the mutants' overlays) into the shadow.
type passOne struct {
	lang.Language
}

// PassOne is l's pass-one helper for a run whose mutants `listing` lists, each
// timed against t0's limit, with the production in files (or read from root for
// a file files omits) to mutate, and checked set when todd's preamble already
// built the package, ran its tests and self-checked the wrapper (#1090).
func (g Go) PassOne(listing []byte, t0 time.Duration, root string, files map[string]string, checked bool) lang.Language {
	return passOne{Language: g}
}

// Mutation runs the embedded helper from the shadow root; it reads the report
// the helper writes under .todd-passone.
func (passOne) Mutation(string, []string) ([]string, string) {
	return []string{"go", "run", "./.todd-passone/main.go"}, ".todd-passone/report.json"
}
