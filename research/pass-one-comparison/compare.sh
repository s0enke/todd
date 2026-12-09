#!/bin/sh
# usage: compare.sh <dir with old/ and helper/>
# Per package: the mutants the old path judged (distinct ids on its "pass 1
# mutant" lines; both paths take the same listing), then per side the
# survivors, wall time and problem, and the helper's "pass 1 stats" (own
# builds, whole-package fallback, type-check removals). Then every survivor
# that only one side has.
set -eu
d=$1
row() { # side pkg-basename -> "survivors wall problem"
	jq -r '"\(.survivors|length)\t\(.wall_s|floor)s\t\(.problem)"' "$d/$1/$2.json"
}
printf 'package\tmutants\told survivors\told wall\told problem\thelper survivors\thelper wall\thelper problem\townBuilds\twholeFallback\ttypeCheckRemoved\n'
for f in $(cd "$d/old" && ls *.json); do
	b=${f%.json}
	m=$(jq -r 'select(.msg=="pass 1 mutant") | .id' "$d/old/$b.metrics.jsonl" 2>/dev/null | sort -u | wc -l | tr -d ' ')
	if [ -f "$d/helper/$f" ]; then
		h=$(row helper "$b")
		s=$(jq -r 'select(.msg=="pass 1 stats") | "\(.ownBuilds)\t\(.wholeFallback)\t\(.typeCheckRemoved)"' "$d/helper/$b.metrics.jsonl" 2>/dev/null | tail -1)
	else
		h="-	-	missing" s=
	fi
	printf '%s\t%s\t%s\t%s\t%s\n' "$(jq -r .package "$d/old/$f")" "$m" "$(row old "$b")" "$h" "$s"
done
echo
echo "survivors on one side only (< old, > helper):"
for f in $(cd "$d/old" && ls *.json); do
	[ -f "$d/helper/$f" ] || continue
	jq -r '.survivors[]' "$d/old/$f" | sort > "$d/.o"
	jq -r '.survivors[]' "$d/helper/$f" | sort > "$d/.h"
	diff "$d/.o" "$d/.h" | grep '^[<>]' | sed "s|^|$(jq -r .package "$d/old/$f") |" || true
done
rm -f "$d/.o" "$d/.h"
