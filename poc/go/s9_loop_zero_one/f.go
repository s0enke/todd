package s9_loop_zero_one

func Total(xs []int) int {
	s := 0
	for _, x := range xs {
		s += x
	}
	return s
}
