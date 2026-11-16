package covcache

import (
	"slices"
	"testing"
)

// A change to a file the map lists as embedded re-runs every package
// whole (#696): a copy of it may run where coverage cannot see, as its
// mutants already meet every test (PlanFor). The same change to a file
// not listed re-runs only the package of its dir.
func TestStaleEmbeddedFile(t *testing.T) {
	for _, c := range []struct {
		name     string
		embedded []string
		want     []string
	}{
		{"listed", []string{"README"}, []string{"calc/sub:", "calc:"}},
		{"not listed", []string{"web/page.html"}, []string{"calc:"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			was := cached()
			was.Map.Embedded = c.embedded
			now := cached().Tree
			now.Files["README"] = "r2"

			stale, all := Stale(was, now)

			var got []string
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			slices.Sort(got)
			if all || !slices.Equal(got, c.want) {
				t.Errorf("stale %v, all %v; want %v", got, all, c.want)
			}
		})
	}
}
