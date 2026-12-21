package testruntest

import "testing"

func TestKeptMapsAnswerTheContract(t *testing.T) {
	KeptMapsContract(t, &KeptMaps{})
}
