package cached

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A change to a file a copy may run unseen re-runs the units covering its
// lines (#696, #920): those of the lines standing for them, the users of
// what holds it, not every package. The same change to a file not listed
// re-runs the package of its dir.
func TestStaleEmbeddedFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) { // each line stands with Sub's line 8
		out := map[lang.Line]lang.Stand{}
		for _, l := range lines {
			out[l] = lang.Stand{Lines: []lang.Line{{File: "calc.go", Line: 8}}}
		}
		return out, nil
	}
	for _, c := range []struct {
		name     string
		embedded []string
		want     []string
	}{
		{"listed", []string{"README"}, []string{"calc:TestSub"}},
		{"not listed", []string{"web/page.html"}, []string{"calc:"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			was := keptOfCalc()
			was.Map.Unseen = c.embedded
			now := keptOfCalc().Tree
			now.Files["README"] = "r2"

			stale, all := staleness.StaleThrough(was, now, root, standing)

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
