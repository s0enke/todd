package golang

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The pass-one helper names the file it writes each final verdict to
// (#1732), and reads that file as a report of those verdicts: killed,
// escaped and type-check removed, each with its listing entry, so a run cut
// off at TODD_MUTATION_TIMEOUT keeps them. A last line the cut tore off
// counts for nothing.
func TestPassOneCutReport(t *testing.T) {
	h, ok := Go{}.PassOneFor(lang.PassOneRun{}).(interface {
		CutFile() string
		CutReport([]byte) []byte
	})
	if !ok || h.CutFile() != ".todd-passone/verdicts.jsonl" {
		t.Fatalf("helper %v names no verdicts file .todd-passone/verdicts.jsonl", ok)
	}
	line := func(v, id string) string {
		return `{"verdict":"` + v + `","entry":{"Mutator":{"MutatorName":"m","OriginalFilePath":"calc/calc.go","OriginalStartLine":3},"Diff":"d","ID":"` + id + `"}}` + "\n"
	}
	file := line("removed", "r") + line("killed", "k") + line("escaped", "e") + `{"verdict":"killed","entry":{"ID":"torn`

	b := h.CutReport([]byte(file))

	ids := func(ms []lang.Mutant) []string {
		var out []string
		for _, m := range ms {
			out = append(out, m.ID)
		}
		return out
	}
	killed, kerr := Go{}.ParseMutation(b)
	survived, serr := Go{}.ParseSurvivors(b)
	removed := Go{}.PassOneStats(b).TypeCheckRemovedMutants
	if kerr != nil || serr != nil || !slices.Equal(ids(killed), []string{"k"}) || !slices.Equal(ids(survived), []string{"e"}) || len(removed) != 1 || removed[0] != (lang.PassOneRemoved{File: "calc/calc.go", Line: 3, Mutator: "m", ID: "r"}) {
		t.Errorf("cut report %s: killed %v (%v), survived %v (%v), removed %v; want k, e and r", b, killed, kerr, survived, serr, removed)
	}
}
