package base

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A testing helper is test code where the caller's language marks its dir
// (Q104, #1684), so the map may have it at another version than the record
// (#1689). Without the mark it is production, and the map is stale.
func TestGreenMapStaleOfATestingHelper(t *testing.T) {
	ran := []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "fake/fake.toy", From: 1, To: 1}}}}
	for _, tc := range []struct {
		name  string
		marks []string
		want  string
	}{
		{"marked", []string{"fake"}, ""},
		{"not marked", nil, "fake/fake.toy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := greenMapOf(t, map[string]string{"fake/fake.toy": add}, map[string]string{"fake/fake.toy": mul}, ran)
			g.l = toy.Toy{}.WithTestPackages(tc.marks)

			if got := g.Stale(git.Adapter{}); got != tc.want {
				t.Errorf("Stale = %q, want %q", got, tc.want)
			}
		})
	}
}
