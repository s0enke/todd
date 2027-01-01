package logfile

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/savedby"
)

// The line of each domain event of the mutation runs: its name and its
// fields, all of them, in their order (#1875).
func TestEventLineOfTheMutationRuns(t *testing.T) {
	for name, c := range map[string]struct {
		event domainevent.Event
		want  string
	}{
		"the lost mutants were confirmed": {
			domainevent.LostConfirmed{Candidates: 5, Tried: 3, Confirmed: 1, Took: 1500 * time.Millisecond},
			`["lost confirm","candidates",5,"tried",3,"confirmed",1,"ms",1500]`,
		},
		"the tests of a package were selected": {
			domainevent.TestsSelected{Package: "calc", Whole: "no map"},
			`["selection","package","calc","whole","no map"]`,
		},
		"pass one has the results of a test package": {
			domainevent.PassOneCaught{Package: "calc", Mutants: 10, Killed: 4, Survived: 3, Removed: 2, Fallback: 1, Problem: "cut"},
			`["pass 1 caught","package","calc","mutants",10,"killed",4,"survived",3,"removed",2,"fallback",1,"problem","cut"]`,
		},
		"the counts of a helper report": {
			domainevent.PassOneStatsRead{
				Package: "calc", Ms: 1, Reruns: 2, OwnBuilds: 3, WholeFallback: true, TypeCheckRemoved: 4, TypeCheckMs: 5,
				TypeCheckProblem: "no types", VetViews: 6, VetMs: 7, VetFindings: map[string]int{"printf": 8}, CPULimited: 9,
			},
			`["pass 1 stats","package","calc","ms",1,"reruns",2,"ownBuilds",3,"wholeFallback",true,"typeCheckRemoved",4,"typeCheckMs",5,` +
				`"typeCheckProblem","no types","vetViews",6,"vetMs",7,"vetFindings",{"printf":8},"cpuLimited",9]`,
		},
		"a helper run fell back to the whole package": {
			domainevent.PassOneFellBackWhole{Package: "calc", Output: "a\nb"},
			`["pass 1 whole fallback","package","calc","output","a\nb"]`,
		},
		"the type check removed a mutant": {
			domainevent.MutantRemovedByTypeCheck{Package: "calc", File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1"},
			`["pass 1 type-check removed","package","calc","file","a.go","line",7,"mutator","branch/if","id","m1"]`,
		},
		"a mutant got a build of its own": {
			domainevent.MutantBuiltAlone{Package: "calc", File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1", Kind: "const"},
			`["pass 1 own build","package","calc","file","a.go","line",7,"mutator","branch/if","id","m1","kind","const"]`,
		},
		"a mutant ran again alone": {
			domainevent.MutantRerunAlone{File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1", Detected: true, TimedOut: false},
			`["pass 1 rerun","file","a.go","line",7,"mutator","branch/if","id","m1","detected",true,"timed out",false]`,
		},
		"a mutant met the tests of pass one": {
			domainevent.MutantMetPassOne{File: "a.go", Line: 7, Mutator: "branch/if", ID: "m1", Outcome: "killed"},
			`["pass 1 mutant","file","a.go","line",7,"mutator","branch/if","id","m1","outcome","killed"]`,
		},
		"a mutant met the fast units first": {
			domainevent.MutantRanInTiers{File: "a.go", Line: 7, ID: "m1", Fast: 2, Slow: 3, SlowRan: true},
			`["pass 2 tiers","file","a.go","line",7,"id","m1","fast",2,"slow",3,"slow ran",true]`,
		},
		"the store had the report of a run": {
			domainevent.StoreHitOfRun{Store: "report", Argv: []string{"mutate", "calc"}, Clone: savedby.Own},
			`["store hit","store","report","argv",["mutate","calc"],"own_clone",1]`,
		},
		"the store had a report, not known whose": {
			domainevent.StoreHitOfRun{Store: "report", Argv: []string{"mutate", "calc"}},
			`["store hit","store","report","argv",["mutate","calc"]]`,
		},
		"the store had the report of a package": {
			domainevent.StoreHitOfPackage{Store: "pass one caught", Package: "calc", Clone: savedby.Other},
			`["store hit","store","pass one caught","package","calc","other_clone",1]`,
		},
		"the store had the result of a mutant": {
			domainevent.StoreHitOfMutant{Store: "mutant", File: "a.go", Mutant: "m1", Clone: savedby.Other},
			`["store hit","store","mutant","file","a.go","mutant","m1","other_clone",1]`,
		},
		"an answer of the detection map holds": {
			domainevent.DetectionMapHit{Key: "reach", Argv: []string{"map", "calc"}, Clone: savedby.Own},
			`["store hit","store","map pass one","key","reach","argv",["map","calc"],"own_clone",1]`,
		},
		"the detection map was asked for a package": {
			domainevent.DetectionMapAsked{Package: "calc", Kept: 1, Again: 2, NewOnly: 3, Unnamed: 4},
			`["detection map","package","calc","kept",1,"again",2,"newOnly",3,"unnamed",4]`,
		},
		"lines of a stream were skipped": {
			domainevent.StreamLinesSkipped{Package: "calc", Lines: 2},
			`["pass 1 skipped lines","package","calc","lines",2]`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			msg, args := EventLine(c.event)

			got, err := json.Marshal(append([]any{msg}, args...))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("line %s\nwant %s", got, c.want)
			}
		})
	}
}
