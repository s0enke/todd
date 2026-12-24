package main

import (
	"flag"
	"os"
	"testing"
)

// TestMain gives the test binary a limit of 60 s when it got none, as in
// pass one (#1910): a mutant that makes a test here wait without end is
// detected then, not at the check's deadline. go test passes a limit of its
// own, which stays; its -timeout 0 counts as none.
//
// Pass one counts a run this limit ends as killed, with no rerun alone, so
// it must hold for a healthy run under load. By Q84's rule on the slowest
// one in the guard's log: 2 x 23.8 s + 10 s = 57.6 s, rounded up.
func TestMain(m *testing.M) {
	flag.Parse()
	if limit := flag.Lookup("test.timeout").Value; limit.String() == "0s" {
		_ = limit.Set("60s")
	}
	os.Exit(m.Run())
}
