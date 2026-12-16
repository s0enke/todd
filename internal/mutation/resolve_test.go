package mutation

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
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
