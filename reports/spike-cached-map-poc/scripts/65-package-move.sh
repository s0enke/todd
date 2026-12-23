export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# gopls renames each local that would shadow the new package name (it names them one at a time), then moves the package.
for i in 1 2 3 4 5 6 7 8 9 10; do
  if gopls rename -d internal/covcache/covcache.go:3:9 github.com/s0enke/todd/internal/runport/cached > /tmp/o.txt 2>&1; then echo "trial ok after $((i-1)) more renames"; break; fi
  at=$(sed -n 3p /tmp/o.txt | cut -f1 | cut -d: -f1-3)
  case "$at" in *.go:*) echo "shadow at $at"; gopls rename -w "internal/$at" keptMap 2>&1 | tail -1 ;; *) cat /tmp/o.txt | head -5; break ;; esac
done
gopls rename -w internal/covcache/covcache.go:3:9 github.com/s0enke/todd/internal/runport/cached 2>&1 | tail -5
chown -R 1000:1000 internal cmd
ls internal/runport; ls internal/covcache 2>&1 | head -3
go build ./... && echo BUILD-OK; go vet ./... && echo VET-OK
