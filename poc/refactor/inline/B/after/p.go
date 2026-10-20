package p

func Total(xs []int) int {
	total := sum(xs)
	return total * 2
}

func sum(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}
