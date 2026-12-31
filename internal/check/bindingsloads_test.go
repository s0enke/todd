package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// logsLoads is sourceBound whose command for the bindings adds a line to the
// file log: the checksum of the tree that it runs in.
type logsLoads struct {
	sourceBound
	log string
}

func (l logsLoads) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", `cat *.toy | cksum >> "$0"; head -n 1 calc_test.toy`, l.log}}
}

// A check loads the type checker at most once for each tree, and its line in
// the metrics log says how many loads it made and how long they took (#2234).
func TestACheckLoadsEachTreeOnce(t *testing.T) {
	const more = "test_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"
	edited := strings.Replace(sumCode, "$1 + $2", "$2 + $1", 1)
	edit := func(file, content string) func(t *testing.T, l lang.Language, c runner.Config, root string) {
		return func(_ *testing.T, l lang.Language, c runner.Config, root string) {
			Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, file, content)
		}
	}
	for _, tc := range []struct {
		name, line string
		judge      func(t *testing.T, l lang.Language, c runner.Config, root string)
	}{
		{"a production edit", "check", edit("calc.toy", edited)},
		{"a test edit", "check", edit("calc_test.toy", sumTest+more)},
		{"a checkpoint", "checkpoint", func(t *testing.T, l lang.Language, c runner.Config, root string) {
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), edited)
			CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, "HEAD")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := greenAt(t, map[string]string{"calc.toy": sumCode, "calc_test.toy": sumTest})
			l := logsLoads{log: filepath.Join(t.TempDir(), "loads")}
			conf := runner.LoadConfig()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			tc.judge(t, l, conf, root)

			b, _ := os.ReadFile(l.log)
			loads := strings.Fields(strings.ReplaceAll(string(b), " ", "-")) // a line for each load
			slices.Sort(loads)
			if len(loads) == 0 || len(slices.Compact(slices.Clone(loads))) != len(loads) {
				t.Errorf("loads of the trees %q, want one or more and none twice", loads)
			}
			type record struct {
				Msg   string
				Loads *int   `json:"bindings_loads"`
				Ms    *int64 `json:"bindings_ms"`
			}
			data, err := os.ReadFile(conf.Metrics)
			if err != nil {
				t.Fatal(err)
			}
			var lines []record
			for line := range strings.Lines(string(data)) {
				var r record
				if err := json.Unmarshal([]byte(line), &r); err != nil {
					t.Fatal(err)
				}
				if r.Msg == tc.line {
					lines = append(lines, r)
				}
			}
			if len(lines) != 1 || lines[0].Loads == nil || *lines[0].Loads != len(loads) || lines[0].Ms == nil {
				t.Errorf("%s lines %+v, want one with %d loads and their ms", tc.line, lines, len(loads))
			}
		})
	}
}
