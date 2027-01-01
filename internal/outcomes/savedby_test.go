package outcomes

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A hit says whether the asking clone or another clone of the project stored
// the outcome or the report, and that it is not known for one stored without
// a clone, as an older todd did (#2084). A miss is nobody's. The checks that
// Production derives say the same, and the question about the clone is no
// lookup of its own.
func TestAHitSaysWhoseItIs(t *testing.T) {
	dir := t.TempDir()
	clone := func() *Check {
		root := t.TempDir()
		return StartWith(vcstest.Memory{T: t, Top: root, NoRepo: true}, dir, Run{Root: root, Project: "one:", Clone: root}, []byte("toolchain"), true)
	}
	mutago := func(func([]lang.Unit) time.Duration) []string { return []string{"mutago"} }
	one, two, old := clone(), clone(), Open(dir)
	byOne, byNone, byNobody := map[string]string{"a": "1"}, map[string]string{"a": "2"}, map[string]string{"a": "3"}
	one.Put(byOne, goTestAll, Outcome{Result: lang.Red})
	one.PutReport(byOne, mutago, []byte("a report"))
	old.Put(one.key(byNone, goTestAll), Outcome{Result: lang.Red})
	old.PutReport(one.key(byNone, mutago), []byte("a report"))

	noTests := func(string) bool { return false }
	for _, tc := range []struct {
		name  string
		check *Check
		files map[string]string
		want  savedby.Clone
		hit   bool
	}{
		{"its own", one, byOne, savedby.Own, true},
		{"another clone's", two, byOne, savedby.Other, true},
		{"without a clone", one, byNone, savedby.Unknown, true},
		{"a miss", one, byNobody, savedby.Unknown, false},
		{"its own, for the detection map", one.Production(noTests), byOne, savedby.Own, true},
		{"another clone's, for the detection map", two.Production(noTests), byOne, savedby.Other, true},
		{"no cache", nil, byOne, savedby.Unknown, false},
	} {
		o, whose, ok := tc.check.GetFrom(tc.files, goTestAll)
		if whose != tc.want || ok != tc.hit || ok && o.Result != lang.Red {
			t.Errorf("%s: the outcome %+v, clone %v (hit %v), want clone %v (hit %v)", tc.name, o, whose, ok, tc.want, tc.hit)
		}
		report, whose, ok := tc.check.ReportFrom(tc.files, mutago)
		if whose != tc.want || ok != tc.hit || ok && string(report) != "a report" {
			t.Errorf("%s: the report %q, clone %v (hit %v), want clone %v (hit %v)", tc.name, report, whose, ok, tc.want, tc.hit)
		}
	}
	for name, c := range map[string]*Check{"one": one, "two": two} {
		if n, _ := c.Lookups(); n != map[string]int{"one": 8, "two": 4}[name] {
			t.Errorf("%s: %d lookups, want one for each question", name, n)
		}
	}
}
