package p

import "fmt"

type Money struct{ Cents int }

func (m Money) String() string { return fmt.Sprintf("%d.%02d", m.Cents/100, m.Cents%100) }

func Sum(xs []int) int {
	total := 0
	for _, total := range xs {
		total += total
	}
	return total
}
