// Package fake holds in-memory adapters of the run ports, for unit tests.
package fake

import (
	"github.com/s0enke/todd/internal/runport"
)

// Maps answers each question with A and keeps the questions.
type Maps struct {
	A     runport.MapA
	Asked []runport.MapQ
}

func (m *Maps) Map(q runport.MapQ) runport.MapA {
	m.Asked = append(m.Asked, q)
	return m.A
}
