package golang

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// passOneStdin are the inputs in the document that the pass-one helper of run
// gets on stdin for the package pkg (#1813), each by its name.
func passOneStdin(t *testing.T, run lang.PassOneRun, pkg string) map[string]json.RawMessage {
	t.Helper()
	b := Go{}.PassOneFor(run).(interface {
		MutationStdin(pkg string, funcs []string) []byte
	}).MutationStdin(pkg, nil)
	var in map[string]json.RawMessage
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatalf("the stdin %q: %v", b, err)
	}
	return in
}

// The helper gets its config, its plan and the entries of the listing as one
// document on stdin (#1813).
func TestPassOneStdin(t *testing.T) {
	const entry = `{"ID":"m1","Diff":"d","Mutator":{"OriginalFilePath":"calc/calc.go","OriginalStartLine":3,"MutatorName":"arithmetic/base"},"Other":1}`
	in := passOneStdin(t, lang.PassOneRun{Listing: []byte(`{"killed":[` + entry + `]}`), Limit: 5 * time.Second, Reruns: "alone"}, "calc")

	if got, want := string(in["listing"]), "["+entry+"]"; got != want {
		t.Errorf("listing %s; want the whole entry of m1, %s", got, want)
	}

	if names := slices.Sorted(maps.Keys(in)); !slices.Equal(names, []string{"config", "listing", "plan"}) {
		t.Errorf("inputs %q; want the config, the listing and the plan", names)
	}
	if got, want := string(in["config"]), `{"Pkg":"calc","Workers":1,"Reruns":"alone","CheckOnly":false}`; got != want {
		t.Errorf("config %s; want %s", got, want)
	}
	var plan []struct {
		Mutant  string
		LimitMs int64 `json:"limit_ms"`
	}
	if err := json.Unmarshal(in["plan"], &plan); err != nil || len(plan) != 1 || plan[0].Mutant != "m1" || plan[0].LimitMs != 5000 {
		t.Errorf("plan %s (%v); want m1 at 5000 ms", in["plan"], err)
	}
}

// The config, the plan and the listing are no files (#1813). Beside the sources
// of the helper, only the overlays are: go build takes a path.
func TestPassOneWritesNoInputFile(t *testing.T) {
	run := lang.PassOneRun{Listing: []byte(`{"killed":[{"ID":"m1"}]}`), Mutated: map[string]string{"m1": "package calc\n"}}

	var names []string
	for name := range (Go{}).PassOneFor(run).(filesMutator).MutationFiles("calc", nil) {
		if filepath.Ext(name) != ".go" {
			names = append(names, name)
		}
	}

	if want := []string{".todd-passone/overlays/1.json"}; !slices.Equal(names, want) {
		t.Errorf("files that are no source: %q; want %q", names, want)
	}
}
