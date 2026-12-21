package fixture

import "strings"

// IsGo is the classifier the tests give the bracket: a .go file is code.
func IsGo(path string) bool { return strings.HasSuffix(path, ".go") }
