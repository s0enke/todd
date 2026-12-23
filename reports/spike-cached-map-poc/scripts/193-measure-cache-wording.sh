export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
gopls workspace_symbol -matcher=caseinsensitive cache > /w/.poc/193.out 2>&1; echo "gopls rc=$?"; wc -l < /w/.poc/193.out
# declared symbols with "cache" in the name, production files, by package
grep -v "_test.go" /w/.poc/193.out | grep "^/w/" | sed -E 's#^/w/([^:]*)/[^/:]*\.go:[0-9:-]+ #\1\t#' | awk -F'\t' '{split($2,a," "); print $1"\t"a[1]" "a[2]}' | sort | awk -F'\t' '{n[$1]++; s[$1]=s[$1]" "$2} END{for(p in n) print n[p]"\t"p"\t"s[p]}' | sort -rn | cut -c1-230
echo "--- files and packages named cache"
git -c safe.directory=/w ls-files | grep -i cache | grep -v "^docs/\|testdata" | head -30
