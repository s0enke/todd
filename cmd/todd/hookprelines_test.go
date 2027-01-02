package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
)

// The pre hook writes each line of its check to the metrics file and shows
// the same lines to the user. Each line has the id of the check, and the
// lines of the judging of a red test edit have its route. This is the wiring
// test of the path from a check in process to the metrics file (#1888).
func TestHookPreShowsTheLinesOfTheMetricsFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("TODD_MUTANTS", "") // off would leave out the route
	dir, metrics := bashProject(t)
	bashGreen(t, dir, bashFiles)
	edited := strings.Replace(bashFiles["calc_test.toy"], `"$(add 2 3)" = 5`, `5 = "$(add 2 3)"`, 1) +
		"test_sub() {\n\t[ \"$(add 5 -3)\" = 3 ]\n}\n"
	in, out := hookPayload(t, "Write", toolInput{FilePath: filepath.Join(dir, "calc_test.toy"), Content: edited}), tempFile(t, "")
	was, wasOut := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = in, out
	defer func() { os.Stdin, os.Stdout = was, wasOut }()

	hookPre(wiredCheck, git.Adapter{})

	answer, _ := os.ReadFile(out.Name())
	var got struct{ SystemMessage string }
	decode(t, string(answer), &got)
	b, err := os.ReadFile(metrics)
	if err != nil {
		t.Fatal(err)
	}
	written := untimed(string(b))
	if shown := untimed(got.SystemMessage); !slices.Equal(shown, written) {
		t.Errorf("shown lines %q, want those of the metrics file %q", shown, written)
	}
	for _, line := range written {
		if !strings.Contains(line, `"check_id":"`) {
			t.Errorf("line %q has no check id", line)
		}
	}
	for _, want := range []string{`"msg":"check","file":"calc_test.toy","verdict":"allow"`, `"route":"weakened"`} {
		if !strings.Contains(strings.Join(written, ""), want) {
			t.Errorf("metrics file %q has no %s", written, want)
		}
	}
}
