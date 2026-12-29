package toy

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

var _ lang.TestCaller = Toy{}

// The functions that a test could call are those its body names, and those
// that these name in turn, in the files that its test file sources, also
// through other files (#2069). The code outside functions of these files runs
// before each test, so what it names counts for each. A function that no one
// names is no such function: idle, and spare, which only idle names.
func TestTestCalls(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"p/p.toy": ". ./q/q.toy\nclamp() {\n\tfloor\n}\nidle() {\n\tspare\n}\n",
		// q and lib source each other.
		"q/q.toy":     ". ./lib/lib.toy\nfloor() {\n\techo 0\n}\nspare() {\n\techo 1\n}\n",
		"lib/lib.toy": ". ./q/q.toy\nlimit=$(top)\ntop() {\n\techo 9\n}\n",
		// Only the first of the two files that p_test sources leads to lone.
		"lone/lone.toy": "once=$(first)\nfirst() {\n\techo 5\n}\n",
		"p/p_test.toy": ". ./lone/lone.toy\n. ./p/p.toy\ncheck() {\n\tclamp 3\n}\n" +
			"test_clamp() {\n\tcheck\n}\ntest_floor() {\n\tfloor\n}\ntest_twice() {\n\tfloor\n}\n",
		// A second test of the name test_twice, in a file that sources less.
		"p/more_test.toy": ". ./lib/lib.toy\ntest_twice() {\n\tspare\n}\n",
		// No run takes a test of a file with this first line.
		"p/gen_test.toy": "#toy:build ignore\n. ./p/p.toy\ntest_gen() {\n\tidle\n}\n",
		// Not asked for.
		"q/q_test.toy": ". ./q/q.toy\ntest_spare() {\n\tspare\n}\n",
		// A dir without a test.
		"none/none.toy": "none() {\n\t:\n}\n",
		// A test that calls nothing: known, with an empty set.
		"alone/alone_test.toy": "test_alone() {\n\t:\n}\n",
		// A sourced file whose last line, a call, has no newline.
		"tail/tail.toy":      "last() {\n\t:\n}\nlast",
		"tail/tail_test.toy": ". ./tail/tail.toy\ntest_tail() {\n\t:\n}\n",
		// A file that does not parse, and one that is not there: unknown.
		"broken/broken.toy":      "broken() {\n",
		"broken/broken_test.toy": ". ./broken/broken.toy\ntest_broken() {\n\t:\n}\n",
		"lost/lost_test.toy":     ". ./lost/lost.toy\ntest_lost() {\n\t:\n}\n",
		// A file that runs another way than by a line of its own that sources
		// it, in a function or outside: unknown.
		"inside/inside_test.toy": "test_inside() {\n\t. ./q/q.toy\n\tfloor\n}\n",
		"script/script_test.toy": "bash ./q/q.toy\ntest_script() {\n\t:\n}\n",
	} {
		fixture.WriteFile(t, filepath.Join(dir, name), src)
	}
	dirs := []string{"p", "none", "alone", "tail", "broken", "lost", "inside", "script"}
	argv := Toy{}.TestCallsCommand(dirs)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	got, err := Toy{}.ParseTestCalls(dirs, stdout)

	calls := func(funcs ...string) map[lang.Function]bool {
		set := map[lang.Function]bool{}
		for _, f := range funcs {
			file, name, _ := strings.Cut(f, " ")
			set[lang.Function{File: file, Name: name}] = true
		}
		return set
	}
	want := map[string]map[string]map[lang.Function]bool{
		"p": {
			"test_clamp": calls("p/p_test.toy check", "p/p.toy clamp", "q/q.toy floor", "lib/lib.toy top", "lone/lone.toy first"),
			"test_floor": calls("q/q.toy floor", "lib/lib.toy top", "lone/lone.toy first"),
			"test_twice": calls("q/q.toy floor", "q/q.toy spare", "lib/lib.toy top", "lone/lone.toy first"),
		},
		"none":  {},
		"alone": {"test_alone": {}},
		"tail":  {"test_tail": calls("tail/tail.toy last")},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ParseTestCalls = %v, %v; want %v", got, err, want)
	}
}

// Output that the command did not write gives an error that names the file, no
// answer (#2069).
func TestTestCallsOfTornOutput(t *testing.T) {
	for name, torn := range map[string]string{
		"no base64":          "content\tp/p_test.toy\t!\n",
		"a cut content line": "content\tp/p_test.toy",
		"a cut sources line": "sources\tp/p_test.toy",
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Toy{}.ParseTestCalls([]string{"p"}, []byte("p/p_test.toy\n"+torn))
			if err == nil || !strings.Contains(err.Error(), "p/p_test.toy") {
				t.Errorf("ParseTestCalls = %v, %v; want an error that names p/p_test.toy", got, err)
			}
		})
	}
}
