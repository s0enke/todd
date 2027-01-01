package toy

import (
	"encoding/base64"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A file that defines a function twice makes the calls of each dir whose tests
// source it unknown (#2069): the code between the two runs the first one, and
// the shape of the file has the body of the last one only.
func TestTestCallsOfRepeatedFunction(t *testing.T) {
	var stdout string
	for _, f := range [][2]string{
		{"q/q.toy", "one() {\n\techo 1\n}\nx=$(one)\none() {\n\techo 2\n}\n"},
		{"p/p_test.toy", ". ./q/q.toy\ntest_p() {\n\t:\n}\n"},
		{"r/r_test.toy", "test_r() {\n\t:\n}\n"},
	} {
		stdout += "content\t" + f[0] + "\t" + base64.StdEncoding.EncodeToString([]byte(f[1])) + "\n"
	}
	stdout += "p/p_test.toy\nr/r_test.toy\nsources\tp/p_test.toy\tq/q.toy\n"

	got, err := Toy{}.ParseTestCalls([]string{"p", "r"}, []byte(stdout))

	want := map[string]map[string]map[lang.Function]bool{"r": {"test_r": {}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ParseTestCalls = %v, %v; want %v", got, err, want)
	}
}
