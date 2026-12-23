export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo/internal/covcache && for f in *.go; do [ "$(grep -c -v '^\s*$\|^//\|^package' $f)" = 0 ] && rm $f; done; ls | wc -l
