package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
)

// A failure of todd's own is no detection (#2068). In a run alone nothing
// reruns the mutant, and todd's Resolve takes an errored mutant with a diff
// for a second timeout (Q77). So the report of a run alone leaves the mutant
// out, and Resolve says that it has no verdict. In the other modes the mutant
// is errored: todd reruns it. A run that a signal ended is errored in each.
func TestRunAloneGivesNoVerdictOnToddsOwnFailure(t *testing.T) {
	root := recorded(t, "", `[ "$TODD_MUTANT" = 2 ] && exit 87; kill -KILL $$`)
	fixture.WriteFile(t, filepath.Join(root, ".todd-passone", "overlays", "1.json"), "{")
	cases := []struct {
		name, id string
		counts   bool // Resolve takes the run alone for a detection
	}{
		{"a build of its own that todd could not do", "build", false},
		{"a log line lost without a sign", "lost", false},
		{"a signal", "signal", true},
	}
	var plan []mutant
	var listing []entry
	for i, tc := range cases {
		plan = append(plan, mutant{N: i + 1, ID: tc.id, LimitMs: 60000})
		listing = append(listing, raw(`{"id":"`+tc.id+`","diff":"-a\n+b\n"}`))
	}
	reported := func(reruns string) report {
		rr := runnerFor(root, config{Reruns: reruns})
		rr.typeCheck = nil
		rr.oneBuildOutput = func([]mutant, string) (map[int]fallbackKind, string) {
			return map[int]fallbackKind{1: "x"}, ""
		}
		rep, problem := run(plan, listing, "calc", 1, rr)
		if problem != "" {
			t.Fatal(problem)
		}
		return rep
	}

	for _, reruns := range []string{"", "defer"} {
		if got := reported(reruns); !slices.EqualFunc(got.Errored, listing, slices.Equal[entry]) {
			t.Errorf("reruns %q: errored %s, want %s", reruns, got.Errored, listing)
		}
	}
	alone, err := json.Marshal(reported("alone"))
	if err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		queue, err := json.Marshal(report{TimedOut: listing[i : i+1]})
		if err != nil {
			t.Fatal(err)
		}
		_, err = golang.Go{}.Resolve(queue, map[string][]byte{tc.id: alone})
		if none := err != nil && strings.Contains(err.Error(), "has no verdict"); none == tc.counts {
			t.Errorf("%s: Resolve says %v on the report %s; want a detection: %v", tc.name, err, alone, tc.counts)
		}
	}
}
