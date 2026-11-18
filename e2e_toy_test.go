package todd_test

import "testing"

// The hook judges a toy project through the binary (#770), as a Go one: a
// production edit on a green tree that breaks its test is denied.
func TestProdEditDeniedWhileAllTestsPassOnToy(t *testing.T) {
	t.Parallel()
	dir := toyFixture(t, map[string]string{
		"toy.mod":       "",
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})

	stdout, code := hookPre(t, dir, testEditPayload(dir, "calc.toy", "$1 + $2", "$1 - $2"))

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	wantCause(t, stdout, "refactor-breaks-tests")
}
