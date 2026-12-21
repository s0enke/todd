package covermap

// Differing counts the paths whose hash differs between a and b, or that
// one of them lacks.
func Differing(a, b map[string]string) (n int) {
	for p, h := range a {
		if b[p] != h {
			n++
		}
	}
	for p := range b {
		if _, ok := a[p]; !ok {
			n++
		}
	}
	return n
}
