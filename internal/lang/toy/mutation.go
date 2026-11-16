package toy

// report is where the mutation run writes its records.
const report = ".todd-toy-mutation"

// mutate is toy's mutation runner, an sh script. Its arguments: the test
// runner, the report, then the functions to mutate (all if none). Toy's one
// mutator removes a statement: each body line in turn becomes ":", the
// tests run, and a "killed <file> <line>" record goes to the report when a
// test fails, else "survived <file> <line>".
const mutate = `r=$1 out=$2
shift 2
want=" $* "
: > "$out"
for f in *.toy; do
	case "$f" in *_test.toy) continue ;; esac
	cp "$f" "$f.orig"
	for l in $(awk -v want="$want" '
		/^[A-Za-z0-9_]+\(\) \{$/ { name = substr($0, 1, index($0, "(") - 1); body = 1; next }
		body && $0 == "}" { body = 0; next }
		body && (want == "  " || index(want, " " name " ")) { print NR }' "$f.orig"); do
		awk -v l="$l" 'NR == l { print ":"; next } { print }' "$f.orig" > "$f"
		if sh -c "$r" | grep -q '^fail '; then echo "killed $f $l"; else echo "survived $f $l"; fi >> "$out"
	done
	mv "$f.orig" "$f"
done`

// Mutation runs toy's mutation runner on the project's production files:
// only the functions funcs unless nil. A toy project is one package, so
// dir is ".".
func (Toy) Mutation(dir string, funcs []string) ([]string, string) {
	return append([]string{"sh", "-c", mutate, "sh", run, report}, funcs...), report
}
