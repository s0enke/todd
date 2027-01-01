package mutation

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
)

// answers is where the detection map keeps the answers of a package's
// functions under one key (#1391, #2068): oc and production give the key, and
// key is its name in the metrics, "functions", "reach" or "tree". fresh says
// what a mutant read that the key does not cover ("": nothing), nil for the key
// of the whole tree, which takes every answer. That key holds no test file, so
// an answer can outlive a change of one that only a mutant read (#2196). of
// says how the answer of function f, whose chosen tests have ids, is kept under
// the key, or why the key is unknown for f (#2069); nil: with the ids alone.
type answers struct {
	key        string
	oc         *outcomes.Check
	production map[string]string
	fresh      func(*lang.Reads) string
	of         func(f string, ids map[string]string) (u under, why string)
}

// under is how the answer of one function is kept under a key (#2069): code is
// what the key holds beside the tree and the command, tests are the values of
// answer.Tests by chosen test, and could says whether a test could call the
// function, nil for a key that holds the code of each function.
type under struct {
	code  []string
	tests map[string]string
	could func(test string) bool
}

// unfit is the first mutant of ds that an answer under a's key can't have, and
// why; "" if there is none. A mutant that does not compile ran no test, so it
// read nothing.
func (a answers) unfit(ds []detection) (mutant, why string) {
	if a.fresh == nil {
		return "", ""
	}
	for _, d := range ds {
		if d.Unbuilt {
			continue
		}
		if why := a.fresh(d.Read); why != "" {
			return d.Mutant.ID, why
		}
	}
	return "", ""
}

// freshReads gives what a mutant read that the tests of package dir pkg do not
// read without it (#2068), "" for nothing: the first folder, file or program.
// Whoever has no record (nil) may have read anything.
func (s Selection) freshReads(pkg string) func(*lang.Reads) string {
	names := s.reads(pkg)
	runs := runsIn(s.cov, pkg, s.l)
	programs := map[string]bool{}
	for _, u := range s.cov.Units {
		if runs(u.Package) {
			for _, p := range u.Read.Programs {
				programs[p] = true
			}
		}
	}
	return func(r *lang.Reads) string {
		switch {
		case r == nil:
			return "no record"
		case r.All:
			return "every file"
		case len(r.Dirs) > 0: // tests that list a folder have no key of the reach (reachDirs)
			return "folder " + r.Dirs[0]
		}
		for _, name := range slices.Concat(r.Files, r.Stats) {
			if !names[name] {
				return "file " + name
			}
		}
		for _, p := range r.Programs {
			if !programs[p] {
				return "program " + p
			}
		}
		return ""
	}
}

// mutantReads are the reads of the mutants of report b by mutant id; none for
// an l that does not know them (#2068).
func mutantReads(l lang.Language, b []byte) map[string]*lang.Reads {
	if r, ok := l.(lang.MutantReader); ok {
		return r.MutantReads(b)
	}
	return nil
}

// joined is what two runs of a mutant read (#2068): no record if one of them
// has none.
func joined(a, b *lang.Reads) *lang.Reads {
	if a == nil || b == nil {
		return nil
	}
	both := func(x, y []string) []string {
		all := slices.Concat(x, y)
		slices.Sort(all)
		return slices.Compact(all)
	}
	return &lang.Reads{
		All:      a.All || b.All,
		Files:    both(a.Files, b.Files),
		Dirs:     both(a.Dirs, b.Dirs),
		Stats:    both(a.Stats, b.Stats),
		Programs: both(a.Programs, b.Programs),
	}
}
