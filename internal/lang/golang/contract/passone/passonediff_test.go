package passone

// diffCalc is a multi-line function with mutants on several lines; the edit
// below changes one line only, keeping TestCalc green (b + a == a + b). Its
// other lines (the untested if, the multiply, the subtraction) carry mutants a
// whole-package run would list, so their absence in diff mode is a real
// restriction, not an empty run.
const diffCalc = `package calc

func Calc(a, b int) int {
	s := a + b
	if s > 100 {
		s = s * 2
	}
	m := a - b
	_ = m
	return s
}
`
