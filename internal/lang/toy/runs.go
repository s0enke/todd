package toy

import (
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// run is toy's test runner, a bash script; all of toy runs under bash. A
// .toy file bash -n rejects is toy's build failure: it prints a
// "build-failed <file>" record, and its package runs no test. Each dir with
// a .toy file is a package (#769): the root's first, then each subdir's
// after a "package <dir>" record. For each _test.toy file of a package that
// builds, except one whose first line is "#toy:build ignore" (toy's build
// constraint, #1410: a file with it is neither built nor run), each test_
// function (only those its arguments name, if any) runs
// from the root in a subshell with the file sourced, its output dropped,
// and prints a "pass <test>" or "fail <test>" record. With toy_log set
// (trace), the subshell is traced and traced prints what it read before the
// record. With toy_dir set (a mutation run), only that package runs. The
// runner's own names start with toy_, a prefix toy keeps for itself
// (#836): a test sees no other name it did not set, and its file gets no
// arguments.
//
// A test that calls a command bash cannot find (a function no toy file
// defines, or a missing external command such as a typo'd ech) fails its
// package's build too (#814), as an unknown name does not compile in Go:
// bash's command_not_found_handle notes the test file in a temp dir
// outside the project, and the package prints "build-failed <file>" in
// place of its test records. Unlike Go, only calls that run are caught: an
// undefined call no test reaches goes unseen.
//
// A test that ends without returning crashed (#815): a fatal shell error
// (an unset ${m:?}, a division by zero), a signal, or an exit ends its
// subshell before the runner notes the return in its temp dir, and it
// prints a "panic <test>" record. An exit counts too, a toy
// simplification: Go reports an os.Exit in a test as a failure, not a
// panic.
//
// A test that calls toy_skip ends there as passed (#791): Go's Parse
// counts a skipped test as run, so toy needs no skip record.
const run = `shopt -s globstar nullglob
toy_tmp=$(mktemp -d)
trap 'rm -rf "$toy_tmp"' EXIT
command_not_found_handle() { echo "$toy_f" >> "$toy_tmp/calls"; return 127; }
toy_skip() { : > "$toy_tmp/returned"; exit 0; }
toy_dirs=.
for toy_f in */**/*.toy; do case " $toy_dirs " in *" ${toy_f%/*} "*) ;; *) toy_dirs="$toy_dirs ${toy_f%/*}" ;; esac; done
for toy_d in ${toy_dir:-$toy_dirs}; do
	toy_p=${toy_d#.}; toy_p=${toy_p:+$toy_p/}
	[ "$toy_d" = . ] || echo "package $toy_d"
	for toy_f in "$toy_p"*.toy; do [ "$(head -n 1 "$toy_f")" = "#toy:build ignore" ] && continue; bash -n "$toy_f" 2>/dev/null || { echo "build-failed $toy_f"; continue 2; }; done
	rm -f "$toy_tmp/calls"
	toy_recs=$(for toy_f in "$toy_p"*_test.toy; do
		[ "$(head -n 1 "$toy_f")" = "#toy:build ignore" ] && continue
		for toy_t in $(sed -n 's/^\(test_[A-Za-z0-9_]*\)() {$/\1/p' "$toy_f"); do
			if [ $# -gt 0 ]; then case " $* " in *" $toy_t "*) ;; *) continue ;; esac; fi
			toy_s=$EPOCHREALTIME
			rm -f "$toy_tmp/returned"
			if (set --; ${toy_log:+tracing .top}; . "./$toy_f" && ${toy_log:+tracing} && "$toy_t"; toy_st=$?; : > "$toy_tmp/returned"; exit $toy_st) >/dev/null; then toy_r=pass; else toy_r=fail; fi
			[ -e "$toy_tmp/returned" ] || toy_r=panic
			${toy_log:+traced}
			echo "$toy_r $toy_t"
		done
	done)
	if [ -e "$toy_tmp/calls" ]; then echo "build-failed $(head -n 1 "$toy_tmp/calls")"; elif [ -n "$toy_recs" ]; then printf '%s\n' "$toy_recs"; fi
done
for toy_d in $toy_asked; do
	for toy_f in "$toy_d"/*.toy; do [ "$(head -n 1 "$toy_f")" = "#toy:build ignore" ] || continue 2; done
	printf '%s\n' "package $toy_d" "build-failed $toy_d"
done`

// NamedTestsCommand runs only the named tests, in any test file; none if
// it names none.
func (Toy) NamedTestsCommand(limit time.Duration, tests []string) []string {
	return named(tests)
}

// UnitsCommand runs the tests of units; none if none, all for a unit of
// the whole package. A whole package below the root that no built file is
// in fails its build, as in Go (#2201): toy_asked tells the run which ones
// units ask for. The limit is not passed on: todd's own run timeout stops
// it.
func (Toy) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	tests, all := testsOf(units)
	if !all {
		return named(tests)
	}
	argv := []string{"bash", "-c", run, "bash"}
	var asked []string
	for _, u := range units {
		if u.Test == "" && u.Package != "." {
			asked = append(asked, u.Package)
		}
	}
	if len(asked) == 0 {
		return argv
	}
	return append([]string{"env", "toy_asked=" + strings.Join(asked, " ")}, argv...)
}

// testsOf are the names of the tests of units; all: one is of the whole
// package (no test name), toy's only one.
func testsOf(units []lang.Unit) (tests []string, all bool) {
	for _, u := range units {
		if u.Test == "" {
			return nil, true
		}
		tests = append(tests, u.Test)
	}
	return tests, false
}

// named runs the named tests; none if none, but the packages still build.
func named(tests []string) []string {
	if len(tests) == 0 {
		tests = []string{""} // a name no test has: the packages still build
	}
	return append([]string{"bash", "-c", run, "bash"}, tests...)
}

// UnitResults reads the test command's records: each test is a unit of
// the package of the package record before it ("." before any, #769), and
// whether it passed. A package that does not build is (package, "") false.
func (Toy) UnitResults(stdout []byte) map[lang.UnitID]bool {
	out := map[lang.UnitID]bool{}
	pkg := "."
	for line := range strings.Lines(string(stdout)) {
		verdict, rest, ok := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		if verdict == "package" {
			pkg = rest
		} else if verdict == "build-failed" {
			out[lang.UnitID{pkg, ""}] = false
		} else if ok {
			out[lang.UnitID{pkg, rest}] = verdict == "pass"
		}
	}
	return out
}

// trace sets up a run that says what each test read: the coverage map's run,
// which has toy_trace set (Units), and each mutant's run (#2197), which has not.
// toy_log is the dir of the traces. tracing, in a test's subshell,
// writes bash's trace of it to its own file; traced, after it, turns that
// file, in the coverage map's run, into a "ran <file> <line>" record per line of
// a .toy file it ran, after a "took <microseconds>" record of the test's run. A bash the
// test starts traces to the same file (#783): tracing exports BASH_ENV,
// whose file sets the trace up at the child's start, as bash takes no PS4
// from the environment when run as root. Only the test's subshell gets it:
// only bash children, not sh, and none that closes fd 3.
//
// What a test read is what its trace names, with that of its test file's top
// level (a file of its own, .top): a "read <file>" record per word that is a
// file, a "listed <dir>" record per word that is a dir (#1391). A sourced
// file is no read one if it is the test file or one whose source line in it
// the listing names: ". ./<path>.toy" (DepsCommand). The trace names neither the
// file of an input redirect nor the dir after a cd, so a file with one gives
// an "untold <file>" record, as does a word with ".." in it that names a
// file or dir: it is not its path. Not seen: a file that was
// not there, and one a glob would match later.
const trace = `PS4='+${BASH_SOURCE}:${LINENO} '
toy_log=.todd-toy-trace
mkdir -p "$toy_log"
printf '%s\n' "PS4='$PS4'" BASH_XTRACEFD=3 'set -x' > "$toy_log/env"
tracing() { set +x; : > "$toy_log/$toy_t"; exec 3>"$toy_log/$toy_t$1"; BASH_XTRACEFD=3; export BASH_ENV="$PWD/$toy_log/env"; set -x; }
traced() {
	if [ -n "$toy_trace" ]; then
		echo "took $((${EPOCHREALTIME/./} - ${toy_s/./}))"
		sed -n 's|^++*\(\./\)\{0,1\}\([^: ]*\.toy\):\([0-9]*\) .*|ran \2 \3|p' "$toy_log/$toy_t" | sort -u
	fi
	sed 's/^++*[^ ]* //; s/^\. /:/' "$toy_log/$toy_t.top" "$toy_log/$toy_t" | tr " \t\"'=" '\n' | sort -u | while read -r toy_w; do
		toy_src=
		case $toy_w in
		":./$toy_f") toy_src=1 ;;
		:./*.toy) grep -qxF ". ${toy_w#:}" "$toy_f" && toy_src=1 ;;
		esac
		toy_w=${toy_w#:}
		toy_w=${toy_w%/}; [ "$toy_w" = "$PWD" ] && toy_w=.
		toy_w=${toy_w#"$PWD"/}; toy_w=${toy_w#./}
		case $toy_w in *..*) [ -e "$toy_w" ] && echo "untold $toy_w"; continue ;; ''|/*|"$toy_log"*) continue ;; esac
		if [ -d "$toy_w" ]; then echo "listed $toy_w"; elif [ -f "$toy_w" ]; then
			[ -n "$toy_src" ] || echo "read $toy_w"
			grep -qE '<|(^|[^A-Za-z0-9_])(cd|pushd) ' "$toy_w" && echo "untold $toy_w"
		fi
	done | sort -u
}`
