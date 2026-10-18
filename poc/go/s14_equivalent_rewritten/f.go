package s14_equivalent_rewritten

func First(xs []int) (int, bool) {
	if len(xs) == 0 {
		return 0, false
	}
	return xs[0], true
}
