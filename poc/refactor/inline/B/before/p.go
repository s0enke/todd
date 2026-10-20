package p

func Total(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total * 2
}
