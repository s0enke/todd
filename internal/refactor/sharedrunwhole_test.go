package refactor

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A target that names no function is the whole package: joined with another
// file's functions, before or after it, it stays the whole package (#1799).
func TestSharedRunKeepsAWholePackage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": sinceCalc + "ready=1\n"})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
		{Package: ".", Test: "test_ready", Ran: []lang.Block{{File: "calc.toy", From: 7, To: 7}}},
	}}
	sub, ready := editedTests{".", []string{"test_sub"}}, editedTests{".", []string{"test_ready"}}
	for name, edits := range map[string][]editedTests{"functions first": {sub, ready}, "whole first": {ready, sub}} {
		t.Run(name, func(t *testing.T) {
			fake := &sharedRunFake{}

			sharedRun(fake, toy.Toy{}, runner.Config{}, root, map[string]string{}, cov, edits)

			if want := []map[string]cycle.Target{{".": {Whole: true}}}; !reflect.DeepEqual(fake.targets, want) {
				t.Errorf("pass ones of %v, want %v", fake.targets, want)
			}
		})
	}
}
