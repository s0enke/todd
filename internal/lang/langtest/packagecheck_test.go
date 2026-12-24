package langtest

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// answered is toy whose command prints a package, the answer for each file;
// its map run lists the package alias too, in the dir geo.
type answered struct {
	toy.Toy
	script string
	err    error
	mapErr error
}

func (a answered) TestFilePackagesCommand([]string) []string {
	return []string{"sh", "-c", a.script}
}

func (a answered) ParseTestFilePackages(files []string, stdout []byte) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range files {
		if pkg := strings.TrimSpace(string(stdout)); pkg != "" {
			out[f] = pkg
		}
	}
	return out, a.err
}

func (a answered) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := a.Toy.ParseUnits(stdout)
	if err == nil {
		m.Packages["alias"] = "geo"
	}
	return m, errors.Join(err, a.mapErr)
}

// testless is toy that reads no file's tests.
type testless struct{ toy.Toy }

func (testless) Tests([]byte) (map[string]string, error) { return nil, errors.New("no tests") }

// mapFiled is toy whose map run prints a file of its own, the map.
type mapFiled struct{ toy.Toy }

func (mapFiled) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Files: map[string][]byte{"map/list": []byte("package geo\n")}, Argv: []string{"cat", "map/list"}}
}

// unstartable is answered whose command is no program.
type unstartable struct{ answered }

func (unstartable) TestFilePackagesCommand([]string) []string { return []string{"./no-such-program"} }

// A row's package fact is the dir of the package the adapter names for the
// step's test file (#1917): the adapter's own coverage map run says which
// dir the package has. If the row's run has a result of a test of the file,
// one is of that package. A failure names the row and the field. An adapter
// that lacks the fact skips the field; one that does not know the file, or
// whose command or map fails, fails it.
func TestCheckPackage(t *testing.T) {
	const geoTest = "test_area() {\n\t:\n}\n"
	built := corpus.Change{File: "geo/geo_test.toy", Append: "test_more() {\n\t:\n}\n"}
	unbuilt := corpus.Change{File: "geo/e2e_test.toy", Write: "#toy:build ignore\ntest_e2e() {\n\tfalse\n}\n"}
	for _, tc := range []struct {
		name string
		l    lang.Language
		step corpus.Change
		pkg  string
		err  string // in the error; "" none
	}{
		{"a built file", toy.Toy{}, built, "geo", ""},
		{"a built file in the root", toy.Toy{}, corpus.Change{File: "calc_test.toy", Append: "test_more() {\n\t:\n}\n"}, ".", ""},
		{"a file no build compiles", toy.Toy{}, unbuilt, "geo", ""},
		{"not so", toy.Toy{}, built, ".", `s/step1: package of geo/geo_test.toy: "geo", its dir "geo", want "."`},
		{"no such package", answered{script: "echo lib"}, unbuilt, "geo", `s/step1: package of geo/e2e_test.toy: "lib", its dir "", want "geo"`},
		{"the command's answer", answered{script: "echo geo"}, built, "geo", ""},
		{"the command runs in the row's tree", answered{script: "test -f geo/e2e_test.toy && echo geo"}, unbuilt, "geo", ""},
		{"another name than its units'", answered{script: "echo alias"}, built, "geo", `s/step1: package of geo/geo_test.toy: "alias", but the run has no result of its test_`},
		{"another name, and no units", answered{script: "echo alias"}, unbuilt, "geo", ""},
		{"not known", answered{script: "true"}, built, "geo", `s/step1: package of geo/geo_test.toy: "", its dir "", want "geo"`},
		{"the command fails after output", answered{script: "echo geo; exit 1"}, built, "geo", "s/step1: package: the command: exit 1"},
		{"the command can't start", unstartable{}, built, "geo", "s/step1: package: the command: "},
		{"the output does not parse", answered{script: "echo geo", err: errors.New("cut")}, built, "geo", "s/step1: package: cut"},
		{"the map does not parse", answered{script: "echo geo", mapErr: errors.New("no map")}, built, "geo", "s/step1: package: the map: no map"},
		{"no such file", toy.Toy{}, corpus.Change{File: "geo/geo_test.toy", Remove: true}, "geo", "s/step1: package: open "},
		{"the tests do not parse", testless{}, built, "geo", "s/step1: package: the tests: no tests"},
		{"the map run's own files", mapFiled{}, built, "geo", ""},
		{"an adapter without the fact", unlisted{toy.Toy{}}, built, "lib", ""},
		{"no field", answered{script: "exit 1"}, built, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			files := map[string]string{"calc.toy": calc, "calc_test.toy": calcTest, "geo/geo.toy": "area() {\n\t:\n}\n", "geo/geo_test.toy": geoTest}
			r := Row{Name: "s/step1", Want: "green", Files: files, Changes: []corpus.Change{tc.step}, Step: tc.step, Package: tc.pkg}

			err := r.Check(tc.l, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
