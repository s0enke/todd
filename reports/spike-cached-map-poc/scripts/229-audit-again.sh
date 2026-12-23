export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; go run ./.poc/audit internal/testrun internal/covermap internal/staleness > /w/.poc/229-audit.tsv 2> /w/.poc/229-audit.err; echo "rc=$?"; awk -F'\t' 'NR>1 && $1 ~ /MapQ|Runs/ {print $1, "core", $2, "adapter", $3, "test", $5}' /w/.poc/229-audit.tsv
