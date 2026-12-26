package golang

import "testing"

// Of two init functions with the same code in two files, each one's own
// import is in every id (#1055): the same name is another package there.
func TestReachTestIDsInitsWithTheSameCode(t *testing.T) {
	srcs := func(second string) map[string]string {
		return map[string]string{
			"p/a_test.go": `package p

import (
	"testing"
	"x/one/fixture"
)

func init() { fixture.Setup() }

func TestA(t *testing.T) { _ = 1 }

func TestB(t *testing.T) { _ = 2 }
`,
			"p/b_test.go": `package p

import "` + second + `"

func init() { fixture.Setup() }
`,
		}
	}
	all := []string{"TestA", "TestB"}
	was := reachIDs(t, srcs("x/two/fixture"), testIDFixture)
	reachChanged(t, was, reachIDs(t, srcs("x/three/fixture"), testIDFixture), all, all)
}
