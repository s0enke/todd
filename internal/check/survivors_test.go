package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang/golang"
	"gopkg.in/yaml.v3"
)

// Layer 2 of the test pyramid (#139): each over-implemented scenario of the
// corpus is replayed in a temp git repo, and at each step the catalogue
// denies as over-implemented, the real mutation tool must leave a mutant on
// a changed line. No binary, no test runs before and after.
func TestOverImplementedSurvivors(t *testing.T) {
	corpus := filepath.Join("..", "..", "testdata", "corpus")
	var catalogue map[string]struct {
		Languages []string
		Steps     []struct{ Expect, Cause, Pending string }
	}
	readCorpus(t, filepath.Join(corpus, "catalogue.yaml"), &catalogue)
	var ids []string
	for id := range catalogue {
		if strings.HasPrefix(id, "over-implemented/") {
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
			readCorpus(t, filepath.Join(corpus, "go", "fixtures", id+".yaml"), &fx)
			var base struct{ Files map[string]string }
			readCorpus(t, filepath.Join(corpus, "go", "base", fx.Base+".yaml"), &base)
			for name, content := range fx.Files {
				base.Files[name] = content
			}
			dir := committed(t, base.Files)
			l := golang.Go{}
			for i, step := range catalogue[id].Steps {
				ch := fx.Steps[i]
				old, _ := os.ReadFile(filepath.Join(dir, ch.File))
				content := ch.Write
				switch {
				case ch.Append != "":
					content = string(old) + ch.Append
				case ch.Old != "":
					content = strings.Replace(string(old), ch.Old, ch.New, 1)
				}
				if step.Expect == "deny" && step.Cause == "over-implemented" && step.Pending == "" {
					if n := survivorsOnChangedLines(t, l, dir, ch.File, content); n == 0 {
						t.Errorf("step %d: no mutant survives on a changed line, want at least one", i+1)
					}
				}
				if step.Expect == "allow" {
					writeFile(t, filepath.Join(dir, ch.File), content)
				}
			}
		})
	}
}

// survivorsOnChangedLines counts the mutants the mutated packages' own tests
// leave on production lines changed since HEAD, with file set to content.
func survivorsOnChangedLines(t *testing.T, l golang.Go, root, file, content string) int {
	t.Helper()
	scope, problem := cycle.ScopeOf(l, root, file, content)
	if problem != "" {
		t.Fatal(problem)
	}
	n := 0
	for pkg, target := range scope.Packages {
		names := target.Funcs
		if target.Whole {
			names = nil
		}
		survivors, problem := mutantSet(l, LoadConfig(), l.ParseSurvivors, root, pkg, map[string]string{file: content}, 30*time.Second, names)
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

// committed writes files into a temp dir and commits them as HEAD.
func committed(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		writeFile(t, filepath.Join(dir, name), content)
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
