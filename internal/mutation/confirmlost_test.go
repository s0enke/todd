package mutation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// lostGreen leaves every mutant green, so none is caught: ConfirmLost runs
// each candidate alone and confirms nothing.
type lostGreen struct{ fingerprinted }

func (lostGreen) UnitsCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"true"}
}

func (lostGreen) FirstFailureCommand(func([]lang.Unit) time.Duration, []lang.Unit) []string {
	return []string{"true"}
}

func (lostGreen) Parse([]byte) (lang.Result, string) { return lang.Green, "" }

type lostConfirmLine struct {
	Msg                          string
	Candidates, Tried, Confirmed int
	Ms                           int64
}

func lostConfirmLines(t *testing.T, path string) []lostConfirmLine {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []lostConfirmLine
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var l lostConfirmLine
		if err := d.Decode(&l); err != nil {
			t.Fatal(err)
		}
		if l.Msg == "lost confirm" {
			out = append(out, l)
		}
	}
	return out
}

// ConfirmLost logs one "lost confirm" line with the candidate, tried and
// confirmed counts and the elapsed ms (#549): here three candidates none of
// which stands, so all three are tried and none confirmed.
func TestConfirmLostLogsOneLine(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy": "a() {\n\techo 1\n}\nb() {\n\techo 2\n}\nc() {\n\techo 3\n}\n",
	})
	c := runner.LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	mutant := func(line int) lang.Mutant {
		return lang.Mutant{File: "calc.toy", Line: line, Mutator: "statement/remove", Diff: fmt.Sprintf("@@ -%d +%d @@\n-\techo %d\n+:\n", line, line, (line+1)/3)}
	}
	candidates := []lang.Mutant{mutant(2), mutant(5), mutant(8)}
	units := func(lang.Mutant) []lang.Unit { return []lang.Unit{{Package: ".", Test: "test_x"}} }

	confirmed, problem := ConfirmLost(toddignore.VCS, lostGreen{}, c, root, nil, candidates, units)

	if problem != "" || len(confirmed) != 0 {
		t.Fatalf("confirmed %v, problem %q; want none", confirmed, problem)
	}
	lines := lostConfirmLines(t, c.Metrics)
	if len(lines) != 1 {
		t.Fatalf("got %d lost-confirm lines, want 1", len(lines))
	}
	if l := lines[0]; l.Candidates != 3 || l.Tried != 3 || l.Confirmed != 0 || l.Ms < 0 {
		t.Errorf("got %+v, want candidates 3, tried 3, confirmed 0, an ms", l)
	}
}
