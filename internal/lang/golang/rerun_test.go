package golang

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

var _ lang.Resolver = Go{}

// A rerun is the same mutation run of only the one mutant, by mutago's
// stable id (#754), the package dir still last (a base-repo prefix may
// lead). A timed limit becomes a rerun's: 2x the unmutated tests + 10 s
// (Q71's); todd's own limit is pass two's already (Q82) and stays.
func TestRerunArgv(t *testing.T) {
	timed, _ := Go{}.Mutation("calc", []string{"Add"})
	limited, _ := Go{}.TestsMutation("calc", nil, []string{"TestAdd"}, 30*time.Second)
	for _, c := range []struct {
		name       string
		argv, want []string
	}{
		{"timed", timed, []string{"sh", "-c", mutagoRun, "sh", "--todd-limit=alone", "--todd-run=", "--match=^(Add)$", "--run-mutant-id=m1", "./calc"}},
		{"todd's limit", append([]string{"base"}, limited...), []string{"base", "sh", "-c", mutagoRun, "sh", "--todd-limit=30", "--todd-run=^(TestAdd)$", "--run-mutant-id=m1", "./calc"}},
	} {
		if got := (Go{}).Rerun(c.argv, "m1"); !slices.Equal(got, c.want) {
			t.Errorf("%s: Rerun = %q, want %q", c.name, got, c.want)
		}
	}
}

// A rerun alone of a timed run gives its mutant 2x the unmutated tests +
// 10 s, whole seconds rounded up, and runs only that mutant (#754). The
// clock is scripted (#975): start, the timing's start and end.
func TestWrapperTimesRerun(t *testing.T) {
	root, ran := wrapperGo(t)
	clock := fakeClock(t)
	timed, _ := Go{}.Mutation("calc", nil)

	code, out := runWrapped(t, root, Go{}.Rerun(timed, "m1"), "FAKE_TESTS=true", clock("10000000000", "11000000000", "13000000000"))

	b, _ := os.ReadFile(ran)
	args := strings.Split(string(b), "\n")
	if want := "--exec=sh .todd-exec.sh 15 ./calc"; code != 0 || !slices.Contains(args, want) || !slices.Contains(args, "--run-mutant-id=m1") {
		t.Errorf("tests of 2 s: exit %d, go run %q; want %q and --run-mutant-id=m1\n%s", code, b, want, out)
	}
}

// Resolve judges each unconfirmed mutant by its rerun's report (#754): one
// a test killed or that errored again after the wrapper ran (a diff: a
// second timeout, Q77) is detected, one that escaped survived. A rerun
// without its mutant, or one where the tool failed before the wrapper ran
// (errored without a diff, #809), is an error. The rest of the report
// stays.
func TestResolve(t *testing.T) {
	report := []byte(`{
"killed": [{"id": "k1", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 3}}],
"escaped": [{"id": "e1", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 4}}],
"errored": [
 {"id": "u1", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 5}},
 {"id": "u2", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 6}},
 {"id": "u3", "mutator": {"mutatorName": "branch/if", "originalFilePath": "calc.go", "originalStartLine": 7}}
]}`)
	reruns := map[string][]byte{
		"u1": []byte(`{"killed": [{"id": "u1"}]}`),
		"u2": []byte(`{"errored": [{"id": "u2", "diff": "-a\n+b\n"}]}`),
		"u3": []byte(`{"escaped": [{"id": "u3"}]}`),
	}

	got, err := Go{}.Resolve(report, reruns)

	ids := func(parse func([]byte) ([]lang.Mutant, error)) []string {
		ms, err := parse(got)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, m := range ms {
			out = append(out, m.ID)
		}
		slices.Sort(out)
		return out
	}
	if err != nil {
		t.Fatal(err)
	}
	if d, s, u := ids(Go{}.ParseMutation), ids(Go{}.ParseSurvivors), ids(Go{}.ParseUnconfirmed); !slices.Equal(d, []string{"k1", "u1", "u2"}) || !slices.Equal(s, []string{"e1", "u3"}) || u != nil {
		t.Errorf("detected %q, survived %q, unconfirmed %q; want k1 u1 u2, e1 u3, none", d, s, u)
	}
	reruns["u2"] = []byte(`{"errored": [{"id": "u2"}]}`)
	if _, err := (Go{}).Resolve(report, reruns); err == nil || !strings.Contains(err.Error(), "calc.go:6 branch/if") {
		t.Errorf("a rerun that errored before the wrapper ran (no diff): error %v, want one naming calc.go:6 branch/if", err)
	}
	reruns["u2"] = []byte(`{"errored": [{"id": "u2", "diff": "-a\n+b\n"}]}`)
	reruns["u3"] = []byte(`{"skipped": [{"id": "u3"}]}`)
	if _, err := (Go{}).Resolve(report, reruns); err == nil || !strings.Contains(err.Error(), "calc.go:7 branch/if") {
		t.Errorf("a rerun without its mutant: error %v, want one naming calc.go:7 branch/if", err)
	}
	if _, err := (Go{}).Resolve([]byte(`{"errored": [`), reruns); err == nil {
		t.Error("a report that does not read: want an error")
	}
}
