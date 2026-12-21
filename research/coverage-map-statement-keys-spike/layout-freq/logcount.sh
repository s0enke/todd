#!/bin/sh
# Third count, from the guard log alone (jq, no transcripts): check rows by
# cause on production Go files of the todd roots, per window.
# usage: logcount.sh FROM TO   (RFC 3339, +01:00, compared as strings)
cd "$(dirname "$0")"
zcat mac/hook-metrics.jsonl.gz | jq -rn --arg from "$1" --arg to "$2" '
  reduce (inputs | select(.msg == "check start" or .msg == "check")) as $r ({roots: {}, n: {}};
    if $r.msg == "check start" then .roots[$r.check_id // ""] = ($r.root // "")
    else
      (.roots[$r.check_id // ""] // "") as $root
      | if ($r.time >= $from and $r.time <= $to)
           and (($r.file // "") | test("(^|/)(internal|cmd)/.*\\.go$"))
           and (($r.file // "") | test("_test\\.go$|/testdata/") | not)
           and ($root == "" or ($root | test("^/(home|Users)/[^/]+/Projects/todd[^/]*$")))
        then .n[($r.verdict // "?") + " " + (if $r.cause == "code-unchanged" then "code-unchanged" else "other" end)] += 1
        else . end
    end)
  | .n | to_entries[] | "\(.key)\t\(.value)"'
