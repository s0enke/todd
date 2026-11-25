package main

import (
	"strings"
	"testing"
)

// Of a go test -json stream, only the output of each failed test is shown,
// and that of a package that failed outside any test (#937).
func TestFailedPrintsTheFailedOutput(t *testing.T) {
	stream := strings.Join([]string{
		`{"Action":"run","Package":"a","Test":"TestOK"}`,
		`{"Action":"output","Package":"a","Test":"TestOK","Output":"ok line\n"}`,
		`{"Action":"pass","Package":"a","Test":"TestOK"}`,
		`{"Action":"output","Package":"a","Output":"ok  \ta\t0.1s\n"}`,
		`{"Action":"pass","Package":"a"}`,
		`{"Action":"run","Package":"b","Test":"TestBad"}`,
		`{"Action":"output","Package":"b","Test":"TestBad","Output":"    bad_test.go:9: got 1\n"}`,
		`{"Action":"fail","Package":"b","Test":"TestBad"}`,
		`{"Action":"fail","Package":"b"}`,
		`{"Action":"output","Package":"c","Output":"panic: init\n"}`,
		`{"Action":"fail","Package":"c"}`,
	}, "\n")
	var out strings.Builder

	if err := failed(strings.NewReader(stream), &out); err != nil {
		t.Fatal(err)
	}

	if want := "    bad_test.go:9: got 1\npanic: init\n"; out.String() != want {
		t.Errorf("printed %q, want %q", out.String(), want)
	}
}
