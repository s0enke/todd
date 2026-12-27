package testruntest

import "github.com/s0enke/todd/internal/testrun"

// Results answers each question about units with A and keeps the questions in
// Asked. The questions about names get the answers of NamedA in their order,
// the last one again if there is no other, and are kept in AskedNames. It
// starts no process and reads no disk.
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

func (r *Results) Named(q testrun.NamedQ) testrun.NamedA {
	r.AskedNames = append(r.AskedNames, q)
	return r.NamedA[min(len(r.AskedNames), len(r.NamedA))-1]
}
