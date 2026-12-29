package golang

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"maps"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang/passoneplan"
)

// CutFile is where the helper writes each final verdict as it has it
// (#1732); todd reads it after a run cut off at TODD_MUTATION_TIMEOUT.
func (passOne) CutFile() string {
	return ".todd-passone/verdicts.jsonl"
}

// CutReport is the helper's verdicts file b as a report of those verdicts
// (#1732): the killed, escaped and type-check removed mutants by their
// listing entries, with the tests that caught them (#2134), read as the
// helper's report is. A last line the cut tore off ends the read.
func (passOne) CutReport(b []byte) []byte {
	r := struct {
		Killed   []json.RawMessage `json:"killed"`
		Escaped  []json.RawMessage `json:"escaped"`
		Removed  []json.RawMessage `json:"typeCheckRemovedMutants"`
		CaughtBy map[string]string `json:"caughtBy"`
	}{CaughtBy: map[string]string{}}
	lists := map[string]*[]json.RawMessage{"killed": &r.Killed, "escaped": &r.Escaped, "removed": &r.Removed}
	for d := json.NewDecoder(bytes.NewReader(b)); ; {
		var line struct {
			Verdict string
			Entry   json.RawMessage
			Test    string
		}
		if d.Decode(&line) != nil {
			break
		}
		if l, ok := lists[line.Verdict]; ok {
			*l = append(*l, line.Entry)
		}
		if line.Test != "" {
			var e entry
			_ = json.Unmarshal(line.Entry, &e) // it read with the line
			r.CaughtBy[e.ID] = line.Test
		}
	}
	out, _ := json.Marshal(r)
	return out
}

// CaughtBy reads the helper report's names (#2134): the test that caught each
// mutant, by the mutant's ID. mutago's own report has none.
func (Go) CaughtBy(report []byte) map[string]string {
	var r struct {
		CaughtBy map[string]string `json:"caughtBy"`
	}
	_ = json.Unmarshal(report, &r) // unreadable: no names
	return r.CaughtBy
}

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

// passOneTypes is the helper's go/types source (#1105): it types a non-boolean
// expression site so the planner switches it in a typed closure. It ships
// beside the others and compiles with them as one program.
//
//go:embed passone/types.go
var passOneTypes []byte

// passOneVetArm is the helper's vet source (#1272): after a failed one
// build it maps go vet's findings to the mutants whose arms hold them, which
// fall back to their own builds. It ships beside the others and compiles
// with them as one program.
//
//go:embed passone/vetarm.go
var passOneVetArm []byte

// passOneEmptyIf is the helper's equivalent-mutant source (#1294): the type
// check also removes a mutant that only changes the comparison of an empty
// if. It ships beside the others and compiles with them as one program.
//
//go:embed passone/emptyif.go
var passOneEmptyIf []byte

// passOneTree is the helper's source for the copy of the tree (#1740): a test
// that builds what it runs meets the switched sources on the copy's disk. It
// ships beside the others and compiles with them as one program.
//
//go:embed passone/tree.go
var passOneTree []byte

// passOneReadLog is the helper's source for what each mutant run read
// (#2068). It asks the units helper, which ships beside it in a folder of its
// own. It compiles with the others as one program.
//
//go:embed passone/readlog.go
var passOneReadLog []byte

// MutantReads is what the helper report says that each mutant's runs read
// (#2068). mutago's own report says nothing, and neither does one that an
// older helper wrote: their mutants have no record.
func (Go) MutantReads(report []byte) map[string]*lang.Reads {
	var r struct {
		Reads map[string]*lang.Reads `json:"reads"`
	}
	if json.Unmarshal(report, &r) != nil {
		return nil
	}
	maps.DeleteFunc(r.Reads, func(_ string, read *lang.Reads) bool { return read == nil || read.All })
	return r.Reads
}

// PassOneFingerprint is the fingerprint of every embedded helper file (#1099,
// #1118, #1119, #1128, #1105, #1272, #1294, #1740, #2068): main.go and the plan.go, onebuild.go,
// typecheck.go, astdiff.go, types.go, vetarm.go, emptyif.go, tree.go, readlog.go and units/main.go that ship beside it. The outcome store folds it into the helper report's key, so a
// report an older helper wrote — which the Go toolchain fingerprint does not
// tell apart — is not reused, including when only one of the others changed.
func (Go) PassOneFingerprint() string {
	return fingerprint(map[string][]byte{
		"main.go":       passOneHelper,
		"plan.go":       passOnePlan,
		"onebuild.go":   passOneOneBuild,
		"typecheck.go":  passOneTypeCheck,
		"astdiff.go":    passOneAstDiff,
		"types.go":      passOneTypes,
		"vetarm.go":     passOneVetArm,
		"emptyif.go":    passOneEmptyIf,
		"tree.go":       passOneTree,
		"readlog.go":    passOneReadLog,
		"units/main.go": unitsSrc,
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
	mutated map[string]string // each mutant's mutated file by ID, applied by core (#1137)
	tests   []string          // the selected tests, nil for all the package's
	testsOf [][]string        // each mutant's own tests (#1148), in place of tests
	childOf [][]string        // those of testsOf that reach it through a child process (#1740)
	limit   time.Duration     // the per-mutant limit core sends (#1135)
	limitOf []time.Duration   // each mutant's own limit (#1094), zero: limit
	cpu     time.Duration     // the run's CPU limit (#1439), zero: none
	cpuOf   []time.Duration   // each mutant's own CPU limit (#1439), zero: cpu
	reruns  string            // lang.PassOneRun's Reruns (#1427)
	check   bool              // lang.PassOneRun's CheckOnly (#2130)
}

// PassOneFor builds the pass-one helper from run (#1118): its mutants from
// run.Listing, each mutant's mutated file from run.Mutated, which core applies
// (#1137). Each mutant runs against
// run.Tests (nil: all the package's tests), stopped after run.Limit, the limit
// core sends (#1102, #497, #1135). A run that carries run.Mutants, with
// run.Listing left nil, lists those mutants in the order given, each planned
// against its own Tests at run.Limit (#1148).
func (g Go) PassOneFor(run lang.PassOneRun) lang.Language {
	mutants, _ := g.ParseMutation(run.Listing)
	var r struct{ Killed []json.RawMessage }
	_ = json.Unmarshal(run.Listing, &r)
	p := passOne{Language: g, mutants: mutants, entries: r.Killed, tests: run.Tests, limit: run.Limit, mutated: run.Mutated, cpu: run.CPULimit, reruns: run.Reruns, check: run.CheckOnly}
	for _, pm := range run.Mutants {
		var e entry
		e.Mutator.MutatorName, e.Mutator.OriginalFilePath, e.Mutator.OriginalStartLine = pm.Mutant.Mutator, pm.Mutant.File, pm.Mutant.Line
		e.Diff, e.ID = pm.Mutant.Diff, pm.Mutant.ID
		b, _ := json.Marshal(e)
		p.mutants, p.entries, p.testsOf = append(p.mutants, pm.Mutant), append(p.entries, b), append(p.testsOf, pm.Tests)
		p.childOf = append(p.childOf, pm.ByChild)
		p.limitOf = append(p.limitOf, pm.Limit)
		p.cpuOf = append(p.cpuOf, pm.CPULimit)
	}
	return p
}

// Mutation runs the embedded helper from the shadow root; it reads the report
// the helper writes under .todd-passone.
func (passOne) Mutation(string, []string) ([]string, string) {
	return []string{"go", "run", "./.todd-passone/main.go", "./.todd-passone/plan.go", "./.todd-passone/onebuild.go", "./.todd-passone/typecheck.go", "./.todd-passone/astdiff.go", "./.todd-passone/types.go", "./.todd-passone/vetarm.go", "./.todd-passone/emptyif.go", "./.todd-passone/tree.go", "./.todd-passone/readlog.go"}, ".todd-passone/report.json"
}

// ProgressFile is where the helper writes its progress lines as it runs
// (#1344); todd logs them after the run, whether it ended or was cut off.
func (passOne) ProgressFile() string {
	return ".todd-passone/progress.jsonl"
}

// PassOneStats reads the helper report's per-package counts (#1092, #1118,
// #1119): the reruns, own-build fallbacks, whole-package fallback and
// type-check removals the helper recorded, each removal named through the
// listing-entry mapping (mutants) so todd logs its file, line and mutator, the
// type check's wall time, and its problem when it could not run. Each own-build
// mutant is named the same way, with its fallback kind (#1165). mutago's own
// report omits the fields, so a wrapper-path report reads as the zero stats.
func (Go) PassOneStats(report []byte) lang.PassOneStats {
	var r struct {
		Reruns                  int            `json:"reruns"`
		OwnBuilds               int            `json:"ownBuilds"`
		WholeFallback           bool           `json:"wholeFallback"`
		WholeFallbackOutput     []string       `json:"wholeFallbackOutput"`
		TypeCheckRemoved        int            `json:"typeCheckRemoved"`
		TypeCheckRemovedMutants []entry        `json:"typeCheckRemovedMutants"`
		TypeCheckMs             int64          `json:"typeCheckMs"`
		TypeCheckProblem        string         `json:"typeCheckProblem"`
		VetViews                int            `json:"vetViews"`
		VetMs                   int64          `json:"vetMs"`
		VetFindings             map[string]int `json:"vetFindings"`
		CPULimited              int            `json:"cpuLimited"`
		TimedOut                []entry        `json:"timedOut"`
		OwnBuildMutants         []struct {
			Entry entry  `json:"entry"`
			Kind  string `json:"kind"`
		} `json:"ownBuildMutants"`
	}
	_ = json.Unmarshal(report, &r)
	var removed []lang.PassOneRemoved
	for _, m := range mutants(r.TypeCheckRemovedMutants) {
		removed = append(removed, lang.PassOneRemoved{File: m.File, Line: m.Line, Mutator: m.Mutator, ID: m.ID})
	}
	var own []lang.PassOneOwnBuild
	for _, o := range r.OwnBuildMutants {
		m := mutants([]entry{o.Entry})[0]
		own = append(own, lang.PassOneOwnBuild{File: m.File, Line: m.Line, Mutator: m.Mutator, ID: m.ID, Kind: o.Kind})
	}
	return lang.PassOneStats{
		Reruns: r.Reruns, OwnBuilds: r.OwnBuilds, WholeFallback: r.WholeFallback,
		TypeCheckRemoved: r.TypeCheckRemoved, TypeCheckRemovedMutants: removed, TypeCheckMs: r.TypeCheckMs,
		TypeCheckProblem: r.TypeCheckProblem, OwnBuildMutants: own, WholeFallbackOutput: r.WholeFallbackOutput,
		VetViews: r.VetViews, VetMs: r.VetMs, VetFindings: r.VetFindings,
		CPULimited: r.CPULimited,
		TimedOut:   mutants(r.TimedOut),
	}
}

// MutationFiles are the helper and its inputs, written into the shadow before
// the run (#1090): the embedded helper, config for the package, the run plan at
// the per-mutant limit against the selected tests (#1102) or each mutant against
// its own tests at its own limit when it carries one (#1094), both carried as
// the -run patterns UnitsCommand runs them by (#1148); a run with no selection
// carries no patterns and runs all the package's tests. A mutant's tests that
// reach it through a child process are its child_runs (#1740); with those
// alone, its runs are empty and the helper runs none in-process. Then the listing's
// entries carried verbatim into the report, and each mutant's overlay — the
// mutated file core sent for it (#1137), numbered in listing order, with the
// overlay JSON go's build reads to use it. A mutant core sent none for gets no
// overlay: the helper errors it and todd reruns it alone.
func (p passOne) MutationFiles(pkg string, _ []string) map[string][]byte {
	procs := runtime.GOMAXPROCS(0)
	if p.reruns == "alone" {
		procs = 1 // a rerun alone: nothing beside it (Q77, #1427)
	}
	cfg, _ := json.Marshal(struct {
		Pkg       string
		Workers   int
		Reruns    string // what becomes of a wall timeout (#1427)
		CheckOnly bool
	}{pkg, procs, p.reruns, p.check})
	tests := p.testsOf
	if tests == nil {
		for range p.mutants {
			tests = append(tests, p.tests)
		}
	}
	planned := passoneplan.Plan(p.mutants, tests, p.limit)
	for i, d := range p.limitOf {
		if d != 0 {
			planned[i].LimitMs = d.Milliseconds()
		}
	}
	for i := range planned {
		planned[i].CPULimitMs = p.cpu.Milliseconds()
		if i < len(p.cpuOf) && p.cpuOf[i] != 0 { // else the run's: no mutant runs without one (#1791)
			planned[i].CPULimitMs = p.cpuOf[i].Milliseconds()
		}
	}
	for i, ts := range tests {
		planned[i].Runs = runPatterns(ts)
	}
	for i, child := range p.childOf {
		planned[i].Runs, planned[i].ChildRuns = runPatterns(without(tests[i], child)), runPatterns(child)
	}
	for i, m := range p.mutants {
		if dir := filepath.ToSlash(filepath.Dir(m.File)); dir != pkg {
			planned[i].Pkg = dir // the helper type-checks it there (#1148)
		}
	}
	plan, _ := json.Marshal(planned)
	listing, _ := json.Marshal(p.entries)
	out := map[string][]byte{
		".todd-passone/main.go":       passOneHelper,
		".todd-passone/plan.go":       passOnePlan,
		".todd-passone/onebuild.go":   passOneOneBuild,
		".todd-passone/typecheck.go":  passOneTypeCheck,
		".todd-passone/astdiff.go":    passOneAstDiff,
		".todd-passone/types.go":      passOneTypes,
		".todd-passone/vetarm.go":     passOneVetArm,
		".todd-passone/emptyif.go":    passOneEmptyIf,
		".todd-passone/tree.go":       passOneTree,
		".todd-passone/readlog.go":    passOneReadLog,
		".todd-passone/units/main.go": unitsSrc,
		".todd-passone/config.json":   cfg,
		".todd-passone/plan.json":     plan,
		".todd-passone/listing.json":  listing,
	}
	for i, m := range p.mutants {
		mutated, ok := p.mutated[m.ID]
		if !ok {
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
