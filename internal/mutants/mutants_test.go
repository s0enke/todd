package mutants

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutants/mode"
	"github.com/s0enke/todd/internal/runner"
)

// A question that the mode does not ask prepares nothing: every port is nil,
// so the first use of one panics. Each is remembered for the hint.
func TestNotAskedPreparesNothing(t *testing.T) {
	green := judge.Allowed("refactor", judge.State{Result: lang.Green})
	for name, tc := range map[string]struct {
		ask  func(*Mutants) judge.Verdict
		want judge.Verdict
		q    mode.Question
	}{
		"undetected, red to green": {func(m *Mutants) judge.Verdict { return judge.OfUndetected(m.Undetected(Change{}), false) }, judge.Allowed("red", judge.State{Result: lang.Green}), mode.Undetected},
		"undetected, a refactor":   {func(m *Mutants) judge.Verdict { return judge.OfUndetected(m.Undetected(Change{}), true) }, green, mode.Undetected},
		"new":                      {func(m *Mutants) judge.Verdict { return judge.OfNew(m.NewDetections(), green) }, green, mode.New},
		"touched tests":            {func(m *Mutants) judge.Verdict { return judge.OfWeakened(m.LostDetections(TouchedTests, judge.State{})) }, judge.Allow("red"), mode.Lost},
		"tree before":              {func(m *Mutants) judge.Verdict { return judge.OfLost(m.LostDetections(TreeBefore, judge.State{})) }, green, mode.Lost},
		"last green":               {func(m *Mutants) judge.Verdict { return judge.OfLost(m.LostDetections(LastGreen, judge.State{})) }, green, mode.Lost},
		"changed since":            {func(m *Mutants) judge.Verdict { return judge.OfLost(m.LostDetections(ChangedSince, judge.State{})) }, green, mode.Lost},
		"before the move":          {func(m *Mutants) judge.Verdict { return judge.OfLost(m.LostDetections(BeforeMove, judge.State{})) }, green, mode.Lost},
	} {
		t.Run(name, func(t *testing.T) {
			m := For(nil, nil, nil, nil, runner.Config{Mutants: mode.Off}, "", "calc.toy", "")

			if got := tc.ask(m); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
			if got := m.NotAsked(); !slices.Equal(got, []mode.Question{tc.q}) {
				t.Errorf("not asked: got %v, want %v", got, tc.q)
			}
		})
	}
}
