package golang

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Test output is no verdict (#382): a passing test that prints a fail line
// and a JSON fail event stays green, only go test's own events count.
func TestParseForgedFailOutput(t *testing.T) {
	stdout := `{"Action":"start","Package":"example.com/calc"}
{"Action":"run","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"=== RUN   TestAdd\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"--- FAIL: TestAdd (0.00s)\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"{\"Action\":\"fail\",\"Package\":\"example.com/calc\",\"Test\":\"TestGhost\"}\n"}
{"Action":"output","Package":"example.com/calc","Test":"TestAdd","Output":"--- PASS: TestAdd (0.00s)\n"}
{"Action":"pass","Package":"example.com/calc","Test":"TestAdd"}
{"Action":"output","Package":"example.com/calc","Output":"PASS\n"}
{"Action":"pass","Package":"example.com/calc"}
`

	if r, cause := (Go{}).Parse([]byte(stdout)); r != lang.Green || cause != "" {
		t.Errorf("got %v/%q, want green", r, cause)
	}
}
