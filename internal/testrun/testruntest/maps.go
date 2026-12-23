// Package testruntest holds the in-memory adapter of the test run port, for
// the core's unit tests (the form of vcs/vcstest).
package testruntest

import "github.com/s0enke/todd/internal/testrun"

// Maps answers each question with A and keeps the questions in Asked. It
// starts no process and reads no disk.
type Maps struct {
	A     testrun.MapA
	Asked []testrun.MapQ
}

func (m *Maps) Map(q testrun.MapQ) testrun.MapA {
	m.Asked = append(m.Asked, q)
	return m.A
}
