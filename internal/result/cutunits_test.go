package result

import (
	"maps"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// The units a coverage run cut are those its own limit for each stopped
// (#1458). One cut at the test timeout is none of them: its limit gets no
// longer when the edit is tried again.
func TestCutUnits(t *testing.T) {
	got := cutUnits([]lang.Unit{
		{Package: "p", Test: "test_whole", Failed: true, Elapsed: time.Minute, Limit: time.Minute},
		{Package: "p", Test: "test_broke", Failed: true, Elapsed: time.Second, Limit: 12 * time.Second},
		{Package: "p", Test: "test_cut", Failed: true, Elapsed: 12 * time.Second, Limit: 12 * time.Second},
	}, time.Minute)

	if want := (map[lang.UnitID]time.Duration{{"p", "test_cut"}: 12 * time.Second}); !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// hangs is toyCanned whose coverage run took 1 s for a unit that passed and
// 12 s, Q84's limit on that, for one that failed.
type hangs struct{ toyCanned }

func (h hangs) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := h.toyCanned.ParseUnits(stdout)
	for i, u := range m.Units {
		m.Units[i].Elapsed = time.Second
		if u.Failed {
			m.Units[i].Elapsed = 12 * time.Second
		}
	}
	return m, err
}

// The state after an edit says which tests its coverage run cut, on a green
// tree and on one that is not (#1458), so a deny can name them.
func TestStateAfterAnEditSaysTheCutUnits(t *testing.T) {
	c := config()
	c.TestTimeout = time.Minute
	for name, after := range map[string]func(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string){
		"on green": func(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
			return AfterGreen(git.Adapter{}, l, c, root, files)
		},
		"on red": func(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
			return State(git.Adapter{}, l, c, root, files, true)
		},
	} {
		t.Run(name, func(t *testing.T) {
			root, log := toyProject(t)
			if s, problem := BeforeOf(git.Adapter{}, hangs{toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}}, c, root, nil); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %v %q", s.Result, problem)
			}

			s, problem := after(hangs{toyCanned{dirty: toyNone, all: toyGreen, cov: "fail test_add\n", units: "fail test_add\n", log: log}}, c, root, map[string]string{"calc.toy": toySub})

			if want := (map[lang.UnitID]time.Duration{{".", "test_add"}: 12 * time.Second}); problem != "" || !maps.Equal(s.Cut, want) {
				t.Errorf("got %v %q, want %v", s.Cut, problem, want)
			}
		})
	}
}
