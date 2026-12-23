export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# gopls: rename package runport to testrun (the directory and the packages below it move with it), then fake to testruntest
cd /w; f=internal/runport/maps.go
col=$(sed -n 1p $f | awk '{print index($0,"runport")}'); echo "== gopls rename $f:1:$col testrun"
gopls rename -w $f:1:$col testrun 2>&1 | tail -4; echo "rc=$?"
ls internal | tr '\n' ' '; echo; ls internal/testrun internal/runport 2>&1 | head -12
chown -R 1000:1000 internal cmd *.go 2>/dev/null
go build ./... 2>&1 | head -8 && echo BUILD-DONE
grep -rl "internal/runport" --include=*.go . | wc -l
