package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// With the tests checked and a time limit and a CPU limit for the mutant, no
// test command comes before the first mutant (#1790). Without them, the
// helper runs the tests twice itself: for the baseline and for its CPU time.
// The plan has no child tests: those still run once with no mutant, in the
// copy of the tree (#1740).
// The fake go command logs each `go test` that runs tests, and builds a test
// binary that logs its own run and fails.
func TestPassOneRunsNoTestsBeforeTheFirstMutant(t *testing.T) {
	const mutantRun = "the mutant's run"
	for _, tc := range []struct {
		name, config, plan string
		want               []string
	}{
		{"checked, with both limits", `{"Pkg":"calc","Workers":1,"Checked":true,"CPULimit":true}`, `[{"n":1,"mutant":"minus","limit_ms":60000,"cpu_limit_ms":30000}]`, []string{mutantRun}},
		{"not checked, no CPU limit", `{"Pkg":"calc","Workers":1,"CPULimit":true}`, `[{"n":1,"mutant":"minus","limit_ms":60000}]`, []string{"go test ./calc", "baseline:", mutantRun}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, bin := t.TempDir(), t.TempDir()
			log, binary := filepath.Join(bin, "log"), filepath.Join(bin, "binary")
			for path, content := range map[string]string{
				filepath.Join(root, "calc/calc.go"):                  "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
				filepath.Join(root, ".todd-passone/overlays/1.go"):   "package calc\n\nfunc Add(a, b int) int { return a - b }\n",
				filepath.Join(root, ".todd-passone/overlays/1.json"): `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
				filepath.Join(root, ".todd-passone/config.json"):     tc.config,
				filepath.Join(root, ".todd-passone/plan.json"):       tc.plan,
				filepath.Join(root, ".todd-passone/listing.json"):    `[{"ID":"minus","Diff":"d1"}]`,
				filepath.Join(root, ".todd-passone/bin/x"):           "",
				binary: "#!/bin/sh\necho \"${0##*/}:$TODD_MUTANT\" >> '" + log + "'\n[ \"${0##*/}\" = baseline ]\n",
				filepath.Join(bin, "go"): "#!/bin/sh\ncase \"$1 $2\" in\n\"test -c\") for a; do [ \"$prev\" = -o ] && cp '" + binary + "' \"$a\"; prev=$a; done; exit 0 ;;\n" +
					"test*) echo \"go $*\" >> '" + log + "' ;;\n*) exit 1 ;;\nesac\n",
			} {
				writeExecutable(t, path, content)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("TODD_MUTANT", "")
			t.Chdir(root)

			main()

			b, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Split(strings.TrimSpace(string(b)), "\n")
			for i, line := range got {
				if line == "onebuild:1" || line == "1:" { // in the one build, or in its own
					got[i] = mutantRun
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("test commands %q, want %q", got, tc.want)
			}
			var rep report
			if b, err = os.ReadFile(".todd-passone/report.json"); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &rep); err != nil || len(rep.Killed) != 1 {
				t.Errorf("report %s, %v; want the mutant killed", b, err)
			}
		})
	}
}

func writeExecutable(t *testing.T, path string, content string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}
