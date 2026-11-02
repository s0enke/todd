package php

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// mutationReport is Mutation's report: Infection's JSON log and the root
// the run saw, as the log's paths are absolute.
type mutationReport struct {
	Root string
	Log  struct{ Escaped, Uncovered []logEntry }
}

type logEntry struct {
	Mutator struct {
		MutatorName, OriginalFilePath, OriginalSourceCode, MutatedSourceCode string
		OriginalStartLine                                                    int
	}
}

// ParseSurvivors reads the report: the escaped mutants and those no test
// ran.
func (PHP) ParseSurvivors(b []byte) ([]lang.Mutant, error) {
	var r mutationReport
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	var out []lang.Mutant
	for _, e := range append(r.Log.Escaped, r.Log.Uncovered...) {
		m := e.Mutator
		out = append(out, lang.Mutant{
			File:    strings.TrimPrefix(m.OriginalFilePath, r.Root+"/"),
			Line:    m.OriginalStartLine,
			Mutator: m.MutatorName,
			Diff:    diff(m.OriginalSourceCode, m.MutatedSourceCode),
		})
	}
	return out, nil
}

// diff is a unified diff from a to b in one hunk without context: the
// lines between their common head and tail. Infection's own diff has no
// line numbers.
func diff(a, b string) string {
	as, bs := strings.SplitAfter(a, "\n"), strings.SplitAfter(b, "\n")
	head := 0
	for head < len(as) && head < len(bs) && as[head] == bs[head] {
		head++
	}
	tail := 0
	for tail < len(as)-head && tail < len(bs)-head && as[len(as)-1-tail] == bs[len(bs)-1-tail] {
		tail++
	}
	var d strings.Builder
	fmt.Fprintf(&d, "@@ -%d +%d @@\n", head+1, head+1)
	for _, l := range as[head : len(as)-tail] {
		d.WriteString("-" + l)
	}
	for _, l := range bs[head : len(bs)-tail] {
		d.WriteString("+" + l)
	}
	return d.String()
}
