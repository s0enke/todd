package logfile_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/logfile"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/savedby"
)

// everyEvent has an event of each type and its line: the name and the fields,
// without the time, the level and the origin. The readers of the log depend on
// them (#1886).
var everyEvent = []struct {
	event domainevent.Event
	want  string
}{
	{domainevent.AffectedUnitsChosen{Gate: "open", Picked: "proven", LastGreen: 5, Proven: []int{3, 2}, Clone: savedby.Other}, `"affected choice","gate":"open","picked":"proven","last_green":5,"proven":[3,2],"clone":"other"`},
	{domainevent.BashBracketJudged{Route: "tree", Production: 2, Test: 3, GreenBefore: true, Took: 1500 * time.Millisecond}, `"bash bracket","route":"tree","production":2,"test":3,"green_before":true,"refs_moved":false,"put_back":false,"ms":1500`},
	{domainevent.ChangedTestsSinceJudged{Tests: 3, LastGreenMapped: true, MapMs: 40, Took: 1500 * time.Millisecond, Cause: "test-weakened"}, `"changed tests since","tests":3,"last_green_mapped":true,"map_ms":40,"ms":1500,"cause":"test-weakened"`},
	{domainevent.CheckEnded{File: "calc.go", Verdict: "deny", Cause: "no-red", Took: 1500 * time.Millisecond, MutantsOff: true, BindingsLoads: 2, BindingsTook: 3 * time.Second}, `"check","file":"calc.go","verdict":"deny","cause":"no-red","ms":1500,"mutants_off":true,"bindings_loads":2,"bindings_ms":3000`},
	{domainevent.CheckStarted{File: "calc.go", Root: "/calc"}, `"check start","file":"calc.go","root":"/calc"`},
	{domainevent.CheckStoppedAtRed{}, `"stopped at red"`},
	{domainevent.CheckpointEnded{Base: "HEAD", Verdict: "allow", Cause: "green", Took: 1500 * time.Millisecond, MutantsOff: true, BindingsLoads: 2, BindingsTook: 3 * time.Second}, `"checkpoint","base":"HEAD","verdict":"allow","cause":"green","ms":1500,"mutants_off":true,"bindings_loads":2,"bindings_ms":3000`},
	{domainevent.CoverageMapRan{Took: 20 * time.Millisecond, Kind: domainevent.MapFull, Units: 3, Total: 3, Times: &domainevent.MapTimes{
		Build: time.Second, Tests: 2 * time.Second, Sets: 3 * time.Second,
		Packages: []domainevent.PackageTime{{Package: "m/a", Build: 4 * time.Second, List: 5 * time.Second}},
	}}, `"coverage map","ms":20,"cached":"full","units":3,"total":3,"timed_out":false,"build_ms":1000,"tests_ms":2000,"sets_ms":3000,"package_times":[{"package":"m/a","build_ms":4000,"list_ms":5000}]`},
	{domainevent.DeclarationsJudged{Mutants: 9, Settled: 4, Stored: 3, Runs: 2, Took: 1500 * time.Millisecond}, `"declarations","mutants":9,"settled":4,"stored":3,"runs":2,"ms":1500`},
	{domainevent.DetectionMapAsked{Package: "calc", Kept: 1, Again: 2, NewOnly: 3, Unnamed: 4}, `"detection map","package":"calc","kept":1,"again":2,"newOnly":3,"unnamed":4`},
	{domainevent.DetectionMapHit{Key: "reach", Argv: []string{"map", "calc"}, Clone: savedby.Own}, `"store hit","store":"map pass one","key":"reach","argv":["map","calc"],"own_clone":1`},
	{domainevent.DetectionMapKeyNotUsed{Key: "reach", Package: "calc", Function: "add", Mutant: "m1", Why: "no record"}, `"reach key not used","package":"calc","function":"add","mutant":"m1","why":"no record"`},
	{domainevent.DetectionMapMissed{Key: "tree", Argv: []string{"map", "calc"}}, `"store miss","store":"map pass one","key":"tree","argv":["map","calc"]`},
	{domainevent.FirstPassRan{Packages: 5, Reached: 3, Fallback: true}, `"first pass","packages":5,"reached":3,"fallback":true`},
	{domainevent.LastGreenMapBehind{File: "calc_test.toy", Took: 2 * time.Second}, `"last green map behind","file":"calc_test.toy","ms":2000`},
	{domainevent.LastGreenUpstreamMoved{Old: "a1", New: "b2", Files: []string{"a.go", "b.go"}}, `"last green upstream moved","old":"a1","new":"b2","files":["a.go","b.go"]`},
	{domainevent.LostConfirmed{Candidates: 5, Tried: 3, Confirmed: 1, Took: 1500 * time.Millisecond}, `"lost confirm","candidates":5,"tried":3,"confirmed":1,"ms":1500`},
	{domainevent.LostSinceHeld{Missed: 2, Held: 1}, `"lost since held","missed":2,"held":1`},
	{domainevent.MapRefreshed{Took: 1500 * time.Millisecond, Gate: "open", Picked: "proven", Kept: 7, Proven: []int{3, 9}, Clone: savedby.Other}, `"map refresh","ms":1500,"gate":"open","picked":"proven","kept":7,"proven":[3,9],"clone":"other"`},
	{domainevent.MutantBuiltAlone{Package: "calc", File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1", Kind: "const"}, `"pass 1 own build","package":"calc","file":"a.go","line":7,"mutator":"branch/if","id":"m1","kind":"const"`},
	{domainevent.MutantMetPassOne{File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1", Outcome: "killed"}, `"pass 1 mutant","file":"a.go","line":7,"mutator":"branch/if","id":"m1","outcome":"killed"`},
	{domainevent.MutantNeededPassTwo{File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1", Units: 3, Survived: true, Package: "m/a", Test: "TestA", Took: 1500 * time.Millisecond}, `"pass 2 mutant","file":"a.go","line":7,"mutator":"branch/if","id":"m1","units":3,"survived":true,"package":"m/a","test":"TestA","ms":1500`},
	{domainevent.MutantRanInTiers{File: "a.go", Line: 7, ID: "m1", Fast: 2, Slow: 3, SlowRan: true}, `"pass 2 tiers","file":"a.go","line":7,"id":"m1","fast":2,"slow":3,"slow ran":true`},
	{domainevent.MutantRemovedByTypeCheck{Package: "calc", File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1"}, `"pass 1 type-check removed","package":"calc","file":"a.go","line":7,"mutator":"branch/if","id":"m1"`},
	{domainevent.MutantRerunAlone{File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1", Detected: true}, `"pass 1 rerun","file":"a.go","line":7,"mutator":"branch/if","id":"m1","detected":true,"timed out":false`},
	{domainevent.OrderUnknown{Reason: "no order kept", Packages: []string{"a", "b"}}, `"order unknown","reason":"no order kept","packages":["a","b"]`},
	{domainevent.PackageTimed{Package: "calc", ExpectedMs: int64(20), Actual: 1500 * time.Millisecond, Result: "pass", Limit: time.Minute}, `"package time","package":"calc","expected_ms":20,"actual_ms":1500,"result":"pass","limit":"1m0s"`},
	{domainevent.PassOneCaught{Package: "calc", Mutants: 10, Killed: 4, Survived: 3, Removed: 2, Fallback: 1, Problem: "cut"}, `"pass 1 caught","package":"calc","mutants":10,"killed":4,"survived":3,"removed":2,"fallback":1,"problem":"cut"`},
	{domainevent.PassOneFellBackWhole{Package: "calc", Output: "a\nb"}, `"pass 1 whole fallback","package":"calc","output":"a\nb"`},
	{domainevent.PassOneProgressed{Package: "calc", Fields: map[string]any{"event": "start", "mutants": 3}}, `"pass 1 progress","package":"calc","event":"start","mutants":3`},
	{domainevent.PassOneRunPlanned{
		Package: "calc", Shards: 4, Stored: 3, Path: "wrapper", PreambleWhy: "no map",
		Preamble: &domainevent.PreambleTimes{Took: 3 * time.Second, Timed: 2 * time.Second, Own: time.Second},
	}, `"pass 1 run","package":"calc","shards":4,"stored":3,"whole":false,"path":"wrapper","preamble ms":3000,"preamble timed ms":2000,"preamble own ms":1000,"preamble why":"no map"`},
	{domainevent.PassOneStatsRead{
		Package: "calc", Ms: 1, Reruns: 2, OwnBuilds: 3, WholeFallback: true, TypeCheckRemoved: 4, TypeCheckMs: 5,
		TypeCheckProblem: "no types", VetViews: 6, VetMs: 7, VetFindings: map[string]int{"printf": 8}, CPULimited: 9,
	}, `"pass 1 stats","package":"calc","ms":1,"reruns":2,"ownBuilds":3,"wholeFallback":true,"typeCheckRemoved":4,"typeCheckMs":5,"typeCheckProblem":"no types","vetViews":6,"vetMs":7,"vetFindings":{"printf":8},"cpuLimited":9`},
	{domainevent.ProvenMapDecided{Gate: "open", Asked: 2, LastGreenUnits: 100, Ran: 3, Saved: true, Missing: 1}, `"proven map","gate":"open","asked":2,"last_green_units":100,"ran":3,"saved":true,"why":"","missing":1`},
	{domainevent.RerunRan{Units: 4, Result: "red", Took: 1500 * time.Millisecond, Problem: "no docker"}, `"rerun","units":4,"result":"red","ms":1500,"problem":"no docker"`},
	{domainevent.SkipBaseRan{Units: 4, Took: 1500 * time.Millisecond}, `"skip base run","units":4,"ms":1500`},
	{domainevent.StartRan{Result: "red", Cause: "no record", Units: 2, Saved: true, Took: 30 * time.Millisecond}, `"start","result":"red","cause":"no record","units":2,"saved":true,"ms":30`},
	{domainevent.StoreHitOfMutant{Store: "mutant", File: "a.go", Mutant: "m1", Clone: savedby.Other}, `"store hit","store":"mutant","file":"a.go","mutant":"m1","other_clone":1`},
	{domainevent.StoreHitOfPackage{Store: "pass one caught", Package: "calc", Clone: savedby.Other}, `"store hit","store":"pass one caught","package":"calc","other_clone":1`},
	{domainevent.StoreHitOfRun{Store: "report", Argv: []string{"mutate", "calc"}, Clone: savedby.Own}, `"store hit","store":"report","argv":["mutate","calc"],"own_clone":1`},
	{domainevent.StoreHits{Store: "package pass", Hits: []savedby.Clone{savedby.Own, savedby.Other, savedby.Other, savedby.Unknown}, Runs: 5}, `"store hit","store":"package pass","hits":4,"runs":5,"own_clone":1,"other_clone":2`},
	{domainevent.StoreLookupsCounted{Lookups: 7, Took: 1500 * time.Millisecond}, `"store lookups","lookups":7,"ms":1500`},
	{domainevent.StoreMissOfMutant{Store: "map pass two", File: "a.go", Mutant: "m1"}, `"store miss","store":"map pass two","file":"a.go","mutant":"m1"`},
	{domainevent.StoreMissOfPackage{Store: "pass one caught", Package: "calc"}, `"store miss","store":"pass one caught","package":"calc"`},
	{domainevent.StoreMissOfRun{Store: "report", Argv: []string{"mutate", "calc"}}, `"store miss","store":"report","argv":["mutate","calc"]`},
	{domainevent.StoreMissOfTests{Store: "named tests", Runs: 2}, `"store miss","store":"named tests","runs":2`},
	{domainevent.StoredRunTaken{Argv: []string{"go", "test"}, Clone: savedby.Own}, `"stored run","argv":["go","test"],"own_clone":1`},
	{domainevent.StreamLinesSkipped{Package: "calc", Lines: 2}, `"pass 1 skipped lines","package":"calc","lines":2`},
	{domainevent.TestFailed{Package: "calc", Test: "TestAdd", Output: "a\nb", Truncated: 3}, `"failing test","package":"calc","test":"TestAdd","output":"a\nb","truncated":3`},
	{domainevent.TestsSelected{Package: "calc", Whole: "no map"}, `"selection","package":"calc","whole":"no map"`},
	{domainevent.ToolRan{Argv: []string{"go", "test"}, Took: 1500 * time.Millisecond, Exit: 2, TimedOut: true}, `"tool run","argv":["go","test"],"ms":1500,"exit":2,"timed_out":true`},
	{domainevent.ToolStderrKept{Argv: []string{"go", "test"}, Stderr: []string{"a", "b"}}, `"tool stderr","argv":["go","test"],"stderr":["a","b"]`},
}

// origin is the one of each event in these tests.
var origin = domainevent.Origin{CheckID: "c1", Route: "weakened"}

// Each event is its line in the log, with its origin at the end.
func TestFilesWriteTheLineOfEveryEvent(t *testing.T) {
	for _, c := range everyEvent {
		t.Run(nameOf(c.event), func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log.jsonl")

			logfile.Files{Log: log}.Hear(origin, c.event)

			if got, want := written(t, log), `"INFO","msg":`+c.want+`,"check_id":"c1","route":"weakened"}`+"\n"; got != want {
				t.Errorf("line %s\nwant %s", got, want)
			}
		})
	}
}

// The adapter writes what the runner writes for the same event. The cut
// (#1888) deletes this test with the lines of the runner.
func TestFilesWriteWhatTheRunnerWrites(t *testing.T) {
	for _, c := range everyEvent {
		t.Run(nameOf(c.event), func(t *testing.T) {
			dir := t.TempDir()
			now, before := filepath.Join(dir, "now.jsonl"), filepath.Join(dir, "before.jsonl")

			logfile.Files{Log: now}.Hear(origin, c.event)
			runner.Exec{Log: before, CheckID: origin.CheckID, Route: origin.Route}.Emit(c.event)

			if got, want := written(t, now), written(t, before); got != want {
				t.Errorf("line %s\nthe runner writes %s", got, want)
			}
		})
	}
}

// A new event type needs a row in everyEvent.
func TestEveryEventTypeHasARow(t *testing.T) {
	var rows []string
	for _, c := range everyEvent {
		rows = append(rows, nameOf(c.event))
	}
	slices.Sort(rows)

	types := eventTypes(t)

	if len(types) == 0 {
		t.Error("found no event type")
	}
	if got := slices.Compact(rows); !slices.Equal(got, types) {
		t.Errorf("rows of %v\nwant one for each event type: %v", got, types)
	}
}

// nameOf is the name of the type of e, or of the type that e points to.
func nameOf(e domainevent.Event) string { return reflect.Indirect(reflect.ValueOf(e)).Type().Name() }

// written is the text of the file after the time of its first line.
func written(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(b), `,"level":`)
	return rest
}

// eventTypes are the names of the types of package domainevent that implement
// Event, sorted: the type checker tells them.
func eventTypes(t *testing.T) (names []string) {
	t.Helper()
	paths, err := filepath.Glob("../*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	// No importer: the types of the fields stay unknown, and Event does not
	// ask for them.
	conf := types.Config{Error: func(error) {}}
	pkg, _ := conf.Check("domainevent", fset, files, nil)
	event := pkg.Scope().Lookup("Event").Type().Underlying().(*types.Interface)
	for _, name := range pkg.Scope().Names() {
		obj, ok := pkg.Scope().Lookup(name).(*types.TypeName)
		// The methods of *T are those of T and the ones with a pointer receiver.
		if ok && !types.IsInterface(obj.Type()) && types.Implements(types.NewPointer(obj.Type()), event) {
			names = append(names, name)
		}
	}
	return names
}
