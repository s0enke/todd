export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; gofmt -l internal cmd *.go > /w/.poc/178-files.txt; wc -l < /w/.poc/178-files.txt
gofmt -w $(cat /w/.poc/178-files.txt); chown -R 1000:1000 internal cmd *.go
git -C /w -c safe.directory=/w diff --stat | tail -1
gofmt -l internal cmd *.go | wc -l
