package start

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

const (
	add     = "add() {\n\techo $(($1 + $2))\n}\n"
	sub     = "add() {\n\techo $(($1 - $2))\n}\n"
	addTest = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"

	passes   = "ran calc.toy 2\npass test_add\n"
	noBuild  = "build-failed calc.toy\n"
	noRecord = "no record"
	unseen   = "unseen tree"
)

// canned is toy whose coverage run notes itself in log and prints cov, or
// is argv if set. It lists no packages.
type canned struct {
	toy.Toy
	cov, log string
	argv     []string
}

func (k canned) Units(time.Duration, []lang.Unit) *lang.Analysis {
	if k.argv != nil {
		return &lang.Analysis{Argv: k.argv}
	}
	return &lang.Analysis{Argv: []string{"sh", "-c", `echo run >> "$1"; printf %s "$2"`, "sh", k.log, k.cov}}
}

func (canned) DepsCommand() []string { return []string{"true"} }

// ran is how many coverage runs k noted.
func (k canned) ran() int {
	b, _ := os.ReadFile(k.log) // no file: no run
	return strings.Count(string(b), "run\n")
}

// files are a project's files, by path.
type files map[string]string

// hashes are fs as a record and a seen tree list them.
func (fs files) hashes() map[string]string {
	h := map[string]string{}
	for f, content := range fs {
		h[f] = covermap.FileHash([]byte(content))
	}
	return h
}

// calc is the calc project with calc.toy as prod.
func calc(prod string) files {
	return files{"calc.toy": prod, "calc_test.toy": addTest, "notes.md": "notes"}
}

// code is fs without its file of kind Other.
func (fs files) code() files {
	c := maps.Clone(fs)
	delete(c, "notes.md")
	return c
}

// ownCache gives the test its own cache dir, and a config with a metrics
// file.
func ownCache(t *testing.T) runner.Config {
	t.Helper()
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	c := runner.LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	return c
}

func save(t *testing.T, root, name string, v any) {
	t.Helper()
	if err := cachedir.Write(root, name, v); err != nil {
		t.Fatal(err)
	}
}

// was is what the cache dir holds of a root before a test, beside a map of
// test_older: a record (files: of that tree) and a seen tree, nil: none.
type was struct {
	record any
	seen   files
}

func (w was) save(t *testing.T, root string) {
	t.Helper()
	switch r := w.record.(type) {
	case nil:
	case files:
		save(t, root, "last-green.json", base.Record{Files: r.hashes()})
	default:
		save(t, root, "last-green.json", r)
	}
	if w.seen != nil {
		save(t, root, "seen-tree.json", w.seen.code().hashes())
	}
	if err := runwire.Kept.SaveLastGreen(root, covermap.Taken{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_older"}}}}); err != nil {
		t.Fatal(err)
	}
}

// kept is what the cache dir holds of a root.
type kept struct {
	record base.Record
	cov    covermap.Taken
	mapped bool
	seen   map[string]string
}

func keptOf(root string) (k kept) {
	k.record, _ = base.Load(root)
	k.cov, k.mapped = runwire.Kept.LastGreen(root)
	k.seen, _ = cachedir.Read[map[string]string](root, "seen-tree.json")
	return k
}

// units are the units of the kept map, and whether each passed.
func (k kept) units() map[lang.UnitID]bool {
	passed := map[lang.UnitID]bool{}
	for _, u := range k.cov.Map.Units {
		passed[lang.UnitID{u.Package, u.Test}] = !u.Failed
	}
	return passed
}

// startLines are the start lines of c's metrics file, without their time.
func startLines(t *testing.T, c runner.Config) (lines []map[string]any) {
	t.Helper()
	b, _ := os.ReadFile(c.Metrics) // no file: no line
	for l := range strings.Lines(string(b)) {
		var line map[string]any
		if err := json.Unmarshal([]byte(l), &line); err != nil {
			t.Fatal(err)
		}
		if line["msg"] == "start" {
			delete(line, "time")
			lines = append(lines, line)
		}
	}
	return lines
}

// eachVCS runs test on disk in a repo that has it committed, and with a VCS
// that fails each question but the ignore rules: no git state decides.
func eachVCS(t *testing.T, disk files, test func(t *testing.T, root string, vcs vcstest.Memory)) {
	t.Helper()
	t.Run("in a repo", func(t *testing.T) {
		root, repo := vcstest.Committed(t, disk)
		test(t, root, repo)
	})
	t.Run("the VCS fails", func(t *testing.T) {
		root := t.TempDir()
		fixture.WriteFiles(t, root, disk)
		test(t, root, vcstest.Memory{T: t, Top: root, NoRepo: true, Paths: slices.Sorted(maps.Keys(disk))})
	})
}

// A tree that is the seen tree or that of the record is no start: nothing
// runs and nothing changes (#2044).
func TestBeforeOfATreeToddKnows(t *testing.T) {
	now, older, notes := calc(add), calc(sub), calc(add)
	notes["notes.md"] = "older"
	for _, tc := range []struct {
		name string
		was  was
	}{
		{"the seen tree is equal", was{older, now}},
		{"the record's tree is equal", was{now, older}},
		{"the record's tree is equal, no seen tree", was{now, nil}},
		{"a file of kind other differs", was{notes, older}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			eachVCS(t, now, func(t *testing.T, root string, vcs vcstest.Memory) {
				c := ownCache(t)
				l := canned{cov: passes, log: filepath.Join(t.TempDir(), "log")}
				tc.was.save(t, root)
				before := keptOf(root)

				got, started, problem := Before(runwire.Broker, runwire.Kept, vcs, l, c, root)

				if started || problem != "" || !reflect.DeepEqual(got, judge.State{}) {
					t.Errorf("got %+v, started %v, problem %q; want no start", got, started, problem)
				}
				if after := keptOf(root); l.ran() != 0 || !reflect.DeepEqual(after, before) || startLines(t, c) != nil {
					t.Errorf("ran %d, kept %+v, lines %v; want nothing run or changed: %+v", l.ran(), after, startLines(t, c), before)
				}
			})
		})
	}
}

// A tree that is neither the seen tree nor that of a record that loads
// starts: one coverage run, then the record and the seen tree are of this
// tree and the map is the run's, whatever the result. Asked again there is
// no start (#2044).
func TestBeforeStarts(t *testing.T) {
	now, older, more := calc(add), calc(sub), calc(add)
	more["more.toy"] = sub
	docs := files{"notes.md": "notes"}
	test, failing := lang.UnitID{".", "test_add"}, lang.UnitID{".", "test_sub"}
	green := judge.State{Result: lang.Green, Units: map[lang.UnitID]bool{test: true}}
	for _, tc := range []struct {
		name  string
		disk  files
		was   was
		cov   string
		cause string
		want  judge.State
	}{
		{"no record", now, was{}, passes, noRecord, green},
		{"no record, the seen tree is equal", now, was{nil, now}, passes, noRecord, green},
		{"a record that does not load", now, was{"broken", now}, passes, noRecord, green},
		{"unseen", now, was{older, older}, passes, unseen, green},
		{"unseen, no seen tree", now, was{older, nil}, passes, unseen, green},
		{"unseen, a file is gone", now, was{more, more}, passes, unseen, green},
		{"unseen, all code is gone and no seen tree", docs, was{now, nil}, "", unseen,
			judge.State{Result: lang.Amber, Cause: "zero-tests", Units: map[lang.UnitID]bool{}}},
		{"unseen and red", now, was{older, nil}, passes + "fail test_sub\n", unseen,
			judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{test: true, failing: false}}},
		{"unseen and amber, no map", now, was{older, nil}, noBuild, unseen,
			judge.State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			eachVCS(t, tc.disk, func(t *testing.T, root string, vcs vcstest.Memory) {
				c := ownCache(t)
				l := canned{cov: tc.cov, log: filepath.Join(t.TempDir(), "log")}
				tc.was.save(t, root)

				got, started, problem := Before(runwire.Broker, runwire.Kept, vcs, l, c, root)

				if !started || problem != "" || !reflect.DeepEqual(got, tc.want) {
					t.Errorf("got %+v, started %v, problem %q; want a start: %+v", got, started, problem, tc.want)
				}
				k := keptOf(root)
				if !maps.Equal(k.record.Files, tc.disk.hashes()) || k.record.Head != vcs.HeadID || !maps.Equal(k.seen, tc.disk.code().hashes()) {
					t.Errorf("record %v, seen tree %v; want both of the disk", k.record, k.seen)
				}
				if want := tc.cov != noBuild; k.mapped != want || !maps.Equal(k.units(), tc.want.Units) || want && !maps.Equal(k.cov.Tree.Files, tc.disk.hashes()) {
					t.Errorf("map %v (%v), want the run's: %v", k.cov, k.mapped, want)
				}
				if lines := startLines(t, c); len(lines) != 1 || lines[0]["cause"] != tc.cause || lines[0]["result"] != tc.want.Result.String() {
					t.Errorf("start lines %v, want one: %s, %q", lines, tc.want.Result, tc.cause)
				}
				if _, again, problem := Before(runwire.Broker, runwire.Kept, vcs, l, c, root); again || problem != "" || l.ran() != 1 {
					t.Errorf("started again %v, problem %q, after %d runs; want one run and no second start", again, problem, l.ran())
				}
			})
		})
	}
}

// adaptive is toy whose coverage run prints full, or stale if it is asked
// for some units only. It notes the units in asked and lists no packages.
type adaptive struct {
	toy.Toy
	full, stale string
	asked       *[][]lang.UnitID
}

func (a adaptive) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	var ids []lang.UnitID
	for _, u := range only {
		ids = append(ids, lang.UnitID{u.Package, u.Test})
	}
	*a.asked = append(*a.asked, ids)
	cov := a.full
	if only != nil {
		cov = a.stale
	}
	return &lang.Analysis{Argv: []string{"printf", "%s", cov}}
}

func (adaptive) DepsCommand() []string { return []string{"true"} }

// A start runs only the units that the nearest kept map leaves stale and those
// that failed in it (#2095). Its result is that of every unit of the map, also
// of one that did not run now (#2044).
func TestBeforeRunsTheStaleUnitsOnly(t *testing.T) {
	disk := files{"a/calc.toy": add, "a/calc_test.toy": addTest, "b/calc.toy": add, "b/calc_test.toy": addTest, "c/calc.toy": add, "c/calc_test.toy": addTest}
	edited := maps.Clone(disk)
	edited["a/calc.toy"] = sub
	ofA := "package a\nran a/calc.toy 2\npass test_add\n"
	ofB := "package b\nran b/calc.toy 2\nfail test_add\n"
	inA, inB, inC := lang.UnitID{"a", "test_add"}, lang.UnitID{"b", "test_add"}, lang.UnitID{"c", "test_add"}
	want := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{inA: true, inB: false, inC: true}}
	eachVCS(t, disk, func(t *testing.T, root string, vcs vcstest.Memory) {
		c := ownCache(t)
		var asked [][]lang.UnitID
		l := adaptive{full: ofA + ofB + "package c\nran c/calc.toy 2\npass test_add\n", stale: ofA + ofB, asked: &asked}
		Before(runwire.Broker, runwire.Kept, vcs, l, c, root)
		fixture.WriteFile(t, filepath.Join(root, "a", "calc.toy"), sub)

		got, started, problem := Before(runwire.Broker, runwire.Kept, vcs, l, c, root)

		if !started || problem != "" || !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, started %v, problem %q; want a start: %+v", got, started, problem, want)
		}
		if k := keptOf(root); !maps.Equal(k.record.Files, edited.hashes()) || !maps.Equal(k.units(), want.Units) {
			t.Errorf("record %v, map %v; want both of the edited disk", k.record, k.cov)
		}
		if lines := startLines(t, c); len(lines) != 2 || lines[1]["units"] != 2.0 {
			t.Errorf("start lines %v, want two, the second of two units", lines)
		}
		if _, again, problem := Before(runwire.Broker, runwire.Kept, vcs, l, c, root); again || problem != "" {
			t.Errorf("started again %v, problem %q; want no third start", again, problem)
		}
		if !reflect.DeepEqual(asked, [][]lang.UnitID{nil, {inA, inB}}) {
			t.Errorf("asked for %v, want every unit, then only a's and b's", asked)
		}
	})
}

// A run killed at its limit is a start: amber timeout, with no map.
func TestBeforeOfARunKilledAtItsLimit(t *testing.T) {
	c := ownCache(t)
	c.After = func(time.Duration) <-chan time.Time {
		at := make(chan time.Time, 1)
		at <- time.Now()
		return at
	}
	root, repo := vcstest.Committed(t, calc(add))

	got, started, problem := Before(runwire.Broker, runwire.Kept, repo, canned{argv: []string{"sleep", "60"}}, c, root)

	if !started || problem != "" || got.Result != lang.Amber || got.Cause != "timeout" {
		t.Errorf("got %+v, started %v, problem %q; want a start, amber timeout", got, started, problem)
	}
	if k := keptOf(root); !maps.Equal(k.record.Files, calc(add).hashes()) || k.mapped {
		t.Errorf("record %v, mapped %v; want the disk's and no map", k.record, k.mapped)
	}
}

// A run that did not take place is a problem and no start: the record, the
// map and the seen tree stay, and no line is logged.
func TestBeforeOfNoRun(t *testing.T) {
	gone := make(chan struct{})
	close(gone)
	for _, tc := range []struct {
		name   string
		argv   []string
		prefix string
		done   chan struct{}
	}{
		{"the command failed", []string{"true"}, "false", nil},
		{"cancelled", []string{"echo", noBuild}, "", gone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			c.ExecPrefix, c.Done = tc.prefix, tc.done
			root, repo := vcstest.Committed(t, calc(add))
			was{calc(sub), calc(sub)}.save(t, root)
			before := keptOf(root)

			got, started, problem := Before(runwire.Broker, runwire.Kept, repo, canned{argv: tc.argv}, c, root)

			if started || problem == "" || !reflect.DeepEqual(got, judge.State{}) {
				t.Errorf("got %+v, started %v, problem %q; want only a problem", got, started, problem)
			}
			if after := keptOf(root); !reflect.DeepEqual(after, before) || startLines(t, c) != nil {
				t.Errorf("kept %+v, lines %v; want all as before: %+v", after, startLines(t, c), before)
			}
		})
	}
}

// After a judgement the seen tree is the code on disk, with the edit when it
// was allowed.
func TestAfter(t *testing.T) {
	with := func(f, content string) files {
		fs := calc(add).code()
		fs[f] = content
		return fs
	}
	for _, tc := range []struct {
		name, file, content string
		allowed             bool
		want                files
	}{
		{"denied", "calc.toy", sub, false, calc(add).code()},
		{"allowed", "./calc.toy", sub, true, with("calc.toy", sub)},
		{"allowed, a new file", "more.toy", sub, true, with("more.toy", sub)},
		{"allowed, a removal", "calc.toy", runner.Removed, true, files{"calc_test.toy": addTest}},
		{"allowed, a file of kind other", "notes.md", "changed", true, calc(add).code()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			eachVCS(t, calc(add), func(t *testing.T, root string, vcs vcstest.Memory) {
				ownCache(t)

				After(vcs, toy.Toy{}, runner.Config{Read: base.DiskFiles(vcs, toy.Toy{}, root)}, root, tc.file, tc.content, tc.allowed)

				if got := keptOf(root).seen; !maps.Equal(got, tc.want.hashes()) {
					t.Errorf("seen tree %v, want %v", got, tc.want.hashes())
				}
			})
		})
	}
}

// The tree after a judged edit is seen: a denied edit left the disk as it
// was, an allowed one is on it. An allowed edit that is not on the disk
// leaves a tree todd has not seen.
func TestBeforeAfterAJudgedEdit(t *testing.T) {
	for _, tc := range []struct {
		name             string
		allowed, written bool
		starts           bool
	}{
		{"denied", false, false, false},
		{"allowed", true, true, false},
		{"allowed, not written", true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			root, repo := vcstest.Committed(t, calc(add))
			save(t, root, "last-green.json", base.Record{Files: calc("older").hashes()})
			l := canned{cov: passes, log: filepath.Join(t.TempDir(), "log")}

			After(repo, l, runner.Config{Read: base.DiskFiles(repo, l, root)}, root, "calc.toy", sub, tc.allowed)
			if tc.written {
				fixture.WriteFile(t, filepath.Join(root, "calc.toy"), sub)
			}

			if _, started, problem := Before(runwire.Broker, runwire.Kept, repo, l, c, root); started != tc.starts || problem != "" {
				t.Errorf("started %v, problem %q; want %v", started, problem, tc.starts)
			}
		})
	}
}

// Each project root has its own seen tree.
func TestTwoRoots(t *testing.T) {
	c := ownCache(t)
	l := canned{cov: passes, log: filepath.Join(t.TempDir(), "log")}
	one, repoOne := vcstest.Committed(t, calc(add))
	two, repoTwo := vcstest.Committed(t, calc(add))
	for _, root := range []string{one, two} {
		save(t, root, "last-green.json", base.Record{Files: calc(sub).hashes()})
	}

	After(repoOne, l, runner.Config{Read: base.DiskFiles(repoOne, l, one)}, one, "calc.toy", add, false)

	if _, started, _ := Before(runwire.Broker, runwire.Kept, repoOne, l, c, one); started {
		t.Error("the root with the seen tree started")
	}
	if _, started, _ := Before(runwire.Broker, runwire.Kept, repoTwo, l, c, two); !started {
		t.Error("the other root did not start")
	}
}

// A start logs one line: its result, its cause, the units it ran and its
// time.
func TestStartLine(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, calc(add))

	Before(runwire.Broker, runwire.Kept, repo, canned{cov: passes + "fail test_sub\n", log: filepath.Join(t.TempDir(), "log")}, c, root)

	lines := startLines(t, c)
	if len(lines) != 1 {
		t.Fatalf("start lines %v, want one", lines)
	}
	if ms, ok := lines[0]["ms"].(float64); !ok || ms < 0 || ms > 60_000 {
		t.Errorf("ms %v, want the start's time", lines[0]["ms"])
	}
	delete(lines[0], "ms")
	delete(lines[0], "saved") // TestStartLineSaysWhetherItSaved
	if want := (map[string]any{"level": "INFO", "msg": "start", "result": "red", "cause": "no record", "units": 2.0}); !reflect.DeepEqual(lines[0], want) {
		t.Errorf("line %v, want %v", lines[0], want)
	}
}
