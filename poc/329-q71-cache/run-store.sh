#!/bin/bash
# PoC for #329, part 1: the store survives kills and concurrent writers.
# Usage (repo root): $TODD_EXEC bash poc/329-q71-cache/run-store.sh
set -u
bash "$(dirname "$0")/build.sh" && cp /tmp/poc329/bin/store /tmp/store || exit 1
s=/tmp/outcomes.jsonl
rm -f $s
echo "1. 120 mutants, 100ms each, killed after 0.5s (SIGKILL):"
timeout -s KILL 0.5 /tmp/store $s 120 100; echo "   exit $? (137 = killed), records kept: $(wc -l < $s)"
echo "2. the same check again: runs only what is missing"
/tmp/store $s 120 100
echo "3. once more: nothing runs"
/tmp/store $s 120 100
echo "4. a torn last line (kill during a write), then 30 new mutants:"
printf '{"k":"deadbeef","cau' >> $s
/tmp/store $s 150 10
echo "   lines that do not parse: $(grep -cv '^{.*}$' $s) (the torn one), records: $(grep -c '^{.*}$' $s)"
echo "5. two checks at once on a fresh store, 500 mutants each, 1ms:"
rm -f $s
/tmp/store $s 500 1 & /tmp/store $s 500 1 & wait
echo "   lines: $(wc -l < $s), unparsable: $(grep -cv '^{.*}$' $s), distinct keys: $(sort -u $s | cut -d'"' -f4 | sort -u | wc -l)"
