package runner

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// stderrRows are the "tool stderr" lines of the metrics file at path.
func stderrRows(t *testing.T, path string) []map[string]any {
	t.Helper()
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var rows []map[string]any
	for s := bufio.NewScanner(f); s.Scan(); {
		var row map[string]any
		if json.Unmarshal(s.Bytes(), &row) == nil && row["msg"] == "tool stderr" {
			rows = append(rows, row)
		}
	}
	return rows
}

// A run that fails logs the last 50 lines of its stderr, with its argv and
// check id, as a tool run does (#940): the deny's tail is three lines, too
// few to name a failed test. A run that passes logs none.
func TestRunWithinStderrLogsTheTail(t *testing.T) {
	lines := `i=1; while [ $i -le 60 ]; do echo line$i >&2; i=$((i+1)); done`
	var want []any
	for i := 11; i <= 60; i++ {
		want = append(want, fmt.Sprintf("line%d", i))
	}
	for _, tc := range []struct {
		name, script string
		logged       bool
	}{
		{"exit 1 after printing", "echo out; " + lines + "; exit 1", true},
		{"exit 1, nothing printed", lines + "; exit 1", true},
		{"exit 0", lines, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
			argv := []string{"sh", "-c", tc.script}

			_, _, _, _, _ = Exec{Metrics: metrics, CheckID: "c1"}.RunWithinStderr(t.TempDir(), time.Minute, argv)

			rows := stderrRows(t, metrics)
			if !tc.logged {
				if len(rows) != 0 {
					t.Errorf("rows %v, want none", rows)
				}
				return
			}
			if len(rows) != 1 {
				t.Fatalf("%d rows, want one", len(rows))
			}
			got, _ := rows[0]["stderr"].([]any)
			gotArgv, _ := rows[0]["argv"].([]any)
			if !slices.Equal(got, want) || !slices.Equal(gotArgv, []any{"sh", "-c", tc.script}) || rows[0]["check_id"] != "c1" {
				t.Errorf("row %v, want lines 11 to 60, the argv and check id c1", rows[0])
			}
		})
	}
}
