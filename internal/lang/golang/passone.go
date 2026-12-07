package golang

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
	"github.com/s0enke/todd/internal/runner"
)

// passOneHelper is the embedded source of todd's pass-one helper (#1090),
// written into the shadow as .todd-passone/main.go and run there.
//
//go:embed passone/main.go
var passOneHelper []byte

// PassOneFingerprint is the sha256 of the embedded helper source (#1099); the
// outcome store folds it into the helper report's key, so a report an older
// helper wrote — which the Go toolchain fingerprint does not tell apart — is
// not reused.
func (Go) PassOneFingerprint() string {
	sum := sha256.Sum256(passOneHelper)
	return hex.EncodeToString(sum[:])
}

// passOne is todd's embedded pass-one helper as a mutator (#1090): its Mutation
// runs the helper from the shadow root, and MutationFiles writes the helper and
// its inputs (the plan, the listing and the mutants' overlays) into the shadow.
type passOne struct {
	lang.Language
	mutants []lang.Mutant
	entries []json.RawMessage
	root    string
	files   map[string]string
	checked bool
	tests   []string      // the selected tests, nil for all the package's
	limit   time.Duration // the per-mutant limit: Q84's for t0, or the selection's
}

// PassOne is l's pass-one helper for a run whose mutants `listing` lists, each
// timed against Q84's limit for t0, with the production in files (or read from
// root for a file files omits) to mutate, and checked set when todd's preamble
// already built the package, ran its tests and self-checked the wrapper (#1090).
func (g Go) PassOne(listing []byte, t0 time.Duration, root string, files map[string]string, checked bool) lang.Language {
	mutants, _ := g.ParseMutation(listing)
	var r struct{ Killed []json.RawMessage }
	_ = json.Unmarshal(listing, &r)
	return passOne{Language: g, mutants: mutants, entries: r.Killed, limit: runner.Limit(t0), root: root, files: files, checked: checked}
}

// WithSelection runs each mutant against only tests, each stopped after limit
// (#1102, #497): the plan then gives every entry these tests and this limit, in
// place of all the package's tests at Q84's limit for t0.
func (p passOne) WithSelection(tests []string, limit time.Duration) lang.Language {
	p.tests, p.limit = tests, limit
	return p
}

// PassOneFor builds the pass-one helper from run (#1118): PassOne for the
// listing and production, then, when run carries a selection, the helper's
// selection of run.Tests at run.Limit.
func (g Go) PassOneFor(run lang.PassOneRun) lang.Language {
	h := g.PassOne(run.Listing, run.T0, run.Root, run.Files, run.Checked)
	if run.Limit != 0 {
		h = h.(passOne).WithSelection(run.Tests, run.Limit)
	}
	return h
}

// Mutation runs the embedded helper from the shadow root; it reads the report
// the helper writes under .todd-passone.
func (passOne) Mutation(string, []string) ([]string, string) {
	return []string{"go", "run", "./.todd-passone/main.go"}, ".todd-passone/report.json"
}

// PassOneReruns is how many mutants the helper reran alone (#1092), read from
// the report's reruns field; mutago's own report omits it, so a wrapper-path
// report is zero.
func (Go) PassOneReruns(report []byte) int {
	var r struct {
		Reruns int `json:"reruns"`
	}
	_ = json.Unmarshal(report, &r)
	return r.Reruns
}

// MutationFiles are the helper and its inputs, written into the shadow before
// the run (#1090): the embedded helper, config for the package, the run plan at
// the per-mutant limit against the selected tests (all the package's tests when
// none are selected, #1102), the listing's entries carried verbatim into the
// report, and each mutant's overlay — its source with the mutant's diff applied,
// numbered in listing order, with the overlay JSON go's build reads to use it.
func (p passOne) MutationFiles(pkg string, _ []string) map[string][]byte {
	procs := runtime.GOMAXPROCS(0)
	cfg, _ := json.Marshal(struct {
		Pkg     string
		Workers int
		Checked bool
	}{pkg, procs, p.checked})
	var tests [][]string
	for range p.mutants {
		tests = append(tests, p.tests)
	}
	plan, _ := json.Marshal(passoneplan.Plan(p.mutants, tests, p.limit))
	listing, _ := json.Marshal(p.entries)
	out := map[string][]byte{
		".todd-passone/main.go":      passOneHelper,
		".todd-passone/config.json":  cfg,
		".todd-passone/plan.json":    plan,
		".todd-passone/listing.json": listing,
	}
	for i, m := range p.mutants {
		src, ok := p.files[m.File]
		if !ok {
			b, _ := os.ReadFile(filepath.Join(p.root, m.File))
			src = string(b)
		}
		mutated, err := judge.ApplyDiff(src, m.Diff)
		if err != nil {
			continue
		}
		n := strconv.Itoa(i + 1)
		over := ".todd-passone/overlays/" + n + ".go"
		out[over] = []byte(mutated)
		ov, _ := json.Marshal(struct{ Replace map[string]string }{map[string]string{m.File: over}})
		out[".todd-passone/overlays/"+n+".json"] = ov
	}
	return out
}
