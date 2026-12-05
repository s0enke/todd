package mutation

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// resolving is a toy whose mutation report has a line "<k|e|u> <id>" per
// mutant: killed, escaped or unconfirmed. Its rerun of a mutant runs
// reruns[id], a script that writes the rerun's report, and logs the id to
// the file runs.
type resolving struct {
	fingerprinted
	reruns map[string]string
	runs   string
}

var _ lang.Resolver = resolving{}

// reportIDs are the ids of report b's lines with status s.
func reportIDs(b []byte, s string) []string {
	var ids []string
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if st, id, _ := strings.Cut(line, " "); st == s {
			ids = append(ids, id)
		}
	}
	return ids
}

func (resolving) ParseUnconfirmed(b []byte) ([]lang.Mutant, error) {
	ids := reportIDs(b, "u")
	if len(reportIDs(b, "k"))+len(reportIDs(b, "e")) == 0 {
		return nil, errors.New("every mutant errored")
	}
	var ms []lang.Mutant
	for _, id := range ids {
		ms = append(ms, lang.Mutant{ID: id})
	}
	return ms, nil
}

func (r resolving) Rerun(_ []string, id string) []string {
	return []string{"sh", "-c", fmt.Sprintf("echo %s >> %s; %s", id, r.runs, r.reruns[id])}
}

// Planned: a mutant's run is its Rerun; resolving has no preamble.
func (r resolving) Planned(argv []string, run lang.MutationRun) []string {
	if run.Mutant != "" {
		return r.Rerun(argv, run.Mutant)
	}
	return argv
}

// Resolve: a rerun that wrote k or u detected its mutant, e let it survive.
func (resolving) Resolve(b []byte, reruns map[string][]byte) ([]byte, error) {
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if st, id, _ := strings.Cut(line, " "); st == "u" {
			switch reportIDs(reruns[id], "e") {
			case nil:
				if reportIDs(reruns[id], "k") == nil && reportIDs(reruns[id], "u") == nil {
					return nil, fmt.Errorf("no verdict for %s", id)
				}
				line = "k " + id
			default:
				line = "e " + id
			}
		}
		out = append(out, line)
	}
	return []byte(strings.Join(out, "\n") + "\n"), nil
}

// resolveRun is a mutation run whose script writes the report "report".
type resolveRun struct {
	lang.Language
	script string
}

func (s resolveRun) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", s.script}, "report"
}

// parseStatus reads a resolving report's mutants with status s.
func parseStatus(s string) func([]byte) ([]lang.Mutant, error) {
	return func(b []byte) ([]lang.Mutant, error) {
		if _, err := (resolving{}).ParseUnconfirmed(b); err != nil {
			return nil, err
		}
		var ms []lang.Mutant
		for _, id := range reportIDs(b, s) {
			ms = append(ms, lang.Mutant{ID: id})
		}
		return ms, nil
	}
}

func setIDs(set map[lang.Mutant]bool) []string {
	var ids []string
	for m := range set {
		ids = append(ids, m.ID)
	}
	slices.Sort(ids)
	return ids
}

// Each mutant whose pass-one run told nothing reruns alone (#754): it is
// detected if a test fails or it times out again (Q77), survived if the
// tests pass. The store keeps the resolved report, so the next check
// reruns nothing. A rerun that fails or tells nothing is a problem, and a
// report whose every mutant errored stays the reading's problem (Q101).
func TestSetResolvesUnconfirmed(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	runs := filepath.Join(t.TempDir(), "runs")
	l := resolving{reruns: map[string]string{
		"hang":  "echo 'u hang' > report",
		"slow":  "echo 'e slow' > report",
		"flaky": "echo 'k flaky' > report",
	}, runs: runs}
	tool := resolveRun{script: "printf 'k k1\\ne e1\\nu hang\\nu slow\\nu flaky\\n' > report"}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	for check := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		survived, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, nil)
		if got := setIDs(survived); problem != "" || !slices.Equal(got, []string{"e1", "slow"}) {
			t.Errorf("check %d: survived %q, problem %q; want e1 and slow", check, got, problem)
		}
	}
	if b, _ := os.ReadFile(runs); string(b) != "hang\nslow\nflaky\n" {
		t.Errorf("reruns %q, want hang, slow and flaky once, in the first check", b)
	}

	for _, tc := range []struct{ name, rerun, report, want string }{
		{"rerun fails", "exit 3", "k k1\nu u1\n", "the mutation tool failed (exit 3): "},
		{"rerun tells nothing", "echo 'x u1' > report", "k k1\nu u1\n", "todd could not resolve the unconfirmed mutants (no verdict for u1)"},
		{"every mutant errored", "echo 'k u1' > report", "u u1\n", "todd could not read the mutation report (every mutant errored)"},
	} {
		l := resolving{reruns: map[string]string{"u1": tc.rerun}, runs: filepath.Join(t.TempDir(), "runs")}
		tool := resolveRun{script: fmt.Sprintf("printf '%s' > report", strings.ReplaceAll(tc.report, "\n", "\\n"))}
		c := runner.Config{MutationTimeout: time.Minute}

		_, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, nil)

		if problem != tc.want {
			t.Errorf("%s: problem %q, want %q", tc.name, problem, tc.want)
		}
	}
}
