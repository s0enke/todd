package cached

import (
	"maps"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/testrun"
)

// reads is a rule of a caller: each report reads but one that says "broken".
func reads(report []byte) bool { return string(report) != "broken" }

// toolRun is a run of the tool on the functions of fn.
func toolRun(fn string) testrun.MutationRun { return testrun.ToolRun{Argv: []string{"mutate", fn}} }

// gives is the report of a run that ended well.
func gives(report string) testrun.Report { return testrun.Report{Bytes: []byte(report)} }

// stored is a report from an earlier run.
func stored(report string) testrun.Report {
	return testrun.Report{Bytes: []byte(report), Stored: true}
}

// The key of each run is a contract with the stores on disk (#1596): it is
// spelled here as the stores in use hold it. The line of a miss names the run.
func TestReportKeys(t *testing.T) {
	t.Parallel()
	mutate := []string{"mutate", "p"}
	for _, tc := range []struct {
		name string
		run  testrun.MutationRun
		key  []string
		line string
	}{
		{"the tool", testrun.ToolRun{Argv: mutate}, mutate,
			"store miss [store report argv [mutate p]]"},
		{"a part of the mutants", testrun.ToolRun{Argv: mutate, Part: 0, Parts: 4}, []string{"mutate", "p", "part 0/4 deal 2"},
			"store miss [store report argv [mutate p part 0/4 deal 2]]"},
		{"the helper", testrun.HelperRun{Argv: mutate, Fingerprint: "fp"}, []string{"mutate", "p", "pass-one helper fp"},
			"store miss [store report argv [mutate p pass-one helper fp]]"},
		{"the helper, planned", testrun.HelperRun{Argv: mutate, Fingerprint: "fp", Planned: true}, []string{"mutate", "p", "pass-one helper fp planned"},
			"store miss [store report argv [mutate p pass-one helper fp planned]]"},
		{"the helper, in part", testrun.HelperRun{Argv: mutate, Fingerprint: "fp", Kept: map[string]bool{"a": true}, Only: map[string][]string{"b": {"TestB"}}},
			[]string{"mutate", "p", "pass-one helper fp", "spared f73f1ee70134586928c226a162277d6b85cd54b0e26943ca96718b111943dee3"},
			"store miss [store report argv [mutate p pass-one helper fp spared f73f1ee70134586928c226a162277d6b85cd54b0e26943ca96718b111943dee3]]"},
		{"the helper, one mutant kept", testrun.HelperRun{Argv: mutate, Fingerprint: "fp", Kept: map[string]bool{"a": true}},
			[]string{"mutate", "p", "pass-one helper fp", "spared 532b6a086601f3cf8d8ac8aa782b6d3a6711a28c3a6a01b64c0e1ab9c9ab548c"},
			"store miss [store report argv [mutate p pass-one helper fp spared 532b6a086601f3cf8d8ac8aa782b6d3a6711a28c3a6a01b64c0e1ab9c9ab548c]]"},
		{"a type check", testrun.CheckRun{Argv: mutate, Fingerprint: "fp"}, []string{"mutate", "p", "pass-one check fp"},
			"store miss [store report argv [mutate p pass-one check fp]]"},
		{"chosen mutants", testrun.CaughtRun{Fingerprint: "fp", Package: "p", Tests: map[string][]string{"m2": {"TestB", "TestA"}, "m1": {"TestC"}}},
			[]string{"pass-one caught", "fp", "p", "m1", "TestC", "m2", "TestA TestB"},
			"store miss [store pass one caught package p]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, lines := checkOf(t)
			r := Reports{Check: c, Run: func(testrun.ReportQ) testrun.ReportA { return testrun.ReportA{gives("new")} }}

			r.Report(testrun.ReportQ{Root: c.Root, Runs: []testrun.MutationRun{tc.run}, Keep: reads})

			if b, _, _ := c.Store().ReportFrom(nil, argv(tc.key...)); string(b) != "new" {
				t.Errorf("%q is stored under %q; want the report of the run", b, tc.key)
			}
			if want := []string{tc.line}; !reflect.DeepEqual(*lines, want) {
				t.Errorf("lines %q; want %q", *lines, want)
			}
		})
	}
}

// The line of a stored report of chosen mutants names the package: its key
// would be long.
func TestReportsNamesThePackageOfAStoredReportOfChosenMutants(t *testing.T) {
	t.Parallel()
	c, lines := checkOf(t)
	c.Store().PutReport(nil, argv("pass-one caught", "fp", "p", "m", "TestA"), []byte("old"))
	run := testrun.CaughtRun{Fingerprint: "fp", Package: "p", Tests: map[string][]string{"m": {"TestA"}}}

	got := Reports{Check: c}.Report(testrun.ReportQ{Root: c.Root, Runs: []testrun.MutationRun{run}, Keep: reads})

	if want := (testrun.ReportA{stored("old")}); !reflect.DeepEqual(got, want) {
		t.Errorf("answer %+v; want %+v", got, want)
	}
	if want := []string{"store hit [store pass one caught package p own_clone 1]"}; !reflect.DeepEqual(*lines, want) {
		t.Errorf("lines %q; want %q", *lines, want)
	}
}

// A key leaves the order of the caller's tests as it is.
func TestReportKeyKeepsTheTestsOfTheCaller(t *testing.T) {
	t.Parallel()
	tests := []string{"TestB", "TestA"}

	reportKey(testrun.CaughtRun{Tests: map[string][]string{"m": tests}})

	if want := []string{"TestB", "TestA"}; !reflect.DeepEqual(tests, want) {
		t.Errorf("the tests are %q; want %q", tests, want)
	}
}

// Reports takes the stored report of each run and asks for the rest only, for
// nothing if each has one. It stores what the caller's rule keeps, nothing of
// a run that failed or was cut. A stored report that the caller cannot read
// ends the question: nothing runs. A confirmation run (Q89) and another root's
// tree (#1295) take no stored report, and the latter stores none.
func TestReportsRunsOnlyWhatIsNotStored(t *testing.T) {
	t.Parallel()
	type reports = map[string]string // by function
	a, b := toolRun("a"), toolRun("b")
	for _, tc := range []struct {
		name   string
		change func(*Check, *testrun.ReportQ)
		stored reports
		run    testrun.ReportA
		asked  []testrun.MutationRun
		want   testrun.ReportA
		after  reports
		lines  []string
	}{
		{"none stored", nil, nil,
			testrun.ReportA{gives("new a"), gives("new b")}, []testrun.MutationRun{a, b},
			testrun.ReportA{gives("new a"), gives("new b")}, reports{"a": "new a", "b": "new b"},
			[]string{"store miss [store report argv [mutate a]]", "store miss [store report argv [mutate b]]"}},
		{"a part stored", nil, reports{"a": "old a"},
			testrun.ReportA{gives("new b")}, []testrun.MutationRun{b},
			testrun.ReportA{stored("old a"), gives("new b")}, reports{"a": "old a", "b": "new b"},
			[]string{"store hit [store report argv [mutate a] own_clone 1]", "store miss [store report argv [mutate b]]"}},
		{"each stored", nil, reports{"a": "old a", "b": "old b"},
			nil, nil,
			testrun.ReportA{stored("old a"), stored("old b")}, reports{"a": "old a", "b": "old b"},
			[]string{"store hit [store report argv [mutate a] own_clone 1]", "store hit [store report argv [mutate b] own_clone 1]"}},
		{"a stored report that does not read", nil, reports{"a": "broken"},
			nil, nil,
			testrun.ReportA{stored("broken"), {}}, reports{"a": "broken"},
			[]string{"store hit [store report argv [mutate a] own_clone 1]"}},
		{"a new report that does not read", nil, nil,
			testrun.ReportA{gives("broken"), gives("new b")}, []testrun.MutationRun{a, b},
			testrun.ReportA{gives("broken"), gives("new b")}, reports{"b": "new b"},
			[]string{"store miss [store report argv [mutate a]]", "store miss [store report argv [mutate b]]"}},
		{"a run that was cut, and one with no report", nil, nil,
			testrun.ReportA{{Bytes: []byte("half"), Problem: "cut"}, {}}, []testrun.MutationRun{a, b},
			testrun.ReportA{{Bytes: []byte("half"), Problem: "cut"}, {}}, reports{},
			[]string{"store miss [store report argv [mutate a]]", "store miss [store report argv [mutate b]]"}},
		{"a confirmation run", func(c *Check, _ *testrun.ReportQ) { c.Confirm = true }, reports{"a": "old a"},
			testrun.ReportA{gives("new a"), gives("new b")}, []testrun.MutationRun{a, b},
			testrun.ReportA{gives("new a"), gives("new b")}, reports{"a": "new a", "b": "new b"}, nil},
		{"another root", func(_ *Check, q *testrun.ReportQ) { q.Root = "/other" }, reports{"a": "old a"},
			testrun.ReportA{gives("new a"), gives("new b")}, []testrun.MutationRun{a, b},
			testrun.ReportA{gives("new a"), gives("new b")}, reports{"a": "old a"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, lines := checkOf(t)
			for fn, report := range tc.stored {
				c.Store().PutReport(nil, argv("mutate", fn), []byte(report))
			}
			q := testrun.ReportQ{Root: c.Root, Runs: []testrun.MutationRun{a, b}, Keep: reads}
			store := c.Store()
			if tc.change != nil {
				tc.change(&c, &q)
			}
			var asked []testrun.MutationRun
			r := Reports{Check: c, Run: func(q testrun.ReportQ) testrun.ReportA {
				asked = append(asked, q.Runs...)
				return tc.run
			}}

			got := r.Report(q)

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("answer %+v; want %+v", got, tc.want)
			}
			if !reflect.DeepEqual(asked, tc.asked) {
				t.Errorf("ran %v; want %v", asked, tc.asked)
			}
			after := reports{}
			for _, fn := range []string{"a", "b"} {
				if b, _, ok := store.ReportFrom(nil, argv("mutate", fn)); ok {
					after[fn] = string(b)
				}
			}
			if !reflect.DeepEqual(after, tc.after) {
				t.Errorf("stored %q; want %q", after, tc.after)
			}
			if !reflect.DeepEqual(*lines, tc.lines) {
				t.Errorf("lines %q; want %q", *lines, tc.lines)
			}
		})
	}
}

// Without a store each run is asked for, and no line says that one was missed.
func TestReportsWithoutAStore(t *testing.T) {
	t.Parallel()
	for name, store := range map[string]func() *outcomes.Check{
		"no store":                   nil,
		"a store that did not start": func() *outcomes.Check { return nil },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c, lines := checkOf(t)
			c.Store = store
			r := Reports{Check: c, Run: func(testrun.ReportQ) testrun.ReportA { return testrun.ReportA{gives("new")} }}

			got := r.Report(testrun.ReportQ{Root: c.Root, View: &testrun.View{Without: isTest}, Runs: []testrun.MutationRun{toolRun("a")}, Keep: reads})

			if want := (testrun.ReportA{gives("new")}); !reflect.DeepEqual(got, want) {
				t.Errorf("answer %+v; want %+v", got, want)
			}
			if len(*lines) > 0 {
				t.Errorf("lines %q; want none", *lines)
			}
		})
	}
}

// The report of a run in part is taken under its own key, and before it that
// of the whole run, which has each mutant of it too (#2135). Such a question
// logs one line, of the key that gave the report.
func TestReportsTakesTheWholeRunForARunInPart(t *testing.T) {
	t.Parallel()
	part := testrun.HelperRun{Argv: []string{"mutate"}, Fingerprint: "fp", Kept: map[string]bool{"a": true}, Only: map[string][]string{"b": {"TestB"}}}
	whole := []string{"mutate", "pass-one helper fp"}
	own := append(whole[:2:2], "spared f73f1ee70134586928c226a162277d6b85cd54b0e26943ca96718b111943dee3")
	for _, tc := range []struct {
		name   string
		stored map[string][]string // the key by report
		want   string
		line   string
	}{
		{"both stored", map[string][]string{"whole": whole, "part": own}, "whole",
			"store hit [store report argv [" + strings.Join(whole, " ") + "] own_clone 1]"},
		{"the part stored", map[string][]string{"part": own}, "part",
			"store hit [store report argv [" + strings.Join(own, " ") + "] own_clone 1]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, lines := checkOf(t)
			for report, key := range tc.stored {
				c.Store().PutReport(nil, argv(key...), []byte(report))
			}

			got := Reports{Check: c}.Report(testrun.ReportQ{Root: c.Root, Runs: []testrun.MutationRun{part}, Keep: reads})

			if want := (testrun.ReportA{stored(tc.want)}); !reflect.DeepEqual(got, want) {
				t.Errorf("answer %+v; want %+v", got, want)
			}
			if want := []string{tc.line}; !reflect.DeepEqual(*lines, want) {
				t.Errorf("lines %q; want %q", *lines, want)
			}
		})
	}
}

// isTest names the files of tests.
func isTest(path string) bool { return filepath.Ext(path) == ".test" }

// The view of a question leaves files out of its key, those of the tree and
// those of the edit: an edit of such a file keeps the report. The run sees
// each file. Two views that leave out different files give different keys.
func TestReportsSeesTheFilesOfTheView(t *testing.T) {
	t.Parallel()
	c, _ := checkOf(t)
	var ran []map[string]string
	r := Reports{Check: c, Run: func(q testrun.ReportQ) testrun.ReportA {
		ran = append(ran, q.Files)
		return testrun.ReportA{gives("new")}
	}}
	none := &testrun.View{Without: func(string) bool { return false }}
	tests := &testrun.View{Without: isTest}
	code := &testrun.View{Without: func(path string) bool { return path == "calc.toy" }}
	edit := func(content string) map[string]string { return map[string]string{"calc.test": content} }
	for _, tc := range []struct {
		name   string
		view   *testrun.View
		files  map[string]string
		stored bool
	}{
		{"without tests", tests, edit("1"), false},
		{"without tests, another test", tests, edit("2"), true},
		{"without tests, an edit of code", tests, map[string]string{"calc.toy": "sub\n"}, false},
		{"without the code", code, nil, false},
		{"each file", nil, edit("1"), false},
		{"each file, another test", nil, edit("2"), false},
		{"a view of each file", none, edit("2"), true},
	} {
		ran = nil
		files := maps.Clone(tc.files) // the key leaves files out of a copy

		a := r.Report(testrun.ReportQ{Root: c.Root, Files: tc.files, View: tc.view, Runs: []testrun.MutationRun{toolRun("a")}, Keep: reads})

		if a[0].Stored != tc.stored {
			t.Errorf("%s: stored %v; want %v", tc.name, a[0].Stored, tc.stored)
		}
		if !tc.stored && !reflect.DeepEqual(ran, []map[string]string{files}) {
			t.Errorf("%s: ran with %q; want %q", tc.name, ran, files)
		}
	}
}
