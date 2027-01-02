package logfile

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
)

// linesOf are the lines of the file, each from its level on: the time before
// it is another one in each run.
func linesOf(t *testing.T, path string) (lines []string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(b)) {
		_, rest, _ := strings.Cut(line, `,"level":`)
		lines = append(lines, rest)
	}
	return lines
}

// Each event is one more line at the end of the metrics file and of the log
// of the check, and the two files get the same line.
func TestFilesAppendTheSameLineToBoth(t *testing.T) {
	dir := t.TempDir()
	f := Files{Metrics: filepath.Join(dir, "metrics.jsonl"), Log: filepath.Join(dir, "log.jsonl")}

	f.Hear(domainevent.Origin{}, domainevent.TestsSelected{Package: "calc", Whole: "new"})
	f.Hear(domainevent.Origin{}, domainevent.StoreMissOfPackage{Store: "red", Package: "calc"})

	want := []string{
		`"INFO","msg":"selection","package":"calc","whole":"new"}` + "\n",
		`"INFO","msg":"store miss","store":"red","package":"calc"}` + "\n",
	}
	for _, path := range []string{f.Metrics, f.Log} {
		if got := linesOf(t, path); !slices.Equal(got, want) {
			t.Errorf("%s: lines %q, want %q", filepath.Base(path), got, want)
		}
	}
}

// A file that is not set gets no line, and the other one still does.
func TestFilesWriteOnlyTheFileThatIsSet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "set.jsonl")
	for name, f := range map[string]Files{"metrics": {Metrics: path}, "log": {Log: path}} {
		t.Run(name, func(t *testing.T) {
			_ = os.Remove(path) // of the other case

			f.Hear(domainevent.Origin{}, domainevent.TestsSelected{Package: "calc"})

			if got := linesOf(t, path); len(got) != 1 {
				t.Errorf("lines %q, want one", got)
			}
		})
	}
}

// The check id and then the route end each line. An empty one is left out.
func TestFilesPutTheOriginOnTheLine(t *testing.T) {
	for name, c := range map[string]struct {
		of   domainevent.Origin
		want string // the end of the line
	}{
		"check and route": {domainevent.Origin{CheckID: "c1", Route: "weakened"}, `,"check_id":"c1","route":"weakened"}`},
		"only a check":    {domainevent.Origin{CheckID: "c1"}, `,"check_id":"c1"}`},
		"only a route":    {domainevent.Origin{Route: "weakened"}, `,"route":"weakened"}`},
		"none":            {domainevent.Origin{}, `}`},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "log.jsonl")

			Files{Log: path}.Hear(c.of, domainevent.TestsSelected{Package: "calc"})

			want := []string{`"INFO","msg":"selection","package":"calc","whole":""` + c.want + "\n"}
			if got := linesOf(t, path); !slices.Equal(got, want) {
				t.Errorf("lines %q, want %q", got, want)
			}
		})
	}
}

// A new file gets the mode of any file that todd writes: the umask still
// applies to it.
func TestFilesMakeAFileThatOthersCanRead(t *testing.T) {
	dir := t.TempDir()
	ref, log := filepath.Join(dir, "ref"), filepath.Join(dir, "log.jsonl")
	if err := os.WriteFile(ref, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	want, err := os.Stat(ref)
	if err != nil {
		t.Fatal(err)
	}

	Files{Log: log}.Hear(domainevent.Origin{}, domainevent.TestsSelected{})

	if got, err := os.Stat(log); err != nil || got.Mode() != want.Mode() {
		t.Errorf("log: %v, %v, want mode %v", got, err, want.Mode())
	}
}

// An event with no line is a programming error: Hear panics and writes no
// file.
func TestFilesPanicOnAnEventWithNoLine(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log.jsonl")
	defer func() {
		said, _ := recover().(string)
		if !strings.Contains(said, "logfile.unlined") {
			t.Errorf("panic %q, want one that names logfile.unlined", said)
		}
		if _, err := os.Stat(log); !os.IsNotExist(err) {
			t.Errorf("log file: %v, want none", err)
		}
	}()

	Files{Log: log}.Hear(domainevent.Origin{}, unlined{})
}
