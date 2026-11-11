package mutation

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// recording is a language that records the functions its mutation call
// gets.
type recording struct {
	lang.Language
	funcs *[]string
}

func (r recording) Mutation(dir string, funcs []string) ([]string, string) {
	*r.funcs = funcs
	return r.Language.Mutation(dir, funcs)
}

// vendoring is an adapter with a vendor folder, as PHP's.
type vendoring struct{ lang.Language }

func (vendoring) Vendor() (dir, lock string) { return "vendor", "composer.lock" }

// listingFiles is a mutation run whose report is the names at the top of
// the shadow copy.
type listingFiles struct{ lang.Language }

func (listingFiles) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", "ls > report"}, "report"
}

// An adapter that cannot run only some tests keeps its mutation run
// (#497): PHP's has none yet.
func TestRunningLeavesOtherAdaptersAlone(t *testing.T) {
	var plain lang.Language

	if l := Running(plain, []string{"TestAdd"}, 0); l != plain {
		t.Errorf("got %v, want the adapter unchanged", l)
	}
}

// A mutation run through a wrapper leaves out the vendor folder of the
// real adapter (#477): the exec prefix mounts it, and the wrapper hides
// lang.Vendored.
func TestSetLeavesOutVendorOfRealAdapter(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"vendor/autoload.php": "<?php\n",
		"src/Calc.php":        "<?php\n",
	})
	var listed []string
	parse := func(b []byte) ([]lang.Mutant, error) {
		listed = strings.Fields(string(b))
		return nil, nil
	}

	_, problem := Set(vendoring{}, listingFiles{}, runner.Config{MutationTimeout: "60s"}, parse, root, "src", nil, nil)

	if problem != "" || !slices.Contains(listed, "src") || slices.Contains(listed, "vendor") {
		t.Errorf("shadow copy %q, problem %q; want src without vendor", listed, problem)
	}
}

// The mutation tool gets the functions in sorted order, whatever order they
// were collected in (#347): the same call has the same command, so its
// stored report can be found (#350). nil still means the whole package.
func TestMutationGetsFuncsSorted(t *testing.T) {
	for _, c := range []struct{ funcs, want []string }{
		{[]string{"Zed", "Alpha", "Mid"}, []string{"Alpha", "Mid", "Zed"}},
		{nil, nil},
	} {
		var got []string
		// No TODD_MUTATION_TIMEOUT: the call is made, the tool never runs.
		Set(golang.Go{}, recording{golang.Go{}, &got}, runner.Config{}, nil, t.TempDir(), ".", nil, c.funcs)
		if !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) {
			t.Errorf("%q: the mutation call got %q, want %q", c.funcs, got, c.want)
		}
	}
}

// A mutation-tool call's report is stored (#350): the next check takes it
// and the tool does not run, here under a limit it could not run with.
func TestMutationReportStored(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	l, c := golang.Go{}, runner.LoadConfig()
	c.TestTimeout, c.MutationTimeout, c.Cache = "60s", "60s", t.TempDir()
	set := func() (map[lang.Mutant]bool, string) { // a new check's mutation-tool call
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		return Set(l, l, c, l.ParseMutation, root, ".", nil, []string{"Add"})
	}
	first, problem := set()
	if problem != "" || len(first) == 0 {
		t.Fatalf("first check: %d mutants, problem %q; want TestAdd's kills", len(first), problem)
	}
	c.MutationTimeout = "unparsable"

	second, problem := set()

	if problem != "" || len(second) != len(first) {
		t.Errorf("second check: %d mutants, problem %q; want the first's %d from its stored report", len(second), problem, len(first))
	}
}
