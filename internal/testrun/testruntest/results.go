package testruntest

import "github.com/s0enke/todd/internal/testrun"

// Results answers each question about units with A and keeps the questions in
// Asked; a question about names gets the next of Named, the last one again if
// there is no other, and is kept in AskedNames. It starts no process and
// reads no disk.
type Results struct {
	A          testrun.UnitsA
	Asked      []testrun.UnitsQ
	NamedA     []testrun.NamedA
	AskedNames []testrun.NamedQ
}

func (r *Results) Units(q testrun.UnitsQ) testrun.UnitsA {
	r.Asked = append(r.Asked, q)
	return r.A
}
