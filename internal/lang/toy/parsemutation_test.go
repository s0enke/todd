package toy

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A record's text is its line as it was, indent included: the mutant's
// diff replaces that line with ":", and applies to the source.
func TestParseMutationReport(t *testing.T) {
	report := []byte("killed calc.toy 2 \techo $(($1 + $2))\nsurvived calc.toy 5 \tx=$1\nkilled calc.toy 6 \techo \"$1\"\n")
	mutant := func(line int, id, diff string) lang.Mutant {
		return lang.Mutant{File: "calc.toy", Line: line, Mutator: "statement/remove", Diff: diff, ID: id}
	}

	killed, kerr := Toy{}.ParseMutation(report)
	survived, serr := Toy{}.ParseSurvivors(report)

	wantKilled := []lang.Mutant{
		mutant(2, "calc.toy:2", "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"),
		mutant(6, "calc.toy:6", "@@ -6 +6 @@\n-\techo \"$1\"\n+:\n"),
	}
	wantSurvived := []lang.Mutant{mutant(5, "calc.toy:5", "@@ -5 +5 @@\n-\tx=$1\n+:\n")}
	if kerr != nil || serr != nil || !reflect.DeepEqual(killed, wantKilled) || !reflect.DeepEqual(survived, wantSurvived) {
		t.Errorf("killed %+v (%v), survived %+v (%v); want %+v, %+v", killed, kerr, survived, serr, wantKilled, wantSurvived)
	}
	src := "add() {\n\techo $(($1 + $2))\n}\n"
	if got, err := judge.ApplyDiff(src, wantKilled[0].Diff); err != nil || got != "add() {\n:\n}\n" {
		t.Errorf("applied: %q (%v), want line 2 removed", got, err)
	}
}
