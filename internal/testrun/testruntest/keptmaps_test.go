package testruntest

import "testing"

// The in-memory store gives each row of the contract its answers (#1726).
func TestKeptMapsContract(t *testing.T) {
	for _, r := range KeptRows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.Check(&KeptMaps{}, "/a", "/b"); err != nil {
				t.Error(err)
			}
		})
	}
}
