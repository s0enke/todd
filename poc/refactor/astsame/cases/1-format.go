package p

import "fmt"

// Money is an amount in cents.
type Money struct {
	Cents int // never negative
}

func (m Money) String() string {
	return fmt.Sprintf("%d.%02d", m.Cents/100, m.Cents%100)
}

// Sum adds up xs.
func Sum(xs []int) int {
	total := 0
	for _, x := range xs { total += x }
	return total
}
