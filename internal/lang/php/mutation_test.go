package php

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/judge"
)

const subSrc = "<?php\nfinal class Calc\n{\n    public static function sub(int $a): int\n    {\n        if ($a < 0) {\n            return 0;\n        }\n        return $a;\n    }\n}\n"

// entry is one mutant of subSrc as Infection's JSON log has it: from
// replaced by to on the line, the path absolute.
func entry(mutator string, line int, from, to string) map[string]any {
	return map[string]any{"mutator": map[string]any{
		"mutatorName":        mutator,
		"originalFilePath":   "/w/shadow/src/Calc.php",
		"originalStartLine":  line,
		"originalSourceCode": subSrc,
		"mutatedSourceCode":  strings.Replace(subSrc, from, to, 1),
	}}
}

// report is Mutation's report: Infection's log and the root the run saw.
func report(t *testing.T, log map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"root": "/w/shadow", "log": log})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// ParseSurvivors reads the escaped mutants and those no test ran, by path
// from the root, each with a diff judge.ApplyDiff applies: Infection's own
// diff has no line numbers.
func TestParseSurvivors(t *testing.T) {
	b := report(t, map[string]any{
		"escaped":   []any{entry("LessThan", 6, "$a < 0", "$a <= 0")},
		"uncovered": []any{entry("DecrementInteger", 7, "return 0;", "return -1;")},
		"killed":    []any{entry("ReturnRemoval", 9, "return $a;", "")},
	})

	got, err := PHP{}.ParseSurvivors(b)

	if err != nil || len(got) != 2 {
		t.Fatalf("got %+v, %v, want the escaped and the uncovered mutant", got, err)
	}
	for i, want := range []struct {
		line     int
		mutator  string
		from, to string
	}{{6, "LessThan", "$a < 0", "$a <= 0"}, {7, "DecrementInteger", "return 0;", "return -1;"}} {
		m := got[i]
		mutated, err := judge.ApplyDiff(subSrc, m.Diff)
		if m.File != "src/Calc.php" || m.Line != want.line || m.Mutator != want.mutator || err != nil || mutated != strings.Replace(subSrc, want.from, want.to, 1) {
			t.Errorf("mutant %d: got %+v, applied %q (%v)", i, m, mutated, err)
		}
	}
}
