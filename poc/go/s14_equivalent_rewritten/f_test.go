package s14_equivalent_rewritten

import "testing"

func TestOne(t *testing.T) {
	if v, ok := First([]int{1}); v != 1 || !ok {
		t.Fatal()
	}
}

func TestEmpty(t *testing.T) {
	if v, ok := First(nil); v != 0 || ok {
		t.Fatal()
	}
}
