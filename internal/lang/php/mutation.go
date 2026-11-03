package php

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// mutationReport is Mutation's report: Infection's JSON log and the root
// the run saw, as the log's paths are absolute.
type mutationReport struct {
	Root string
	Log  struct{ Escaped, Uncovered []logEntry }
}

type logEntry struct {
	Mutator struct {
		MutatorName, OriginalFilePath, OriginalSourceCode, MutatedSourceCode string
		OriginalStartLine                                                    int
	}
}

// infection is the pinned Infection PHAR and its sha256 (#284). The PHAR
// bundles the Codeception adapter: the project's composer.lock stays as it
// is.
const (
	infectionURL = "https://github.com/infection/infection/releases/download/0.35.8/infection.phar"
	infectionSHA = "b2049ae1bff43d9dc82831c2833005005eb62d5180cd518892af93fc8e23ddc5"
)

// infectionRun fetches the PHAR into the user's cache once and checks it,
// writes Infection's config for the source dir $1 and runs Infection on one
// thread with Xdebug coverage. The report wraps Infection's log with the
// root the run saw. ponytail: the first run needs the network; an
// offline image can put the PHAR in the cache.
const infectionRun = `p=${XDG_CACHE_HOME:-$HOME/.cache}/todd/infection-0.35.8.phar
[ -f "$p" ] || { mkdir -p "${p%/*}" && curl -fsSL -o "$p.$$" ` + infectionURL + ` && echo "` + infectionSHA + `  $p.$$" | sha256sum -c - >/dev/null && mv "$p.$$" "$p"; } || exit 1
printf '{"source": {"directories": ["%s"]}, "logs": {"json": ".todd-infection.log"}, "testFramework": "codeception", "tmpDir": ".todd-infection"}' "$1" > .todd-infection.json5
XDEBUG_MODE=coverage php "$p" --configuration=.todd-infection.json5 --threads=1 --with-uncovered --no-interaction --no-progress --test-framework-options="$2" >&2 || exit $?
{ printf '{"root": "%s", "log": ' "$(pwd -P)"; cat .todd-infection.log; echo '}'; } > .todd-mutation.json`

// Mutation runs Infection on the production files in dir (relative to the
// project root). It writes .todd-mutation.json into the root. ponytail:
// Infection cannot pick functions, so funcs is ignored and the whole dir is
// mutated; todd keeps the mutants on changed lines.
func (p PHP) Mutation(dir string, _ []string) ([]string, string) {
	return []string{"sh", "-c", infectionRun, "sh", dir, p.Suites}, ".todd-mutation.json"
}

// ParseSurvivors reads the report: the escaped mutants and those no test
// ran.
func (PHP) ParseSurvivors(b []byte) ([]lang.Mutant, error) {
	var r mutationReport
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	var out []lang.Mutant
	for _, e := range append(r.Log.Escaped, r.Log.Uncovered...) {
		m := e.Mutator
		file := strings.TrimPrefix(m.OriginalFilePath, r.Root+"/")
		d := diff(m.OriginalSourceCode, m.MutatedSourceCode)
		_, lines, _ := strings.Cut(d, "\n") // without the header: lines added above keep the ID
		out = append(out, lang.Mutant{
			File:    file,
			Line:    m.OriginalStartLine,
			Mutator: m.MutatorName,
			Diff:    d,
			ID:      fmt.Sprintf("%x", sha256.Sum256([]byte(file+"\x00"+m.MutatorName+"\x00"+lines))),
		})
	}
	return out, nil
}

// diff is a unified diff from a to b in one hunk without context: the
// lines between their common head and tail. Infection's own diff has no
// line numbers.
func diff(a, b string) string {
	as, bs := strings.SplitAfter(a, "\n"), strings.SplitAfter(b, "\n")
	head := 0
	for head < len(as) && head < len(bs) && as[head] == bs[head] {
		head++
	}
	tail := 0
	for tail < len(as)-head && tail < len(bs)-head && as[len(as)-1-tail] == bs[len(bs)-1-tail] {
		tail++
	}
	var d strings.Builder
	fmt.Fprintf(&d, "@@ -%d +%d @@\n", head+1, head+1)
	for _, l := range as[head : len(as)-tail] {
		d.WriteString("-" + l)
	}
	for _, l := range bs[head : len(bs)-tail] {
		d.WriteString("+" + l)
	}
	return d.String()
}
