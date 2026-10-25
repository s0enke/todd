package check

import (
	"os"
	"testing"
)

// TestMain clears GOFLAGS: the coverage map sets -cover there for the
// binaries tests build (#118), never for the tools these tests run on a
// fixture, where mutago fails on runtime/coverage (#204, like #166).
func TestMain(m *testing.M) {
	if err := os.Setenv("GOFLAGS", ""); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
