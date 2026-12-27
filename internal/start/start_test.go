package start

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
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
		h[f] = covcache.FileHash([]byte(content))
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
	if err := covcache.Write(root, name, v); err != nil {
		t.Fatal(err)
	}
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

// A tree that is neither the seen tree nor that of a record that loads
// starts: one coverage run, then the record and the seen tree are of this
// tree and the map is the run's, whatever the result. Asked again there is
// no start. A tree todd knows runs nothing and changes nothing (#2044).
func TestBefore(t *testing.T) {
	now, older := calc(add), calc(sub)
	notes := maps.Clone(now)
	notes["notes.md"] = "older"
	more := maps.Clone(now)
	more["more.toy"] = sub
	docs := files{"notes.md": "notes"}
	test, failing := lang.UnitID{".", "test_add"}, lang.UnitID{".", "test_sub"}
	green := judge.State{Result: lang.Green, Units: map[lang.UnitID]bool{test: true}}
	for _, tc := range []struct {
		name   string
		disk   files
		record any // nil: none
		seen   files
		cov    string
		cause  string // of the start; "": no start
		want   judge.State
		noMap  bool
	}{
		{name: "no record", disk: now, cov: passes, cause: noRecord, want: green},
		{name: "no record, the seen tree is equal", disk: now, seen: now, cov: passes, cause: noRecord, want: green},
		{name: "a record that does not load", disk: now, record: "broken", seen: now, cov: passes, cause: noRecord, want: green},
		{name: "the seen tree is equal", disk: now, record: older, seen: now},
		{name: "the record's tree is equal", disk: now, record: now, seen: older},
		{name: "the record's tree is equal, no seen tree", disk: now, record: now},
		{name: "a file of kind other differs", disk: now, record: notes, seen: older},
		{name: "unseen", disk: now, record: older, seen: older, cov: passes, cause: unseen, want: green},
		{name: "unseen, no seen tree", disk: now, record: older, cov: passes, cause: unseen, want: green},
		{name: "unseen, a file is gone", disk: now, record: more, seen: more, cov: passes, cause: unseen, want: green},
		{name: "unseen, all code is gone and no seen tree", disk: docs, record: now, cause: unseen, want: judge.State{Result: lang.Amber, Cause: "zero-tests", Units: map[lang.UnitID]bool{}}},
		{name: "unseen and red", disk: now, record: older, cov: passes + "fail test_sub\n", cause: unseen,
			want: judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{test: true, failing: false}}},
		{name: "unseen and amber, no map", disk: now, record: older, cov: noBuild, cause: unseen, noMap: true,
			want: judge.State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			root, repo := vcstest.Committed(t, tc.disk)
			l := canned{cov: tc.cov, log: filepath.Join(t.TempDir(), "log")}
			var was base.Record
			if fs, ok := tc.record.(files); ok {
				was = base.Record{Files: fs.hashes()}
				save(t, root, "last-green.json", was)
			} else if tc.record != nil {
				save(t, root, "last-green.json", tc.record)
			}
			if tc.seen != nil {
				save(t, root, "seen-tree.json", tc.seen.code().hashes())
			}
			save(t, root, "last-green-map.json", covcache.Cache{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_older"}}}})
			starts := tc.cause != ""

			got, started, problem := Before(repo, l, c, root)

			if started != starts || problem != "" || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, started %v, problem %q; want %+v, %v", got, started, problem, tc.want, starts)
			}
			record, _ := base.Load(root)
			seen, _ := covcache.Read[map[string]string](root, "seen-tree.json")
			if !starts {
				if l.ran() != 0 || !reflect.DeepEqual(record, was) || tc.seen != nil && !maps.Equal(seen, tc.seen.code().hashes()) || startLines(t, c) != nil {
					t.Errorf("ran %d, record %v, seen tree %v, lines %v; want nothing run or changed", l.ran(), record, seen, startLines(t, c))
				}
				return
			}
			if !maps.Equal(record.Files, tc.disk.hashes()) || record.Head != repo.HeadID || !maps.Equal(seen, tc.disk.code().hashes()) {
				t.Errorf("record %v, seen tree %v; want both of the disk", record, seen)
			}
			m, mapped := covcache.Read[covcache.Cache](root, "last-green-map.json")
			if mapped == tc.noMap || len(m.Map.Units) != len(tc.want.Units) || mapped && !maps.Equal(m.Tree.Files, tc.disk.hashes()) {
				t.Errorf("map %v (%v), want the run's, or none: %v", m, mapped, tc.noMap)
			}
			if lines := startLines(t, c); len(lines) != 1 || lines[0]["cause"] != tc.cause || lines[0]["result"] != tc.want.Result.String() {
				t.Errorf("start lines %v, want one: %s, %q", lines, tc.want.Result, tc.cause)
			}
			if _, again, _ := Before(repo, l, c, root); again || l.ran() != 1 {
				t.Errorf("started again %v after %d runs, want one run and no second start", again, l.ran())
			}
		})
	}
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

	got, started, problem := Before(repo, canned{argv: []string{"sleep", "60"}}, c, root)

	if !started || problem != "" || got.Result != lang.Amber || got.Cause != "timeout" {
		t.Errorf("got %+v, started %v, problem %q; want a start, amber timeout", got, started, problem)
	}
	if r, _ := base.Load(root); !maps.Equal(r.Files, calc(add).hashes()) {
		t.Errorf("record %v, want the disk's", r)
	}
}

// A run that did not take place is a problem and no start: the record, the
// map and the seen tree stay, and no line is logged.
func TestBeforeOfNoRun(t *testing.T) {
	gone := make(chan struct{})
	close(gone)
	for _, tc := range []struct {
		name string
		argv []string
		done chan struct{}
	}{
		{"the command failed", []string{"false"}, nil},
		{"cancelled", []string{"echo", noBuild}, gone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := ownCache(t)
			c.Done = tc.done
			root, repo := vcstest.Committed(t, calc(add))
			was := base.Record{Files: calc(sub).hashes()}
			wasMap := covcache.Cache{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_older"}}}}
			save(t, root, "last-green.json", was)
			save(t, root, "last-green-map.json", wasMap)
			save(t, root, "seen-tree.json", calc(sub).code().hashes())

			got, started, problem := Before(repo, canned{argv: tc.argv}, c, root)

			if started || problem == "" || !reflect.DeepEqual(got, judge.State{}) {
				t.Errorf("got %+v, started %v, problem %q; want only a problem", got, started, problem)
			}
			r, _ := base.Load(root)
			m, _ := covcache.Read[covcache.Cache](root, "last-green-map.json")
			seen, _ := covcache.Read[map[string]string](root, "seen-tree.json")
			if !reflect.DeepEqual(r, was) || !reflect.DeepEqual(m, wasMap) || !maps.Equal(seen, calc(sub).code().hashes()) || startLines(t, c) != nil {
				t.Errorf("record %v, map %v, seen tree %v, lines %v; want all as before", r, m, seen, startLines(t, c))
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
			ownCache(t)
			root, repo := vcstest.Committed(t, calc(add))

			After(repo, toy.Toy{}, root, tc.file, tc.content, tc.allowed)

			if got, _ := covcache.Read[map[string]string](root, "seen-tree.json"); !maps.Equal(got, tc.want.hashes()) {
				t.Errorf("seen tree %v, want %v", got, tc.want.hashes())
			}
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

			After(repo, l, root, "calc.toy", sub, tc.allowed)
			if tc.written {
				fixture.WriteFile(t, filepath.Join(root, "calc.toy"), sub)
			}

			if _, started, problem := Before(repo, l, c, root); started != tc.starts || problem != "" {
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

	After(repoOne, l, one, "calc.toy", add, false)

	if _, started, _ := Before(repoOne, l, c, one); started {
		t.Error("the root with the seen tree started")
	}
	if _, started, _ := Before(repoTwo, l, c, two); !started {
		t.Error("the other root did not start")
	}
}

// No git state decides: with a VCS that answers only for the ignore rules,
// a tree starts, is seen, and starts again once it changed.
func TestBeforeWithoutARepo(t *testing.T) {
	c := ownCache(t)
	root := t.TempDir()
	fixture.WriteFiles(t, root, calc(add))
	none := vcstest.Memory{T: t, Top: root, NoRepo: true}
	l := canned{cov: passes, log: filepath.Join(t.TempDir(), "log")}

	for _, step := range []struct {
		prod   string
		starts bool
	}{{add, true}, {add, false}, {sub, true}, {sub, false}} {
		fixture.WriteFile(t, filepath.Join(root, "calc.toy"), step.prod)
		if s, started, problem := Before(none, l, c, root); started != step.starts || problem != "" || started && s.Result != lang.Green {
			t.Errorf("calc.toy %q: %+v, started %v, problem %q; want %v", step.prod, s, started, problem, step.starts)
		}
	}
	if r, _ := base.Load(root); !maps.Equal(r.Files, calc(sub).hashes()) {
		t.Errorf("record %v, want the disk's", r)
	}
}

// A start logs one line: its result, its cause, the units it ran and its
// time.
func TestStartLine(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, calc(add))

	Before(repo, canned{cov: passes + "fail test_sub\n", log: filepath.Join(t.TempDir(), "log")}, c, root)

	lines := startLines(t, c)
	if len(lines) != 1 {
		t.Fatalf("start lines %v, want one", lines)
	}
	if ms, ok := lines[0]["ms"].(float64); !ok || ms < 0 || ms > 60_000 {
		t.Errorf("ms %v, want the start's time", lines[0]["ms"])
	}
	delete(lines[0], "ms")
	if want := (map[string]any{"level": "INFO", "msg": "start", "result": "red", "cause": "no record", "units": 2.0}); !reflect.DeepEqual(lines[0], want) {
		t.Errorf("line %v, want %v", lines[0], want)
	}
}
