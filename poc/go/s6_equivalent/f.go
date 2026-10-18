package s6_equivalent

func First(xs []int) (int, bool) {
	n := len(xs)
	if n > 0 {
		return xs[0], true
	}
	return 0, false
}
