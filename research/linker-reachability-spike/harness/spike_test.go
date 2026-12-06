//go:build linkerspike

package covcache_test

// TestSpike asks todd's own rule code what it decides for one edit, without
// running any test: the edit gate (Q85, Q112, Q113) and the coverage map's
// change rules (Q90, Q95, #764, Fallback). Env: SPIKE_BEFORE, SPIKE_AFTER
// (tree roots), SPIKE_FILE (the edited file, relative), SPIKE_PKGS (a file of
// "importpath dir" lines), SPIKE_FLIP (the flip analyzer binary), SPIKE_OUT.
import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/testedit"
)

type report struct {
	File           string
	Kind           string
	CodeUnchanged  bool
	UnusedAddition bool
	Edit           *lang.TestFileEdit `json:",omitempty"`
	Flip           map[string]string  `json:",omitempty"`
	FlipUnused     bool
	Whole          []string
	Dirs           []string
	ChangedBlocks  []lang.Block
	Tests          [][2]string
	RebuildAll     bool
	Fallback       []string
	ImportsChanged bool
	Reached        []string // testedit.Reached without a coverage map: the naming half (#1055's reach)
	ReachedWhole   bool
	TestsInPackage int
	Verdict        string
}

func TestSpike(t *testing.T) {
	before, after, file := os.Getenv("SPIKE_BEFORE"), os.Getenv("SPIKE_AFTER"), os.Getenv("SPIKE_FILE")
	if before == "" {
		t.Skip("spike harness: no SPIKE_BEFORE")
	}
	l := golang.Go{}
	r := report{File: file}
	content, _ := os.ReadFile(filepath.Join(after, file)) // a deleted file reads as ""
	kind := l.Classify(file)
	r.Kind = map[lang.Kind]string{lang.Production: "production", lang.Test: "test", lang.Other: "other"}[kind]
	r.CodeUnchanged = cycle.CodeUnchangedBy(l, before, file, string(content))
	if kind == lang.Test {
		r.UnusedAddition = testedit.UnusedAddition(l, before, file, string(content))
		old, _ := os.ReadFile(filepath.Join(before, file))
		e, _ := testedit.Changes(l, old, content)
		r.Edit = &e
		if len(e.Methoded) > 0 { // what check.flipUnused does, with the analyzer run in the after tree
			in, _ := json.Marshal(map[string]any{"Dir": filepath.Dir(file), "Methods": e.Methoded})
			os.MkdirAll(filepath.Join(after, ".todd-flip"), 0o755)
			os.WriteFile(filepath.Join(after, ".todd-flip", "input.json"), in, 0o644)
			cmd := exec.Command(os.Getenv("SPIKE_FLIP"))
			cmd.Dir = after
			out, _ := cmd.Output()
			json.Unmarshal(out, &r.Flip)
			os.RemoveAll(filepath.Join(after, ".todd-flip")) // not part of the edit: Scan must not see it
			noflip := map[string]bool{}
			for ty, v := range r.Flip {
				noflip[ty] = v == "noflip"
			}
			r.FlipUnused = testedit.FlipUnused(l, before, file, string(content), noflip)
		}
	}
	pkgs := map[string]string{}
	f, _ := os.Open(os.Getenv("SPIKE_PKGS"))
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if p, d, ok := strings.Cut(sc.Text(), " "); ok {
			pkgs[p] = d
		}
	}
	tb, err := covcache.Scan(before, l)
	if err != nil {
		t.Fatal(err)
	}
	ta, err := covcache.Scan(after, l)
	if err != nil {
		t.Fatal(err)
	}
	c := covcache.Cache{Tree: tb, Map: lang.CoverageMap{Packages: pkgs}}
	whole, dirs, changed, tests, all := covcache.Changes(c, ta)
	for k := range whole {
		r.Whole = append(r.Whole, k)
	}
	for k := range dirs {
		r.Dirs = append(r.Dirs, k)
	}
	for k := range tests {
		r.Tests = append(r.Tests, k)
	}
	slices.Sort(r.Whole)
	slices.Sort(r.Dirs)
	r.ChangedBlocks, r.RebuildAll = changed, all
	r.Fallback = covcache.Fallback(c, ta)
	r.ImportsChanged = covcache.ImportsChanged(c, ta)
	if r.Edit != nil { // the tests of the edited file's package, as units with no coverage
		dir := filepath.Dir(file)
		var units []lang.Unit
		pkg := ""
		for p, d := range pkgs {
			if d == filepath.ToSlash(dir) {
				pkg = p
			}
		}
		for f, tf := range tb.Tests {
			if filepath.Dir(f) == dir {
				for name := range tf.Tests {
					units = append(units, lang.Unit{Package: pkg, Test: name})
				}
			}
		}
		r.TestsInPackage = len(units)
		r.Reached, r.ReachedWhole = testedit.Reached(l, units, pkg, before, file, *r.Edit)
	}
	switch {
	case kind == lang.Other:
		r.Verdict = "allow other"
	case r.CodeUnchanged:
		r.Verdict = "no-op: code-unchanged (Q85)"
	case kind == lang.Test && (r.UnusedAddition || r.FlipUnused):
		r.Verdict = "no-op: unused-addition (Q112/Q113)"
	default:
		r.Verdict = "judged"
	}
	b, _ := json.MarshalIndent(r, "", " ")
	os.WriteFile(os.Getenv("SPIKE_OUT"), b, 0o644)
}
