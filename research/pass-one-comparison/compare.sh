#!/bin/sh
# usage: compare.sh <dir with old/ and helper/>
# Per package: the mutants the old path judged (distinct ids on its "pass 1
# mutant" lines; both paths take the same listing), then per side the
# survivors, wall time, problem and store hits, and the helper's "pass 1
# stats" (own builds, whole-package fallback, type-check removals). Store
# hits must be 0: each side runs with an empty store, so a hit means a side
# read a cached report. Then every survivor that only one side has, for the
# packages where neither side has a problem.
set -eu
d=$1
row() { # side pkg-basename -> "survivors wall problem hits"
	h=$(jq -r 'select(.msg=="store hit") | .msg' "$d/$1/$2.metrics.jsonl" 2>/dev/null | wc -l | tr -d ' ')
	jq -r --arg h "$h" '"\(.survivors // [] | length)\t\(.wall_s|floor)s\t\(.problem)\t\($h)"' "$d/$1/$2.json"
}
printf 'package\tmutants\told survivors\told wall\told problem\told store hits\thelper survivors\thelper wall\thelper problem\thelper store hits\townBuilds\twholeFallback\ttypeCheckRemoved\n'
for f in $(cd "$d/old" && ls *.json); do
	b=${f%.json}
	m=$(jq -r 'select(.msg=="pass 1 mutant") | .id' "$d/old/$b.metrics.jsonl" 2>/dev/null | sort -u | wc -l | tr -d ' ')
	if [ -f "$d/helper/$f" ]; then
		h=$(row helper "$b")
		s=$(jq -r 'select(.msg=="pass 1 stats") | "\(.ownBuilds)\t\(.wholeFallback)\t\(.typeCheckRemoved)"' "$d/helper/$b.metrics.jsonl" 2>/dev/null | tail -1)
	else
		h="-	-	missing	-" s=
	fi
	printf '%s\t%s\t%s\t%s\t%s\n' "$(jq -r .package "$d/old/$f")" "$m" "$(row old "$b")" "$h" "$s"
done
echo
hits=$(cat "$d"/old/*.metrics.jsonl "$d"/helper/*.metrics.jsonl 2>/dev/null | jq -r 'select(.msg=="store hit") | .msg' | wc -l | tr -d ' ')
[ "$hits" = 0 ] || echo "WARNING: $hits store hits; a side read cached reports, the comparison does not hold"
echo "survivors on one side only (< old, > helper):"
for f in $(cd "$d/old" && ls *.json); do
	[ -f "$d/helper/$f" ] || continue
	p=$(jq -r .package "$d/old/$f")
	if [ -n "$(jq -r .problem "$d/old/$f")$(jq -r .problem "$d/helper/$f")" ]; then
		echo "$p skipped: a side has a problem"
		continue
	fi
	jq -r '.survivors // [] | .[]' "$d/old/$f" | sort > "$d/.o"
	jq -r '.survivors // [] | .[]' "$d/helper/$f" | sort > "$d/.h"
	diff "$d/.o" "$d/.h" | grep '^[<>]' | sed "s|^|$p |" || true
done
rm -f "$d/.o" "$d/.h"
