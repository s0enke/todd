package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A formatter that changes the edited file after each allowed edit causes no
// start at the next edit (#1701): only the first edit, with no record, makes
// one.
func TestFormatterAfterAnEditCausesNoStart(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	dir, metrics := bashProject(t)
	calc, tests := bashFiles["calc.toy"], bashFiles["calc_test.toy"]
	withSub := tests + "\ntest_sub() {\n\t[ \"$(sub 5 3)\" = 2 ]\n}\n"
	read := 0 // bytes of the metrics file
	for i, step := range []struct{ file, formatted string }{
		{"calc_test.toy", withSub},
		{"calc.toy", calc + "\nsub() {\n\techo $(($1 - $2))\n}\n"},
		{"calc_test.toy", withSub + "\ntest_sub_zero() {\n\t[ \"$(sub 3 3)\" = 0 ]\n}\n"},
	} {
		path := filepath.Join(dir, step.file)
		edit := toolInput{FilePath: path, Content: step.formatted + "\n\n"}

		out, _, _ := mainRun(t, dir, hookPayload(t, "Write", edit), nil, "hook", "pre")

		if strings.Contains(out, `"permissionDecision":"deny"`) {
			t.Fatalf("edit %d: %s; want an allow", i+1, out)
		}
		fixture.WriteFile(t, path, edit.Content)
		fixture.WriteFile(t, path, step.formatted) // the formatter
		mainRun(t, dir, hookPayload(t, "Write", edit), nil, "hook", "post")

		log, err := os.ReadFile(metrics)
		if err != nil {
			t.Fatal(err)
		}
		starts := 0
		for _, line := range strings.Split(strings.TrimSpace(string(log[read:])), "\n") {
			var m map[string]any
			if err := json.Unmarshal([]byte(line), &m); err != nil {
				t.Fatalf("metrics line %q: %v", line, err)
			}
			if m["msg"] == "start" {
				starts++
				t.Logf("edit %d: start %v, cause %v, %v ms", i+1, m["result"], m["cause"], m["ms"])
			}
		}
		read = len(log)
		want := 0
		if i == 0 {
			want = 1
		}
		if starts != want {
			t.Errorf("edit %d: %d starts, want %d", i+1, starts, want)
		}
	}
}
