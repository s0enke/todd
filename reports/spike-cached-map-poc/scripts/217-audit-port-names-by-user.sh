export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; go run ./.poc/audit internal/testrun internal/covermap internal/staleness > /w/.poc/216-audit.tsv 2> /w/.poc/216-audit.err; echo "rc=$?"; tail -5 /w/.poc/216-audit.err; wc -l /w/.poc/216-audit.tsv
