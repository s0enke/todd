export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo && git mv internal/covcache internal/runport/cached
