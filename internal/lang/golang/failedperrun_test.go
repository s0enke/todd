package golang

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A unit that fails in two go test runs of one stdout gives each run's own
// lines, not the first run's again (#827); a package whose tests did not
// build gives the compiler's output, read from the build events its fail
// event names, before its own lines.
func TestFailedOutputPerRunAndBuild(t *testing.T) {
	for name, c := range map[string]struct {
		stdout string
		want   []lang.Failure
	}{
		"two runs": {`{"Action":"output","Package":"p","Test":"TestA","Output":"first\n"}
{"Action":"fail","Package":"p","Test":"TestA"}
{"Action":"output","Package":"p","Test":"TestA","Output":"second\n"}
{"Action":"fail","Package":"p","Test":"TestA"}
`, []lang.Failure{{Package: "p", Test: "TestA", Lines: []string{"first"}}, {Package: "p", Test: "TestA", Lines: []string{"second"}}}},
		"build failed": {`{"ImportPath":"p [p.test]","Action":"build-output","Output":"# p [p.test]\n"}
{"ImportPath":"p [p.test]","Action":"build-output","Output":"./a_test.go:5:2: undefined: b\n"}
{"ImportPath":"q [q.test]","Action":"build-output","Output":"./q.go:1:1: other\n"}
{"Action":"output","Package":"p","Output":"FAIL\tp [build failed]\n"}
{"Action":"fail","Package":"p","FailedBuild":"p [p.test]"}
`, []lang.Failure{{Package: "p", Lines: []string{"# p [p.test]", "./a_test.go:5:2: undefined: b", "FAIL\tp [build failed]"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			got := Go{}.FailedOutput([]byte(c.stdout))

			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
