package mutation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// preparing is a shardResolving toy whose runs share a preamble: it logs
// "preamble <argv>" to the file log, then runs script, which leaves the
// file pre with its tests' time in ms. A prepared run logs "prepared
// <argv>" and runs argv.
type preparing struct {
	shardResolving
	log, script string
}

var _ lang.Preparer = preparing{}

func (p preparing) Preamble(argv []string) ([]string, string) {
	return append([]string{"sh", "-c", fmt.Sprintf(`printf 'preamble %%s\n' "$*" >> %s; %s`, p.log, p.script), "sh"}, argv...), "pre"
}

func (p preparing) Prepare(b []byte) (func([]string) []string, time.Duration, error) {
	ms, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		return nil, 0, err
	}
	return func(argv []string) []string {
		return append([]string{"sh", "-c", fmt.Sprintf(`printf 'prepared %%s\n' "$*" >> %s; exec "$@"`, p.log), "sh"}, argv...)
	}, time.Duration(ms) * time.Millisecond, nil
}

func (preparing) Times(b []byte) (time.Duration, time.Duration, error) {
	ms, err := strconv.Atoi(strings.TrimSpace(string(b)))
	return time.Duration(ms) * time.Millisecond, time.Duration(ms) * time.Millisecond, err
}

func (preparing) MutantList(string, []string) ([]string, string) {
	return []string{"sh", "-c", "echo 'k L1' > report"}, "report"
}

// Planned: its shardResolving's rerun, then prepared when a preamble ran.
func (p preparing) Planned(argv []string, run lang.MutationRun) []string {
	argv = p.shardResolving.Planned(argv, run)
	if run.Prepared != nil {
		prepared, _, _ := p.Prepare(run.Prepared)
		argv = prepared(argv)
	}
	return argv
}

// preambleRunLines are the pass 1 run lines of the metrics file path.
func preambleRunLines(t *testing.T, path string) []map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var l map[string]any
		if err := d.Decode(&l); err != nil {
			t.Fatal(err)
		}
		if l["msg"] == "pass 1 run" {
			out = append(out, l)
		}
	}
	return out
}
