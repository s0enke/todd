package contract

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// TestOverImplementedSurvivors through SetBy (#1362): at each step the
// catalogue denies as over-implemented, the real mutation tool leaves a
// mutant on a changed line.
func TestOverImplementedSurvivorsBySetBy(t *testing.T) {
	dir, err := corpus.Dir()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, id := range goScenarios(t) {
		if strings.HasPrefix(id, "over-implemented/") {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			sc, err := corpus.Read(dir, id)
			if err != nil {
				t.Fatal(err)
			}
			root, steps := overImplementedFixture(t, dir, id)
			for i, step := range sc.Steps {
				file, content := steps[i].applied(root)
				denied := step.Expect == "deny" && step.Cause == "over-implemented" && step.Pending == ""
				if denied && survivorsByOnChangedLines(t, golang.Go{}, root, file, content) == 0 {
					t.Errorf("step %d: no mutant survives on a changed line, want at least one", i+1)
				}
				if step.Lands() {
					fixture.WriteFile(t, filepath.Join(root, file), content)
				}
			}
		})
	}
}

// fixtureStep is one edit of a corpus fixture.
type fixtureStep struct{ File, Old, New, Append, Write string }

// applied is the step's file and its content after the edit, on root.
func (s fixtureStep) applied(root string) (string, string) {
	old, _ := os.ReadFile(filepath.Join(root, s.File))
	switch {
	case s.Append != "":
		return s.File, string(old) + s.Append
	case s.Old != "":
		return s.File, strings.Replace(string(old), s.Old, s.New, 1)
	}
	return s.File, s.Write
}

// overImplementedFixture is scenario id's committed repo, its base with
// its files over it, and its steps.
func overImplementedFixture(t *testing.T, dir, id string) (string, []fixtureStep) {
	t.Helper()
	var fx struct {
		Base  string
		Files map[string]string
		Steps []fixtureStep
	}
	readCorpus(t, filepath.Join(dir, "go", "fixtures", id+".yaml"), &fx)
	var base struct{ Files map[string]string }
	readCorpus(t, filepath.Join(dir, "go", "base", fx.Base+".yaml"), &base)
	for name, content := range fx.Files {
		base.Files[name] = content
	}
	return fixture.Committed(t, base.Files), fx.Steps
}

// survivorsByOnChangedLines is survivorsOnChangedLines through SetBy: the
// mutants the mutated packages' own tests leave on production lines changed
// since HEAD, with file set to content.
func survivorsByOnChangedLines(t *testing.T, l golang.Go, root, file, content string) int {
	t.Helper()
	scope := cycle.ScopeOfFiles(git.Adapter{}, l, root, cycle.Rev("HEAD"), cycle.ChangedProduction(git.Adapter{}, l, root, cycle.Rev("HEAD"), file, content))
	c := runner.ConfigFrom([]string{"GOFLAGS="})
	s := mutation.BoundSelection(testruntest.MapOf(lang.CoverageMap{}), l, c, root, nil, mutation.SelectionFacts{})
	n := 0
	for pkg, target := range scope.Packages {
		names := target.Funcs
		if target.Whole {
			names = nil
		}
		survivors, problem := mutation.SetBy(runwire.Broker, git.Adapter{}, l, s, c, l.ParseSurvivors, root, pkg, map[string]string{file: content}, names)
		if problem != "" {
			t.Fatal(problem)
		}
		for m := range survivors {
			if changed, ok := scope.Lines[filepath.Clean(m.File)]; ok && (changed == nil || changed[m.Line]) {
				n++
			}
		}
	}
	return n
}
