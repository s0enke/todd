package mutation

import (
	"github.com/s0enke/todd/internal/testrun"
)

// answersInTurn is a test run port that gives its answers in their order
// and keeps the questions.
type answersInTurn struct {
	answers []testrun.MapA
	asked   []testrun.MapQ
}

func (m *answersInTurn) Map(q testrun.MapQ) testrun.MapA {
	m.asked = append(m.asked, q)
	return m.answers[len(m.asked)-1]
}
