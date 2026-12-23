export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w/internal/testrun/plain
rf 'rm PassesStored.Map' > /w/.poc/222-rm.out 2>&1; echo "rm rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/222-rm.out | head -8
cd /w; chown -R 1000:1000 internal cmd; go build ./... 2>&1 | head -10; echo BUILD-DONE
