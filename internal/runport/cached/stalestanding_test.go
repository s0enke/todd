package cached

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A changed file a copy may run unseen whose standing lines no unit ran
// re-runs nothing (#920); when todd can't tell the lines standing for it,
// the map is rebuilt: that costs time, not a verdict.
func TestStaleThroughUnseen(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name     string
		standing func([]lang.Line) (map[lang.Line]lang.Stand, error)
		stale    int
		all      bool
	}{
		{"no unit ran a line standing for it", func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
			return map[lang.Line]lang.Stand{{File: "README", Line: 1}: {Lines: []lang.Line{{File: "calc.go", Line: 99}}}}, nil
		}, 0, false},
		{"no answer", func([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil, errors.New("boom") }, 0, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			was := keptOfCalc()
			was.Map.Unseen = []string{"README"}
			now := keptOfCalc().Tree
			now.Files["README"] = "r2"

			stale, all := staleness.StaleThrough(was, now, root, c.standing)

			if len(stale) != c.stale || all != c.all {
				t.Errorf("stale %v, all %v; want %d units, all %v", stale, all, c.stale, c.all)
			}
		})
	}
}

// A changed file a copy may run unseen asks standing for each of its
// lines, the last one too without a newline after it (#920).
func TestStaleThroughAsksEachLine(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README"), []byte("one\ntwo"), 0o644); err != nil {
		t.Fatal(err)
	}
	was := keptOfCalc()
	was.Map.Unseen = []string{"README"}
	now := keptOfCalc().Tree
	now.Files["README"] = "r2"
	var asked []lang.Line
	standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
		asked = lines
		return nil, nil
	}

	staleness.StaleThrough(was, now, root, standing)

	if want := []lang.Line{{File: "README", Line: 1}, {File: "README", Line: 2}}; !slices.Equal(asked, want) {
		t.Errorf("asked %v, want %v", asked, want)
	}
}

// An unchanged file a copy may run unseen asks no standing answer: a
// standing call runs the adapter.
func TestStaleThroughUnchangedUnseen(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	was := keptOfCalc()
	was.Map.Unseen = []string{"README"}
	standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
		if len(lines) > 0 {
			t.Errorf("asked standing for %v", lines)
		}
		return nil, nil
	}

	if stale, all := staleness.StaleThrough(was, keptOfCalc().Tree, root, standing); len(stale) != 0 || all {
		t.Errorf("stale %v, all %v; want nothing", stale, all)
	}
}

// A changed file a copy may run unseen affects the units of the lines
// standing for it (#920, Q66).
func TestAffectedThroughUnseen(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	was := keptOfCalc()
	was.Map.Unseen = []string{"README"}
	now := keptOfCalc().Tree
	now.Files["README"] = "r2"
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{{File: "README", Line: 1}: {Lines: []lang.Line{{File: "calc.go", Line: 8}}}}, nil
	}

	got := staleness.AffectedThrough(was, now, root, standing, func() (map[string][]string, map[string][]string) { return nil, nil })

	if len(got) != 1 || got[0].Test != "TestSub" {
		t.Errorf("affected %v, want TestSub", got)
	}
}

// A gone file a copy may run unseen has no lines to ask standing for: it
// re-runs the package of its dir, as any other gone file (#920).
func TestStaleThroughGoneUnseen(t *testing.T) {
	was := keptOfCalc()
	was.Map.Unseen = []string{"README"}
	now := keptOfCalc().Tree
	delete(now.Files, "README")

	stale, all := staleness.StaleThrough(was, now, t.TempDir(), nil)

	if len(stale) != 1 || stale[0].Package != "calc" || stale[0].Test != "" || all {
		t.Errorf("stale %v, all %v; want calc whole", stale, all)
	}
}
