package contract

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"gopkg.in/yaml.v3"
)

// Layer 2 of the test pyramid (#139): each over-implemented scenario of the
// corpus is replayed in a temp git repo, and at each step the catalogue
// denies as over-implemented, the real mutation tool must leave a mutant on
// a changed line. No binary, no test runs before and after.
func TestOverImplementedSurvivors(t *testing.T) {
	dir, err := corpus.Dir()
	if err != nil {
		t.Fatal(err)
	}
	var catalogue map[string]struct {
		Languages []string
		Steps     []struct{ Expect, Cause, Pending string }
	}
	readCorpus(t, filepath.Join(dir, "catalogue.yaml"), &catalogue)
	var ids []string
	for id, sc := range catalogue {
		if strings.HasPrefix(id, "over-implemented/") && (len(sc.Languages) == 0 || slices.Contains(sc.Languages, "go")) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			var fx struct {
				Base  string
				Files map[string]string
				Steps []struct{ File, Old, New, Append, Write string }
			}
			readCorpus(t, filepath.Join(dir, "go", "fixtures", id+".yaml"), &fx)
			var base struct{ Files map[string]string }
			readCorpus(t, filepath.Join(dir, "go", "base", fx.Base+".yaml"), &base)
			for name, content := range fx.Files {
				base.Files[name] = content
			}
			root := fixture.Committed(t, base.Files)
			l := golang.Go{}
			for i, step := range catalogue[id].Steps {
				ch := fx.Steps[i]
				old, _ := os.ReadFile(filepath.Join(root, ch.File))
				content := ch.Write
				switch {
				case ch.Append != "":
					content = string(old) + ch.Append
				case ch.Old != "":
					content = strings.Replace(string(old), ch.Old, ch.New, 1)
				}
				if step.Expect == "deny" && step.Cause == "over-implemented" && step.Pending == "" {
					if n := survivorsOnChangedLines(t, l, root, ch.File, content); n == 0 {
						t.Errorf("step %d: no mutant survives on a changed line, want at least one", i+1)
					}
				}
				if step.Expect == "allow" {
					fixture.WriteFile(t, filepath.Join(root, ch.File), content)
				}
			}
		})
	}
}

// survivorsOnChangedLines counts the mutants the mutated packages' own tests
// leave on production lines changed since HEAD, with file set to content.
// GOFLAGS is cleared: the coverage map sets -cover for the tests' own
// builds, never for the tools (#166).
func survivorsOnChangedLines(t *testing.T, l golang.Go, root, file, content string) int {
	t.Helper()
	scope, problem := cycle.ScopeOf(l, root, cycle.Rev("HEAD"), file, content)
	if problem != "" {
		t.Fatal(problem)
	}
	n := 0
	for pkg, target := range scope.Packages {
		names := target.Funcs
		if target.Whole {
			names = nil
		}
		survivors, problem := mutation.Set(l, l, runner.ConfigFrom([]string{"GOFLAGS="}), l.ParseSurvivors, root, pkg, map[string]string{file: content}, names)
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

func readCorpus(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}
