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

// passOnePlan and passOneOneBuild are the helper's other source files (#1118):
// plan.go switches a package's mutants into one build, onebuild.go assembles
// and runs it. They ship beside main.go and compile with it as one program.
//
//go:embed passone/plan.go
var passOnePlan []byte

//go:embed passone/onebuild.go
var passOneOneBuild []byte

// passOneTypeCheck is the helper's type-check source (#1119): it lists the
// switched package and prunes the mutants that do not compile, so the run
// detects them without a build. It ships beside the others and compiles with
// them as one program.
//
//go:embed passone/typecheck.go
var passOneTypeCheck []byte

// passOneAstDiff is the helper's AST-diff source (#1128): it finds a mutant's
// switch site by walking the original and overlay parse trees down to the
// deepest pair that holds the change. It ships beside the others and compiles
// with them as one program.
//
//go:embed passone/astdiff.go
var passOneAstDiff []byte

// PassOneFingerprint is the fingerprint of every embedded helper file (#1099,
// #1118, #1119, #1128): main.go and the plan.go, onebuild.go, typecheck.go and
// astdiff.go that ship beside it. The outcome store folds it into the helper report's key, so a
// report an older helper wrote — which the Go toolchain fingerprint does not
// tell apart — is not reused, including when only one of the others changed.
func (Go) PassOneFingerprint() string {
	return fingerprint(map[string][]byte{
		"main.go":      passOneHelper,
		"plan.go":      passOnePlan,
		"onebuild.go":  passOneOneBuild,
		"typecheck.go": passOneTypeCheck,
		"astdiff.go":   passOneAstDiff,
	})
}

// fingerprint is the sha256 of the shipped helper files' content (#1118): the
// JSON of the name->content map, whose keys encoding/json sorts, so a change to
// any file's content changes the fingerprint.
func fingerprint(files map[string][]byte) string {
	b, _ := json.Marshal(files)
	sum := sha256.Sum256(b)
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
	testsOf [][]string    // each mutant's own tests (#1148), in place of tests
	limit   time.Duration // the per-mutant limit: Q84's for t0, or the selection's
}

// PassOneFor builds the pass-one helper from run (#1118): its mutants from
// run.Listing, each timed against Q84's limit for run.T0, with the production
// in run.Files (or read from run.Root for a file run.Files omits) to mutate,
// and run.Checked set when todd's preamble already built the package, ran its
// tests and self-checked the wrapper (#1090). A run that carries a selection
// (a non-zero run.Limit) runs each mutant against only run.Tests, each stopped
// after run.Limit (#1102, #497), in place of all the package's tests at Q84's
// limit for run.T0. A run that carries run.Mutants, with run.Listing left nil,
// lists those mutants in the order given, each planned against its own Tests
// at run.Limit (#1148).
func (g Go) PassOneFor(run lang.PassOneRun) lang.Language {
	mutants, _ := g.ParseMutation(run.Listing)
	var r struct{ Killed []json.RawMessage }
	_ = json.Unmarshal(run.Listing, &r)
	p := passOne{Language: g, mutants: mutants, entries: r.Killed, limit: runner.Limit(run.T0), root: run.Root, files: run.Files, checked: run.Checked}
	if run.Limit != 0 {
		p.tests, p.limit = run.Tests, run.Limit
	}
	for _, pm := range run.Mutants {
		var e entry
		e.Mutator.MutatorName, e.Mutator.OriginalFilePath, e.Mutator.OriginalStartLine = pm.Mutant.Mutator, pm.Mutant.File, pm.Mutant.Line
		e.Diff, e.ID = pm.Mutant.Diff, pm.Mutant.ID
		b, _ := json.Marshal(e)
		p.mutants, p.entries, p.testsOf = append(p.mutants, pm.Mutant), append(p.entries, b), append(p.testsOf, pm.Tests)
	}
	return p
}

// Mutation runs the embedded helper from the shadow root; it reads the report
// the helper writes under .todd-passone.
func (passOne) Mutation(string, []string) ([]string, string) {
	return []string{"go", "run", "./.todd-passone/main.go", "./.todd-passone/plan.go", "./.todd-passone/onebuild.go", "./.todd-passone/typecheck.go", "./.todd-passone/astdiff.go"}, ".todd-passone/report.json"
}

// PassOneStats reads the helper report's per-package counts (#1092, #1118,
// #1119): the reruns, own-build fallbacks, whole-package fallback and
// type-check removals the helper recorded, each removal named through the
// listing-entry mapping (mutants) so todd logs its file, line and mutator, the
// type check's wall time, and its problem when it could not run. mutago's own
// report omits the fields, so a wrapper-path report reads as the zero stats.
func (Go) PassOneStats(report []byte) lang.PassOneStats {
	var r struct {
		Reruns                  int     `json:"reruns"`
		OwnBuilds               int     `json:"ownBuilds"`
		WholeFallback           bool    `json:"wholeFallback"`
		TypeCheckRemoved        int     `json:"typeCheckRemoved"`
		TypeCheckRemovedMutants []entry `json:"typeCheckRemovedMutants"`
		TypeCheckMs             int64   `json:"typeCheckMs"`
		TypeCheckProblem        string  `json:"typeCheckProblem"`
	}
	_ = json.Unmarshal(report, &r)
	var removed []lang.PassOneRemoved
	for _, m := range mutants(r.TypeCheckRemovedMutants) {
		removed = append(removed, lang.PassOneRemoved{File: m.File, Line: m.Line, Mutator: m.Mutator, ID: m.ID})
	}
	return lang.PassOneStats{
		Reruns: r.Reruns, OwnBuilds: r.OwnBuilds, WholeFallback: r.WholeFallback,
		TypeCheckRemoved: r.TypeCheckRemoved, TypeCheckRemovedMutants: removed, TypeCheckMs: r.TypeCheckMs,
		TypeCheckProblem: r.TypeCheckProblem,
	}
}

// MutationFiles are the helper and its inputs, written into the shadow before
// the run (#1090): the embedded helper, config for the package, the run plan at
// the per-mutant limit against the selected tests (#1102) or each mutant against
// its own tests, both carried as the -run patterns UnitsCommand runs them by
// (#1148); a run with no selection carries no patterns and runs all the
// package's tests. Then the listing's entries carried verbatim into the
// report, and each mutant's overlay — its source with the mutant's diff applied,
// numbered in listing order, with the overlay JSON go's build reads to use it.
func (p passOne) MutationFiles(pkg string, _ []string) map[string][]byte {
	procs := runtime.GOMAXPROCS(0)
	cfg, _ := json.Marshal(struct {
		Pkg     string
		Workers int
		Checked bool
	}{pkg, procs, p.checked})
	tests := p.testsOf
	if tests == nil {
		for range p.mutants {
			tests = append(tests, p.tests)
		}
	}
	planned := passoneplan.Plan(p.mutants, tests, p.limit)
	for i, ts := range tests {
		planned[i].Runs = runPatterns(ts)
	}
	for i, m := range p.mutants {
		if dir := filepath.ToSlash(filepath.Dir(m.File)); dir != pkg {
			planned[i].Pkg = dir // the helper type-checks it there (#1148)
		}
	}
	plan, _ := json.Marshal(planned)
	listing, _ := json.Marshal(p.entries)
	out := map[string][]byte{
		".todd-passone/main.go":      passOneHelper,
		".todd-passone/plan.go":      passOnePlan,
		".todd-passone/onebuild.go":  passOneOneBuild,
		".todd-passone/typecheck.go": passOneTypeCheck,
		".todd-passone/astdiff.go":   passOneAstDiff,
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
