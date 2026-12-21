// Package testruntest holds the in-memory adapters of the test run ports and
// their contracts, for tests (the form of vcs/vcstest).
package testruntest

import (
	"github.com/s0enke/todd/internal/testrun"
)

// Maps answers each question with A and keeps the questions.
type Maps struct {
	A     testrun.MapA
	Asked []testrun.MapQ
}

func (m *Maps) Map(q testrun.MapQ) testrun.MapA {
	m.Asked = append(m.Asked, q)
	return m.A
}
