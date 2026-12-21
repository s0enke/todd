package mutation

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// progressing is scripted with a file of progress lines it writes as it
// runs.
type progressing struct{ scripted }

func (progressing) ProgressFile() string { return "progress.jsonl" }

// A mutation run cut off at its limit leaves its progress lines in the
// metrics (#1344): each as a "pass 1 progress" line of the package.
func TestReportLogsProgressOfACutOffRun(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	c := runner.Config{MutationTimeout: 5 * time.Second, Exec: runner.Exec{Metrics: metrics, KillGrace: time.Millisecond}}
	script := `printf '{"event":"start","mutants":3}\n{"event":"progress","done":2,"buildMs":40,"testMs":9}\n' > progress.jsonl; sleep 30`

	_, problem := Report(toddignore.VCS, toy.Toy{}, progressing{scripted{script: script}}, c, root, ".", nil, nil)

	b, _ := os.ReadFile(metrics)
	var got []map[string]any
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec map[string]any
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec["msg"] == "pass 1 progress" {
			got = append(got, rec)
		}
	}
	if problem == "" || len(got) != 2 || got[0]["mutants"] != 3.0 || got[1]["buildMs"] != 40.0 || got[1]["testMs"] != 9.0 || got[1]["package"] != "." {
		t.Errorf("problem %q, progress lines %v; want the cut-off run's two lines", problem, got)
	}
}
