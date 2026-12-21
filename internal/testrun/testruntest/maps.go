// Package fake holds in-memory adapters of the run ports, for unit tests.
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
