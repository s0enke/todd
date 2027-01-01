package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// stdin makes text the standard input of the test.
func stdin(t *testing.T, text string) {
	t.Helper()
	name := filepath.Join(t.TempDir(), "in")
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	was := os.Stdin
	os.Stdin = file
	t.Cleanup(func() {
		os.Stdin = was
		_ = file.Close()
	})
}

// The config, the plan and the listing come from one document on stdin
// (#1813), each as its file gave it before. An entry of the listing stays
// verbatim.
func TestInputsFromStdin(t *testing.T) {
	t.Chdir(t.TempDir())
	stdin(t, `{"config":{"Pkg":"calc","Workers":2,"Reruns":"alone","CheckOnly":true},`+
		`"plan":[{"n":1,"mutant":"a","tests":["TestA"],"runs":["^TestA$"],"limit_ms":5,"cpu_limit_ms":7,"pkg":"use"},{"n":2,"mutant":"b"}],`+
		`"listing":[{"ID":"a", "Diff":"<d>"},{"ID":"b"}]}`)

	cfg, plan, listing, problem := inputs()

	wantPlan := []mutant{{N: 1, ID: "a", Tests: []string{"TestA"}, Runs: []string{"^TestA$"}, LimitMs: 5, CPULimitMs: 7, Pkg: "use"}, {N: 2, ID: "b"}}
	wantListing := []entry{raw(`{"ID":"a", "Diff":"<d>"}`), raw(`{"ID":"b"}`)}
	if want := (config{Pkg: "calc", Workers: 2, Reruns: "alone", CheckOnly: true}); cfg != want || problem != "" {
		t.Errorf("config %+v, problem %q; want %+v", cfg, problem, want)
	}
	if !reflect.DeepEqual(plan, wantPlan) || !reflect.DeepEqual(listing, wantListing) {
		t.Errorf("plan %+v, listing %s; want %+v, %s", plan, listing, wantPlan, wantListing)
	}
}

// Empty stdin is a problem, also beside the input files of an older todd: the
// helper opens none of them (#1813).
func TestInputsEmptyStdin(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{"config": `{"Pkg":"calc","Workers":1}`, "plan": `[{"n":1,"mutant":"a"}]`, "listing": `[{"ID":"a"}]`} {
		writeExecutable(t, filepath.Join(root, ".todd-passone", name+".json"), text)
	}
	t.Chdir(root)
	stdin(t, "")

	if _, _, _, problem := inputs(); problem != "todd: the inputs on stdin: unexpected end of JSON input" {
		t.Errorf("problem %q; want the empty stdin named", problem)
	}
}

// Without an input that decodes, the helper prints nothing on stdout, says why
// on stderr and fails: never an empty answer (Q148, #1813).
func TestMainReadsStdin(t *testing.T) {
	if os.Getenv("TODD_PASSONE_STDIN_REEXEC") == "1" {
		main()
		os.Exit(0) // no PASS on stdout
	}
	const cfg, plan, listing = `"config":{"Pkg":"calc","Workers":1,"CheckOnly":true}`, `"plan":[{"n":1,"mutant":"a"}]`, `"listing":[{"ID":"a"}]`
	for name, c := range map[string]struct {
		in, stdout, stderr string
		exit               int
	}{
		"the three inputs": {"{" + cfg + "," + plan + "," + listing + "}", `{"report":{"escaped":[{"ID":"a"}]`, "", 0},
		"cut short":        {"{" + cfg + "," + plan, "", "todd: the inputs on stdin: unexpected end of JSON input\n", 1},
		"does not parse":   {"no JSON", "", "todd: the inputs on stdin: invalid character 'o' in literal null (expecting 'u')\n", 1},
		"no config":        {"{" + plan + "," + listing + "}", "", "todd: the config on stdin: unexpected end of JSON input\n", 1},
		"no plan":          {"{" + cfg + "," + listing + "}", "", "todd: the plan on stdin: unexpected end of JSON input\n", 1},
		"no listing":       {"{" + cfg + "," + plan + "}", "", "todd: the listing on stdin: unexpected end of JSON input\n", 1},
		"no workers":       {`{"config":{"Pkg":"calc"},` + plan + "," + listing + "}", "", "todd: the config has 0 workers, want at least one\n", 1},
	} {
		t.Run(name, func(t *testing.T) {
			helper := exec.Command(os.Args[0], "-test.run=^TestMainReadsStdin$")
			helper.Dir = t.TempDir()
			helper.Env = append(os.Environ(), "TODD_PASSONE_STDIN_REEXEC=1")
			helper.Stdin = strings.NewReader(c.in)
			var stdout, stderr bytes.Buffer
			helper.Stdout, helper.Stderr = &stdout, &stderr

			_ = helper.Run()

			out := stdout.String()
			if c.stdout != "" { // the report is the last line, after the verdicts and the progress
				lines := strings.Split(strings.TrimSpace(out), "\n")
				out = lines[len(lines)-1]
			}
			if exit := helper.ProcessState.ExitCode(); exit != c.exit || !strings.HasPrefix(out, c.stdout) || c.stdout == "" && out != "" || stderr.String() != c.stderr {
				t.Errorf("exit code %d, stdout %q, stderr %q; want %d, %q, %q", exit, &stdout, &stderr, c.exit, c.stdout, c.stderr)
			}
		})
	}
}
